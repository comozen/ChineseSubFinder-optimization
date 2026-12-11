package media_server_api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/comozen/SubHUB/pkg/settings"
)

func TestEmbyAdapterUsesLegacyPrefixAndAPIKey(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Query().Get("api_key") != "emby-key" {
			t.Errorf("missing api_key, got %q", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/emby/Users/Query":
			_, _ = w.Write([]byte(`{"Items":[{"Name":"u","Id":"1"}],"TotalRecordCount":1}`))
		case "/emby/Items":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"10","Path":"/data/movies/a/b.mkv"}],"TotalRecordCount":1}`))
		case "/emby/Items/10/Refresh":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	}))
	defer server.Close()

	ms := &settings.MediaServerSettings{Kind: settings.MediaServerKindEmby, Enable: true, AddressUrl: server.URL, APIKey: "emby-key"}
	api := New(ms.Kind, nil)

	if err := api.Check(ms); err != nil {
		t.Fatal(err)
	}
	items, err := api.ListRecentItems(ms, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items.Items) != 1 || items.Items[0].Path != "/data/movies/a/b.mkv" {
		t.Fatalf("unexpected items: %#v", items.Items)
	}
	if err := api.RefreshItem(ms, "10"); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 3 {
		t.Fatalf("unexpected request count: %v", paths)
	}
}

func TestJellyfinAdapterUsesRootPrefixAndAuthHeader(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.Header.Get("Authorization") != `MediaBrowser Token="jellyfin-key"` {
			t.Errorf("unexpected auth header %q", r.Header.Get("Authorization"))
		}
		if r.URL.Query().Get("api_key") != "" {
			t.Errorf("api_key should not be used for jellyfin")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/System/Info":
			_, _ = w.Write([]byte(`{"Version":"12.4.0"}`))
		case "/Items":
			_, _ = w.Write([]byte(`{"Items":[{"Id":"20","Path":"/data/tvshows/a/b.mkv"}],"TotalRecordCount":1}`))
		case "/Items/20/Refresh":
			if r.URL.Query().Get("metadataRefreshMode") != "Default" {
				t.Errorf("missing jellyfin refresh params: %q", r.URL.RawQuery)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
		}
	}))
	defer server.Close()

	ms := &settings.MediaServerSettings{Kind: settings.MediaServerKindJellyfin, Enable: true, AddressUrl: server.URL, APIKey: "jellyfin-key"}
	api := New(ms.Kind, nil)

	if err := api.Check(ms); err != nil {
		t.Fatal(err)
	}
	items, err := api.ListRecentItems(ms, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items.Items) != 1 || items.Items[0].Id != "20" {
		t.Fatalf("unexpected items: %#v", items.Items)
	}
	if err := api.RefreshItem(ms, "20"); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 3 {
		t.Fatalf("unexpected request count: %v", paths)
	}
}
