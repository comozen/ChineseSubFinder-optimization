package emby_helper

import (
	"sync"
	"time"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/media_info_dealers"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"

	embyHelper "github.com/ChineseSubFinder/ChineseSubFinder/pkg/emby_api"
	"github.com/sirupsen/logrus"
)

type EmbyHelper struct {
	EmbyApi  *embyHelper.EmbyApi
	log      *logrus.Logger
	dealers  *media_info_dealers.Dealers
	timeOut  time.Duration
	listLock sync.Mutex
}

func NewEmbyHelper(dealers *media_info_dealers.Dealers) *EmbyHelper {
	em := EmbyHelper{log: dealers.Logger, dealers: dealers}
	em.EmbyApi = embyHelper.NewEmbyApi(dealers.Logger)
	em.timeOut = 60 * time.Second
	return &em
}

// RefreshOneVideoSubListByPhysicalPath 按物理路径从缓存中查到 Emby 内部的视频 ID，然后只刷新这一个视频的字幕列表
// 返回是否命中，未命中（缓存里没有这条路径）时不会调用 Emby
func (em *EmbyHelper) RefreshOneVideoSubListByPhysicalPath(embySettings *settings.EmbySettings, videoFPath string) (bool, error) {
	if em == nil || em.EmbyApi == nil || embySettings == nil || embySettings.Enable == false {
		return false, nil
	}

	itemID, bok := em.lookupItemID(videoFPath)
	if bok == false {
		return false, nil
	}

	if err := em.EmbyApi.UpdateVideoSubList(embySettings, itemID); err != nil {
		return false, err
	}

	return true, nil
}

// RefreshEmbySubList 让 Emby 重扫最近条目，使字幕变更生效
func (em *EmbyHelper) RefreshEmbySubList(embySettings *settings.EmbySettings, maxRequestVideoNumber int) (bool, error) {
	if em.EmbyApi == nil {
		return false, nil
	}
	err := em.EmbyApi.RefreshRecentlyVideoInfo(embySettings, maxRequestVideoNumber)
	if err != nil {
		return false, err
	}
	return true, nil
}
