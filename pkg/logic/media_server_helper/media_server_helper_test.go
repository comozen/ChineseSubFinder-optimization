package media_server_helper

import (
	"testing"

	"github.com/comozen/SubHUB/pkg/types/media_server"
)

func TestItemIDKeyUsesTailSegments(t *testing.T) {

	cases := []struct {
		path     string
		segments int
		want     string
	}{
		{"/Volumes/media/Movie/如何干一票大的 (2026)/如何干一票大的.WEB.2160p.mkv", 3, "movie/如何干一票大的 (2026)/如何干一票大的.web.2160p.mkv"},
		{"/Volumes/media/TV/此刻的生活 (2026)/Season 1/此刻的生活.S01E14.WEB-DL.2160p-MWeb.mkv", 3, "此刻的生活 (2026)/season 1/此刻的生活.s01e14.web-dl.2160p-mweb.mkv"},
		{"/Volumes/media/Movie/如何干一票大的 (2026)/如何干一票大的.WEB.2160p.mkv", 2, "如何干一票大的 (2026)/如何干一票大的.web.2160p.mkv"},
		{"/data/movies/a.mkv", 3, "data/movies/a.mkv"},
		{"/a.mkv", 3, "a.mkv"},
	}

	for _, tc := range cases {
		if got := itemIDKey(tc.path, tc.segments); got != tc.want {
			t.Fatalf("itemIDKey(%q, %d) = %q, want %q", tc.path, tc.segments, got, tc.want)
		}
	}
}

func TestLookupFallsBackToTailTwoWhenLibraryRootDiffers(t *testing.T) {
	// Jellyfin 侧电影库是 movies，本机挂载是 Movie
	tail3, tail2 := buildItemIDEntries([]media_server.RecentlyItem{
		{Id: "m1", Path: "/data/movies/如何干一票大的 (2026)/如何干一票大的.WEB.2160p.mkv"},
	})

	id, ok := lookupInEntries(mergedEntries(tail3.entries, tail2.entries),
		"/Volumes/media/Movie/如何干一票大的 (2026)/如何干一票大的.WEB.2160p.mkv")
	if ok == false || id != "m1" {
		t.Fatalf("lookup got id=%q ok=%v", id, ok)
	}
}

func TestBuildItemIDEntriesDropsAmbiguousKeys(t *testing.T) {
	items := []media_server.RecentlyItem{
		{Id: "e1", Path: "/data/tvshows/A (2026)/Season 1/01.mkv"},
		{Id: "e2", Path: "/data/tvshows/B (2026)/Season 1/01.mkv"},
	}
	tail3, tail2 := buildItemIDEntries(items)
	entries := mergedEntries(tail3.entries, tail2.entries)

	if _, bok := entries["2|season 1/01.mkv"]; bok {
		t.Fatal("ambiguous tail2 key should be dropped")
	}
	id, ok := lookupInEntries(entries, "/Volumes/media/TV/B (2026)/Season 1/01.mkv")
	if ok == false || id != "e2" {
		t.Fatalf("lookup got id=%q ok=%v", id, ok)
	}
}
