package v1

import (
	embyHelper "github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/emby_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
)

// refreshEmbyAfterSubtitleChange 让 Emby 识别到新增的字幕文件，只按物理路径刷新这一个视频。
// 查不到或刷新失败都只记日志，译文已经落盘，不影响翻译结果。
func (cb *ControllerBase) refreshEmbyAfterSubtitleChange(videoFPath string) {

	embySettings := settings.Get().EmbySettings
	if embySettings == nil || embySettings.Enable == false {
		return
	}

	emHelper := embyHelper.NewEmbyHelper(cb.fileDownloader.MediaInfoDealers)

	hit, err := emHelper.RefreshOneVideoSubListByPhysicalPath(embySettings, videoFPath)
	if err != nil {
		cb.log.Errorln("refreshEmbyAfterSubtitleChange.RefreshOne", videoFPath, err)
		return
	}
	if hit == false {
		cb.log.Infoln("refreshEmbyAfterSubtitleChange, video not found in Emby item id cache, skip:", videoFPath)
	}
}
