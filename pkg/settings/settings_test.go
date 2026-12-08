package settings

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/strcut_json"
)

func TestNewSettings(t *testing.T) {
	fileName := filepath.Join(t.TempDir(), "testfile.json")

	inSettings := Settings{
		UserInfo: &UserInfo{
			Username: "abcd",
			Password: "123456",
		},
		CommonSettings: &CommonSettings{
			ScanInterval:     "12h",
			Threads:          12,
			RunScanAtStartUp: true,
			MoviePaths:       []string{"aaa", "bbb"},
			SeriesPaths:      []string{"ccc", "ddd"},
		},
		AdvancedSettings: &AdvancedSettings{
			ProxySettings: &ProxySettings{
				UseProxy:                 true,
				LocalHttpProxyServerPort: "123",
			},
			SubNameFormatter: 1,
			CustomVideoExts:  []string{"aaa", "bbb"},
			FixTimeLine:      true,
		},
		EmbySettings: &EmbySettings{
			Enable:                true,
			AddressUrl:            "123456",
			APIKey:                "api123",
			MaxRequestVideoNumber: 1000,
			MoviePathsMapping:     map[string]string{"aa": "123", "bb": "456"},
			SeriesPathsMapping:    map[string]string{"aab": "123", "bbc": "456"},
		},
	}

	err := strcut_json.ToFile(fileName, inSettings)
	if err != nil {
		t.Fatal(err)
	}

	outSettings := NewSettings(t.TempDir())
	err = strcut_json.ToStruct(fileName, &outSettings)
	if err != nil {
		t.Fatal(err)
	}

	if reflect.DeepEqual(inSettings.UserInfo, outSettings.UserInfo) == false {
		t.Fatal("inSettings Write And Read Not The Same")
	}
}

func TestSettingsReadIgnoresLegacySubtitleSourceFields(t *testing.T) {
	configDir := t.TempDir()
	configPath := filepath.Join(configDir, configName)
	raw := `{
  "subtitle_sources": {"subhd_settings": {"enabled": true}},
  "advanced_settings": {
    "suppliers_settings": {
      "opensubtitles": {"name":"opensubtitles","root_url":"https://api.opensubtitles.com/api/v1"}
    },
    "task_queue": {"max_retry_times": 3},
    "download_file_cache": {"ttl": 180, "unit": "day"},
    "sub_type_priority": 1,
    "save_multi_sub": true
  },
  "experimental_function": {
    "local_chrome_settings": {"enabled": true},
    "remote_chrome_settings": {"enable": true},
    "llm_subtitle_fallback": {"enable": true}
  },
  "timeline_fixer_settings": {"max_offset_time": 999, "min_offset": 3, "engine": "unknown"},
  "emby_settings": {"address_url":"http://127.0.0.1:8096/"}
}`
	if err := os.WriteFile(configPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := NewSettings(configDir)
	if err := cfg.read(); err != nil {
		t.Fatal(err)
	}

	if cfg.EmbySettings.AddressUrl != "http://127.0.0.1:8096" {
		t.Fatalf("emby address url = %q", cfg.EmbySettings.AddressUrl)
	}
	if cfg.TimelineFixerSettings.MaxOffsetTime != 700 {
		t.Fatalf("timeline max_offset_time = %d", cfg.TimelineFixerSettings.MaxOffsetTime)
	}
	if cfg.TimelineFixerSettings.MinOffset != 0.2 {
		t.Fatalf("timeline min_offset = %v", cfg.TimelineFixerSettings.MinOffset)
	}
	if cfg.TimelineFixerSettings.Engine != TimelineFixerEngineFFSubSync {
		t.Fatalf("timeline engine = %q", cfg.TimelineFixerSettings.Engine)
	}
}

func TestSettingsReadAcceptsUTF8BOMConfig(t *testing.T) {
	configDir := t.TempDir()
	configPath := filepath.Join(configDir, configName)
	raw := []byte{0xEF, 0xBB, 0xBF}
	raw = append(raw, []byte(`{
  "user_info": {"username":"bomuser","password":"123456"},
  "common_settings": {"movie_paths":["/media/movies"],"series_paths":["/media/series"]},
  "emby_settings": {"address_url":"http://127.0.0.1:8096/"}
}`)...)
	if err := os.WriteFile(configPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := NewSettings(configDir)
	if err := cfg.read(); err != nil {
		t.Fatal(err)
	}
	if cfg.UserInfo.Username != "bomuser" {
		t.Fatalf("username = %q", cfg.UserInfo.Username)
	}
	if cfg.EmbySettings.AddressUrl != "http://127.0.0.1:8096" {
		t.Fatalf("emby address url = %q", cfg.EmbySettings.AddressUrl)
	}
}

func TestSettingsSaveNormalizesTimelineFixerSettings(t *testing.T) {
	configDir := t.TempDir()
	cfg := NewSettings(configDir)
	cfg.EmbySettings.AddressUrl = "http://127.0.0.1:8096/"
	cfg.TimelineFixerSettings.MaxOffsetTime = 999
	cfg.TimelineFixerSettings.MinOffset = -1
	cfg.TimelineFixerSettings.Engine = "unknown"

	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}

	reloaded := NewSettings(configDir)
	if err := reloaded.read(); err != nil {
		t.Fatal(err)
	}

	if reloaded.TimelineFixerSettings.MaxOffsetTime != 700 {
		t.Fatalf("timeline max_offset_time = %d", reloaded.TimelineFixerSettings.MaxOffsetTime)
	}
	if reloaded.TimelineFixerSettings.MinOffset != 0.2 {
		t.Fatalf("timeline min_offset = %v", reloaded.TimelineFixerSettings.MinOffset)
	}
	if reloaded.TimelineFixerSettings.Engine != TimelineFixerEngineFFSubSync {
		t.Fatalf("timeline engine = %q", reloaded.TimelineFixerSettings.Engine)
	}
}

func TestSettingsSaveAndReadPreservesChineseMediaPaths(t *testing.T) {
	configDir := t.TempDir()
	cfg := NewSettings(configDir)
	cfg.EmbySettings.AddressUrl = "http://127.0.0.1:8096/"
	cfg.CommonSettings.MoviePaths = []string{"/media/电影"}
	cfg.CommonSettings.SeriesPaths = []string{"/media/电视剧"}

	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}

	configPath := filepath.Join(configDir, configName)
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("??")) {
		t.Fatalf("config contains unexpected placeholder bytes: %s", string(raw))
	}
	if !bytes.Contains(raw, []byte(`"/media/电影"`)) {
		t.Fatalf("movie path missing from saved config: %s", string(raw))
	}
	if !bytes.Contains(raw, []byte(`"/media/电视剧"`)) {
		t.Fatalf("series path missing from saved config: %s", string(raw))
	}

	reloaded := NewSettings(configDir)
	if err := reloaded.read(); err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(cfg.CommonSettings.MoviePaths, reloaded.CommonSettings.MoviePaths) {
		t.Fatalf("movie paths mismatch, want %#v got %#v", cfg.CommonSettings.MoviePaths, reloaded.CommonSettings.MoviePaths)
	}
	if !reflect.DeepEqual(cfg.CommonSettings.SeriesPaths, reloaded.CommonSettings.SeriesPaths) {
		t.Fatalf("series paths mismatch, want %#v got %#v", cfg.CommonSettings.SeriesPaths, reloaded.CommonSettings.SeriesPaths)
	}
}
