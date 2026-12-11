package settings

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/comozen/SubHUB/pkg/strcut_json"
	subFormatterCommon "github.com/comozen/SubHUB/pkg/sub_formatter/common"
)

func TestNewSettingsDefaultsToNormalSubNameFormatter(t *testing.T) {
	cfg := NewSettings(t.TempDir())
	if cfg.AdvancedSettings.SubNameFormatter != int(subFormatterCommon.Normal) {
		t.Fatalf("default sub_name_formatter = %d", cfg.AdvancedSettings.SubNameFormatter)
	}
	if cfg.SchemaVersion != currentSettingsSchemaVersion {
		t.Fatalf("schema version = %d", cfg.SchemaVersion)
	}
}

func TestSettingsReadMigratesSubNameFormatterSchema(t *testing.T) {
	cases := []struct {
		name string
		old  int
		want int
	}{
		{"old emby 0 -> emby 1", 0, int(subFormatterCommon.Emby)},
		{"old normal 1 -> normal 0", 1, int(subFormatterCommon.Normal)},
		{"same as video unchanged", 2, int(subFormatterCommon.SameAsVideoName)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			configDir := t.TempDir()
			configPath := filepath.Join(configDir, configName)
			raw := fmt.Sprintf(`{"advanced_settings":{"sub_name_formatter":%d}}`, tc.old)
			if err := os.WriteFile(configPath, []byte(raw), 0o644); err != nil {
				t.Fatal(err)
			}

			cfg := NewSettings(configDir)
			if err := cfg.read(); err != nil {
				t.Fatal(err)
			}
			if cfg.AdvancedSettings.SubNameFormatter != tc.want {
				t.Fatalf("sub_name_formatter = %d, want %d", cfg.AdvancedSettings.SubNameFormatter, tc.want)
			}
			if cfg.SchemaVersion != currentSettingsSchemaVersion {
				t.Fatalf("schema version = %d", cfg.SchemaVersion)
			}

			// 再读一次不能重复换号
			reloaded := NewSettings(configDir)
			if err := reloaded.read(); err != nil {
				t.Fatal(err)
			}
			if reloaded.AdvancedSettings.SubNameFormatter != tc.want {
				t.Fatalf("reloaded sub_name_formatter = %d, want %d", reloaded.AdvancedSettings.SubNameFormatter, tc.want)
			}
		})
	}
}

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
		MediaServerSettings: &MediaServerSettings{
			Kind:                  MediaServerKindJellyfin,
			Enable:                true,
			AddressUrl:            "http://127.0.0.1:8096",
			APIKey:                "api123",
			MaxRequestVideoNumber: 1000,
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

	if cfg.MediaServerSettings.AddressUrl != "http://127.0.0.1:8096" {
		t.Fatalf("media server address url = %q", cfg.MediaServerSettings.AddressUrl)
	}
	if cfg.MediaServerSettings.Kind != MediaServerKindEmby {
		t.Fatalf("migrated kind = %q", cfg.MediaServerSettings.Kind)
	}
	saved, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(saved, []byte(`"emby_settings"`)) {
		t.Fatalf("legacy emby_settings should be removed after migration: %s", string(saved))
	}
	if !bytes.Contains(saved, []byte(`"media_server_settings"`)) {
		t.Fatalf("media_server_settings missing after migration: %s", string(saved))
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
	if cfg.MediaServerSettings.AddressUrl != "http://127.0.0.1:8096" {
		t.Fatalf("emby address url = %q", cfg.MediaServerSettings.AddressUrl)
	}
}

func TestSettingsSaveNormalizesTimelineFixerSettings(t *testing.T) {
	configDir := t.TempDir()
	cfg := NewSettings(configDir)
	cfg.MediaServerSettings.AddressUrl = "http://127.0.0.1:8096/"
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
	cfg.MediaServerSettings.AddressUrl = "http://127.0.0.1:8096/"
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
