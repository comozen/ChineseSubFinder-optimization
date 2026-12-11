package manual_upload_sub_2_local

import (
	"sync"

	"github.com/pkg/errors"

	"github.com/ChineseSubFinder/ChineseSubFinder/internal/dao"
	"github.com/ChineseSubFinder/ChineseSubFinder/internal/models"
	embyHelper "github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/emby_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/save_sub_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
	subCommon "github.com/ChineseSubFinder/ChineseSubFinder/pkg/sub_formatter/common"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/sub_parser/ass"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/sub_parser/srt"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/sub_parser_hub"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/sub_helper"

	"github.com/sirupsen/logrus"

	llq "github.com/emirpasic/gods/queues/linkedlistqueue"
	"github.com/emirpasic/gods/sets/hashset"
)

type ManualUploadSub2Local struct {
	log              *logrus.Logger
	saveSubHelper    *save_sub_helper.SaveSubHelper // 保存字幕的逻辑
	embyHelper       *embyHelper.EmbyHelper         // 刷新 Emby 中这个视频的字幕列表
	subNameFormatter subCommon.FormatterName        // 从 inSubFormatter 推断出来
	processQueue     *llq.Queue
	jobSet           *hashset.Set
	jobResultMap     sync.Map
	addOneSignal     chan interface{}
	addLocker        sync.Mutex
	subParserHub     *sub_parser_hub.SubParserHub
	workingJob       *Job                    // 正在操作的任务的路径
	onSubFilesChange func(videoFPath string) // 字幕文件落盘后回调，用于更新字幕信息缓存
}

func NewManualUploadSub2Local(log *logrus.Logger, saveSubHelper *save_sub_helper.SaveSubHelper, embyHelper *embyHelper.EmbyHelper,
	onSubFilesChange func(videoFPath string)) *ManualUploadSub2Local {

	m := &ManualUploadSub2Local{
		log:              log,
		saveSubHelper:    saveSubHelper,
		embyHelper:       embyHelper,
		processQueue:     llq.New(),
		jobSet:           hashset.New(),
		jobResultMap:     sync.Map{},
		addOneSignal:     make(chan interface{}, 1),
		subParserHub:     sub_parser_hub.NewSubParserHub(log, ass.NewParser(log), srt.NewParser(log)),
		workingJob:       nil,
		onSubFilesChange: onSubFilesChange,
	}

	// 这里就不单独弄一个 settings.SubNameFormatter 字段来传递值了，因为 inSubFormatter 就已经知道是什么 formatter 了
	m.subNameFormatter = subCommon.FormatterName(saveSubHelper.SubFormatter.GetFormatterFormatterName())

	go func(mu *ManualUploadSub2Local) {
		for {
			select {
			case _ = <-mu.addOneSignal:
				// 有新任务了
				m.dealers()
			}
		}
	}(m)

	return m
}

// IsJobInQueue 是否正在队列中排队，或者正在被处理
func (m *ManualUploadSub2Local) IsJobInQueue(job *Job) bool {
	m.addLocker.Lock()
	defer func() {
		m.addLocker.Unlock()
	}()

	if job == nil || job.VideoFPath == "" {
		return false
	}
	if m.jobSet.Contains(job.Identity()) == true {
		// 已经在队列中了
		return true
	} else {

		if m.workingJob == nil {
			return false
		}
		// 还有一种可能，任务从队列拿出来了，正在处理，那么在外部开来也还是在队列中的
		if m.workingJob.Identity() == job.Identity() {
			return true
		}
	}
	return false
}

// Add 添加任务
func (m *ManualUploadSub2Local) Add(job *Job) {

	m.addLocker.Lock()
	defer func() {
		m.addLocker.Unlock()
	}()

	if m.jobSet.Contains(job.Identity()) == true {
		// 已经在队列中了
		return
	}
	m.processQueue.Enqueue(job)
	m.jobSet.Add(job.Identity())
	// 通知有新任务了
	m.addOneSignal <- struct{}{}

	return
}

// JobResult 任务结果，如果成功 ok，如果没有就是空，其他就是错误信息
func (m *ManualUploadSub2Local) JobResult(job *Job) string {

	value, found := m.jobResultMap.LoadAndDelete(job.Identity())
	if found == false {
		return ""
	}

	return value.(string)
}

// ListJob 任务列表
func (m *ManualUploadSub2Local) ListJob() []*Job {

	m.addLocker.Lock()
	defer func() {
		m.addLocker.Unlock()
	}()
	ret := make([]*Job, 0)
	for _, v := range m.processQueue.Values() {
		ret = append(ret, v.(*Job))
	}
	if m.workingJob != nil {
		ret = append(ret, m.workingJob)
	}
	return ret
}

func (m *ManualUploadSub2Local) dealers() {

	m.addLocker.Lock()
	if m.processQueue.Empty() == true {
		// 没有任务了
		m.addLocker.Unlock()
		return
	}
	job, ok := m.processQueue.Dequeue()
	if ok == false {
		// 没有任务了
		m.addLocker.Unlock()
		return
	}
	// 移除这个任务
	m.jobSet.Remove(job.(*Job).Identity())
	// 标记这个正在处理
	m.workingJob = job.(*Job)
	m.addLocker.Unlock()
	// 具体处理这个任务
	err := m.processSub(job.(*Job))
	if err != nil {
		m.log.Error(err)
	}
}

