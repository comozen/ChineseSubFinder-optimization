package media_server_helper

import (
	"sync"
	"time"

	"github.com/comozen/SubHUB/pkg/media_info_dealers"
	mediaServerApi "github.com/comozen/SubHUB/pkg/media_server_api"
	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/panjf2000/ants/v2"
	"github.com/sirupsen/logrus"
)

type MediaServerHelper struct {
	api     mediaServerApi.MediaServer
	log     *logrus.Logger
	dealers *media_info_dealers.Dealers
	timeOut time.Duration
}

func NewMediaServerHelper(dealers *media_info_dealers.Dealers) *MediaServerHelper {
	kind := ""
	if ms := settings.Get().MediaServerSettings; ms != nil {
		kind = ms.NormalizeKind()
	}
	return &MediaServerHelper{
		api:     mediaServerApi.New(kind, dealers.Logger),
		log:     dealers.Logger,
		dealers: dealers,
		timeOut: 60 * time.Second,
	}
}

// RefreshOneVideoSubListByPhysicalPath 按物理路径从缓存中查到媒体服务器内部的视频 ID，然后只刷新这一个视频的字幕列表
// 返回是否命中，未命中（缓存里没有这条路径）时不会调用媒体服务器
func (m *MediaServerHelper) RefreshOneVideoSubListByPhysicalPath(ms *settings.MediaServerSettings, videoFPath string) (bool, error) {
	if m == nil || m.api == nil || ms == nil || ms.Enable == false {
		return false, nil
	}

	itemID, bok := m.lookupItemID(ms, videoFPath)
	if bok == false {
		return false, nil
	}

	if err := m.api.RefreshItem(ms, itemID); err != nil {
		return false, err
	}

	return true, nil
}

// RefreshMediaServerSubList 逐条刷新近期条目，让新增或删除的字幕文件被媒体服务器识别
func (m *MediaServerHelper) RefreshMediaServerSubList(ms *settings.MediaServerSettings, maxRequestVideoNumber int) (bool, error) {
	if m.api == nil || ms == nil || ms.Enable == false {
		return false, nil
	}

	items, err := m.api.ListRecentItems(ms, maxRequestVideoNumber)
	if err != nil {
		return false, err
	}
	m.log.Debugln("RefreshMediaServerSubList - ListRecentItems Count", len(items.Items))
	if len(items.Items) == 0 {
		return true, nil
	}

	threads := ms.Threads
	if threads < 1 {
		threads = 4
	}

	wg := sync.WaitGroup{}
	p, err := ants.NewPoolWithFunc(threads, func(inData interface{}) {
		id := inData.(string)
		defer wg.Done()

		done := make(chan error, 1)
		go func() {
			done <- m.api.RefreshItem(ms, id)
		}()

		select {
		case refreshErr := <-done:
			if refreshErr != nil {
				m.log.Errorln("RefreshMediaServerSubList got error", refreshErr)
			}
		case <-time.After(m.timeOut):
			m.log.Errorln("RefreshMediaServerSubList got time out")
		}
	})
	if err != nil {
		return false, err
	}
	defer p.Release()

	for _, item := range items.Items {
		wg.Add(1)
		if err = p.Invoke(item.Id); err != nil {
			m.log.Errorln("RefreshMediaServerSubList ants.Invoke", err)
			wg.Done()
		}
	}
	wg.Wait()

	return true, nil
}
