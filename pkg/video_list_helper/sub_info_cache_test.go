package video_list_helper

import (
	"testing"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/log_helper"
	backend2 "github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"
)

func TestSubInfoCacheMoviePutGetAndPersist(t *testing.T) {

	cacheFolder := t.TempDir()
	log := log_helper.GetLogger4Tester()

	cache := newSubInfoCacheAt(log, cacheFolder)
	cache.PutMovie("video.mkv", MovieSubCacheEntry{
		SubFPathList: []string{"video.zh.srt"},
		EmbeddedSubs: []backend2.EmbeddedSubInfo{{Index: 2, Codec: "subrip"}},
	})
	cache.flush()

	reloaded := newSubInfoCacheAt(log, cacheFolder)
	entry, hit := reloaded.GetMovie("video.mkv")
	if hit == false {
		t.Fatal("movie cache entry not persisted")
	}
	if len(entry.SubFPathList) != 1 || entry.SubFPathList[0] != "video.zh.srt" {
		t.Fatalf("unexpected sub fpath list: %v", entry.SubFPathList)
	}
	if len(entry.EmbeddedSubs) != 1 || entry.EmbeddedSubs[0].Index != 2 {
		t.Fatalf("unexpected embedded subs: %v", entry.EmbeddedSubs)
	}
}

func TestSubInfoCacheUpdateVideoSubFPaths(t *testing.T) {

	log := log_helper.GetLogger4Tester()
	cache := newSubInfoCacheAt(log, t.TempDir())

	cache.PutSeries("剧集根目录", &backend2.SeasonInfo{
		Name:        "剧集",
		RootDirPath: "剧集根目录",
		OneVideoInfos: []backend2.OneVideoInfo{
			{VideoFPath: "剧集根目录/S01E01.mkv", SubFPathList: []string{}},
			{VideoFPath: "剧集根目录/S01E02.mkv", SubFPathList: []string{}},
		},
	})

	cache.UpdateVideoSubFPaths("剧集根目录/S01E02.mkv", []string{"剧集根目录/S01E02.zh.srt"})

	seasonInfo, hit := cache.GetSeries("剧集根目录")
	if hit == false {
		t.Fatal("series cache entry should exist")
	}
	if len(seasonInfo.OneVideoInfos[0].SubFPathList) != 0 {
		t.Fatalf("episode 1 should keep empty sub list, got %v", seasonInfo.OneVideoInfos[0].SubFPathList)
	}
	if len(seasonInfo.OneVideoInfos[1].SubFPathList) != 1 ||
		seasonInfo.OneVideoInfos[1].SubFPathList[0] != "剧集根目录/S01E02.zh.srt" {
		t.Fatalf("episode 2 sub list not updated: %v", seasonInfo.OneVideoInfos[1].SubFPathList)
	}
}

func TestSubInfoCacheClear(t *testing.T) {

	log := log_helper.GetLogger4Tester()
	cache := newSubInfoCacheAt(log, t.TempDir())

	cache.PutMovie("video.mkv", MovieSubCacheEntry{SubFPathList: []string{"video.zh.srt"}})
	cache.Clear()

	if _, hit := cache.GetMovie("video.mkv"); hit == true {
		t.Fatal("movie cache should be cleared")
	}
}
