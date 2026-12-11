package downloader

import (
	"sync"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/ifaces"
	embyHelper "github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/emby_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/file_downloader"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/sub_timeline_fixer"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/manual_upload_sub_2_local"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/preview_queue"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/save_sub_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
	subCommon "github.com/ChineseSubFinder/ChineseSubFinder/pkg/sub_formatter/common"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/video_list_helper"
	"github.com/sirupsen/logrus"
)

// Downloader 实例化一次用一次，不要反复的使用，很多临时标志位需要清理。
type Downloader struct {
	log                      *logrus.Logger
	fileDownloader           *file_downloader.FileDownloader
	subFormatter             ifaces.ISubFormatter                             // 字幕格式化命名的实现
	subNameFormatter         subCommon.FormatterName                          // 从 inSubFormatter 推断出来
	subTimelineFixerHelperEx *sub_timeline_fixer.SubTimelineFixerHelperEx     // 字幕时间轴校正
	embyHelper               *embyHelper.EmbyHelper                           // Emby 的实例
	SaveSubHelper            *save_sub_helper.SaveSubHelper                   // 保存字幕的逻辑
	ManualUploadSub2Local    *manual_upload_sub_2_local.ManualUploadSub2Local // 手动上传字幕到本地
	PreviewQueue             *preview_queue.PreviewQueue                      // 预览队列
	VideoListHelper          *video_list_helper.VideoListHelper               // 媒体列表助手（含字幕信息缓存）

	cacheLocker   sync.Mutex
	movieInfoMap  map[string]MovieInfo  // 给 Web 界面使用的，Key: VideoFPath
	seasonInfoMap map[string]SeasonInfo // 给 Web 界面使用的,Key: RootDirPath
}

func NewDownloader(inSubFormatter ifaces.ISubFormatter, fileDownloader *file_downloader.FileDownloader) *Downloader {

	var downloader Downloader
	downloader.fileDownloader = fileDownloader
	downloader.subFormatter = inSubFormatter
	downloader.log = fileDownloader.Log
	// 参入设置信息
	// 检测是否某些参数超出范围
	settings.Get().Check()
	// 这里就不单独弄一个 settings.SubNameFormatter 字段来传递值了，因为 inSubFormatter 就已经知道是什么 formatter 了
	downloader.subNameFormatter = subCommon.FormatterName(downloader.subFormatter.GetFormatterFormatterName())

	// 初始化，字幕校正的实例
	downloader.subTimelineFixerHelperEx = sub_timeline_fixer.NewSubTimelineFixerHelperEx(downloader.log, *settings.Get().TimelineFixerSettings)

	if settings.Get().AdvancedSettings.FixTimeLine == true {
		downloader.subTimelineFixerHelperEx.Check()
	}
	if settings.Get().EmbySettings.Enable == true {
		// 用于字幕下载后的刷新
		downloader.embyHelper = embyHelper.NewEmbyHelper(downloader.fileDownloader.MediaInfoDealers)
	}

	downloader.SaveSubHelper = save_sub_helper.NewSaveSubHelper(
		downloader.log,
		downloader.subFormatter,
		downloader.subTimelineFixerHelperEx)

	downloader.VideoListHelper = video_list_helper.NewVideoListHelper(downloader.log)
	downloader.ManualUploadSub2Local = manual_upload_sub_2_local.NewManualUploadSub2Local(
		downloader.log, downloader.SaveSubHelper, downloader.embyHelper, downloader.VideoListHelper.RefreshOneVideoSubs)
	downloader.PreviewQueue = preview_queue.NewPreviewQueue(downloader.log)

	downloader.movieInfoMap = make(map[string]MovieInfo)
	downloader.seasonInfoMap = make(map[string]SeasonInfo)

	err := downloader.loadVideoListCache()
	if err != nil {
		downloader.log.Errorln("loadVideoListCache error:", err)
	}

	return &downloader
}

// RefreshEmbyOneVideoSubList 刷新 Emby 中某一个视频的字幕列表，未启用 Emby 时直接跳过
func (d *Downloader) RefreshEmbyOneVideoSubList(videoFPath string) {
	if d.embyHelper == nil || settings.Get().EmbySettings.Enable == false {
		return
	}

	hit, err := d.embyHelper.RefreshOneVideoSubListByPhysicalPath(settings.Get().EmbySettings, videoFPath)
	if err != nil {
		d.log.Errorln("RefreshEmbyOneVideoSubList", videoFPath, err)
		return
	}
	if hit == false {
		d.log.Infoln("RefreshEmbyOneVideoSubList, video not found in Emby item id cache, skip:", videoFPath)
	}
}

func (d *Downloader) ReloadSettings(inSubFormatter ifaces.ISubFormatter) error {
	d.subFormatter = inSubFormatter
	d.subNameFormatter = subCommon.FormatterName(d.subFormatter.GetFormatterFormatterName())
	d.subTimelineFixerHelperEx = sub_timeline_fixer.NewSubTimelineFixerHelperEx(d.log, *settings.Get().TimelineFixerSettings)
	if settings.Get().AdvancedSettings.FixTimeLine == true {
		d.subTimelineFixerHelperEx.Check()
	}

	if settings.Get().EmbySettings.Enable == true {
		d.embyHelper = embyHelper.NewEmbyHelper(d.fileDownloader.MediaInfoDealers)
	} else {
		d.embyHelper = nil
	}

	d.SaveSubHelper = save_sub_helper.NewSaveSubHelper(
		d.log,
		d.subFormatter,
		d.subTimelineFixerHelperEx)
	var onSubFilesChange func(videoFPath string)
	if d.VideoListHelper != nil {
		onSubFilesChange = d.VideoListHelper.RefreshOneVideoSubs
	}
	d.ManualUploadSub2Local = manual_upload_sub_2_local.NewManualUploadSub2Local(
		d.log, d.SaveSubHelper, d.embyHelper, onSubFilesChange)
	d.PreviewQueue = preview_queue.NewPreviewQueue(d.log)

	return nil
}