func (m *ManualUploadSub2Local) processSub(job *Job) error {

	var err error
	var successMsg string
	defer func() {
		// 任务处理完了
		m.addLocker.Lock()
		m.workingJob = nil
		m.addLocker.Unlock()

		// 落库的任务（时间轴校准）把结果写回任务表，不再走内存结果
		m.syncTaskRecord(job, err, successMsg)
		if job.TaskID > 0 {
			return
		}

		if err != nil {
			m.jobResultMap.Store(job.Identity(), err.Error())
		} else if successMsg != "" {
			m.jobResultMap.Store(job.Identity(), "ok|"+successMsg)
		} else {
			m.jobResultMap.Store(job.Identity(), "ok")
		}
	}()

	m.markTaskRunning(job)

	if job.Mode == "fix_timeline_only" {
		msg, fixErr := m.saveSubHelper.FixSubFileTimeline(job.VideoFPath, job.SubFPath)
		if fixErr != nil {
			err = errors.New("FixSubFileTimeline," + job.VideoFPath + "," + job.SubFPath + "," + fixErr.Error())
			return err
		}
		successMsg = msg
		go m.refreshEmbyOneVideoSubList(job.VideoFPath)
		return nil
	}

	// 不管是不是保存多个字幕，都要先扫描本地的字幕，进行 .Default .Forced 去除
	// 这个视频的所有字幕，去除 .default .Forced 标记
	err = sub_helper.SearchVideoMatchSubFileAndRemoveExtMark(m.log, job.VideoFPath)
	if err != nil {
		// 找个错误可以忍
		m.log.Errorln("SearchVideoMatchSubFileAndRemoveExtMark,", job.VideoFPath, err)
	}

	bFind, subFileInfo, err := m.subParserHub.DetermineFileTypeFromFile(job.SubFPath)
	if err != nil {
		err = errors.New("DetermineFileTypeFromFile," + job.SubFPath + "," + err.Error())
		return err
	}
	if bFind == false {
		err = errors.New("DetermineFileTypeFromFile," + job.SubFPath + ",not support SubType")
		return err
	}

	if m.subNameFormatter == subCommon.Emby {
		err = m.saveSubHelper.WriteSubFile2VideoPath(job.VideoFPath, *subFileInfo, "manual", true, false)
		if err != nil {
			err = errors.New("WriteSubFile2VideoPath," + job.VideoFPath + "," + err.Error())
			return err
		}
	} else {
		err = m.saveSubHelper.WriteSubFile2VideoPath(job.VideoFPath, *subFileInfo, "manual", false, false)
		if err != nil {
			err = errors.New("WriteSubFile2VideoPath," + job.VideoFPath + "," + err.Error())
			return err
		}
	}

	// 字幕已落盘，只更新这一个视频的缓存条目
	if m.onSubFilesChange != nil {
		m.onSubFilesChange(job.VideoFPath)
	}

	go m.refreshEmbyOneVideoSubList(job.VideoFPath)

	return nil
}

// refreshEmbyOneVideoSubList 刷新 Emby 中这个视频的字幕列表，失败或查不到都不影响上传结果
func (m *ManualUploadSub2Local) refreshEmbyOneVideoSubList(videoFPath string) {
	if m.embyHelper == nil || settings.Get().EmbySettings.Enable == false {
		return
	}

	hit, err := m.embyHelper.RefreshOneVideoSubListByPhysicalPath(settings.Get().EmbySettings, videoFPath)
	if err != nil {
		m.log.Errorln("refreshEmbyOneVideoSubList", videoFPath, err)
		return
	}
	if hit == false {
		m.log.Infoln("refreshEmbyOneVideoSubList, video not found in Emby item id cache, skip:", videoFPath)
	}
}

// markTaskRunning 任务开始执行时把状态从排队改成执行中
func (m *ManualUploadSub2Local) markTaskRunning(job *Job) {
	if job.TaskID == 0 {
		return
	}
	err := dao.GetDb().Model(&models.TaskRecord{}).
		Where("id = ? AND status = ?", job.TaskID, models.TaskStatusPending).
		Update("status", models.TaskStatusRunning).Error
	if err != nil {
		m.log.Errorln("markTaskRunning", job.TaskID, err)
	}
}

// syncTaskRecord 把任务结果写回任务表；记录被删除或已终止时不覆盖
func (m *ManualUploadSub2Local) syncTaskRecord(job *Job, runErr error, successMsg string) {
	if job.TaskID == 0 {
		return
	}
	values := map[string]interface{}{
		"status":         models.TaskStatusDone,
		"error_message":  "",
		"result_message": successMsg,
	}
	if runErr != nil {
		values["status"] = models.TaskStatusFailed
		values["error_message"] = runErr.Error()
		values["result_message"] = ""
	}
	err := dao.GetDb().Model(&models.TaskRecord{}).
		Where("id = ? AND status IN ?", job.TaskID,
			[]string{models.TaskStatusPending, models.TaskStatusRunning}).
		Updates(values).Error
	if err != nil {
		m.log.Errorln("syncTaskRecord", job.TaskID, err)
	}
}

type Job struct {
	VideoFPath string `json:"video_f_path"`
	SubFPath   string `json:"sub_f_path"`
	Mode       string `json:"mode"`
	// TaskID 关联任务表记录，0 表示不落库的上传任务
	TaskID uint `json:"-"`
}

func (j *Job) Identity() string {
	if j == nil {
		return ""
	}
	if j.Mode == "" {
		return "upload|" + j.VideoFPath
	}
	return j.Mode + "|" + j.VideoFPath + "|" + j.SubFPath
}

type Reply struct {
	Jobs []*Job `json:"jobs"`
}
