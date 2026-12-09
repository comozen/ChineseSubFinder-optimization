package emby_helper

import (
	"path/filepath"
	"strings"
	"sync"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/strcut_json"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/common"
)

// Emby 内部路径和本程序看到的物理路径前缀不同（smb://host/media 与 /Volumes/media），
// 所以只取路径尾部三段做键；键重复说明无法区分是哪一条，整条丢弃，查询时按未命中处理
const embyItemIDKeyTailSegments = 3

const embyItemIDCacheFileName = "emby_item_ids.json"

var embyItemIDCache = struct {
	sync.RWMutex
	loaded  bool
	entries map[string]string
}{entries: make(map[string]string)}

// RebuildItemIDCache 整库拉一次 Emby 的视频条目，把 物理路径 -- Emby item id 记入缓存
func (em *EmbyHelper) RebuildItemIDCache(embySettings *settings.EmbySettings) error {

	if em == nil || em.EmbyApi == nil || embySettings == nil || embySettings.Enable == false {
		return nil
	}

	items, err := em.EmbyApi.GetRecentlyItems(embySettings, common.EmbyApiGetItemsLimitMax)
	if err != nil {
		return err
	}

	entries := make(map[string]string, len(items.Items))
	ambiguous := make(map[string]struct{})
	for _, item := range items.Items {
		if item.Id == "" || item.Path == "" {
			continue
		}
		key := embyItemIDKey(item.Path)
		if key == "" {
			continue
		}
		if _, bok := ambiguous[key]; bok {
			continue
		}
		if _, bok := entries[key]; bok {
			delete(entries, key)
			ambiguous[key] = struct{}{}
			continue
		}
		entries[key] = item.Id
	}
	if len(ambiguous) > 0 {
		em.log.Warningln("RebuildItemIDCache, ambiguous paths skipped:", len(ambiguous))
	}

	cacheFileFPath, err := embyItemIDCacheFileFPath()
	if err != nil {
		return err
	}
	if err = strcut_json.ToFile(cacheFileFPath, entries); err != nil {
		return err
	}

	embyItemIDCache.Lock()
	embyItemIDCache.entries = entries
	embyItemIDCache.loaded = true
	embyItemIDCache.Unlock()

	em.log.Infoln("RebuildItemIDCache", len(entries))

	return nil
}

func (em *EmbyHelper) lookupItemID(videoFPath string) (string, bool) {

	embyItemIDCache.RLock()
	if embyItemIDCache.loaded == true {
		itemID, bok := embyItemIDCache.entries[embyItemIDKey(videoFPath)]
		embyItemIDCache.RUnlock()
		return itemID, bok
	}
	embyItemIDCache.RUnlock()

	embyItemIDCache.Lock()
	defer embyItemIDCache.Unlock()
	if embyItemIDCache.loaded == false {
		embyItemIDCache.entries = em.loadItemIDCacheFromFile()
		embyItemIDCache.loaded = true
	}

	itemID, bok := embyItemIDCache.entries[embyItemIDKey(videoFPath)]

	return itemID, bok
}

func (em *EmbyHelper) loadItemIDCacheFromFile() map[string]string {

	entries := make(map[string]string)

	cacheFileFPath, err := embyItemIDCacheFileFPath()
	if err != nil {
		em.log.Warningln("loadItemIDCacheFromFile", err)
		return entries
	}
	if pkg.IsFile(cacheFileFPath) == false {
		return entries
	}
	if err = strcut_json.ToStruct(cacheFileFPath, &entries); err != nil {
		em.log.Warningln("loadItemIDCacheFromFile", cacheFileFPath, err)
		return make(map[string]string)
	}

	return entries
}

func embyItemIDKey(videoFPath string) string {

	segments := make([]string, 0, 8)
	for _, one := range strings.Split(filepath.ToSlash(videoFPath), "/") {
		if one != "" {
			segments = append(segments, strings.ToLower(one))
		}
	}
	if len(segments) == 0 {
		return ""
	}
	if len(segments) > embyItemIDKeyTailSegments {
		segments = segments[len(segments)-embyItemIDKeyTailSegments:]
	}

	return strings.Join(segments, "/")
}

func embyItemIDCacheFileFPath() (string, error) {

	cacheCenterFolder, err := pkg.GetRootCacheCenterFolder()
	if err != nil {
		return "", err
	}

	return filepath.Join(cacheCenterFolder, embyItemIDCacheFileName), nil
}
