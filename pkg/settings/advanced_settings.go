package settings

import (
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/local_http_proxy_server"
)

type AdvancedSettings struct {
	ProxySettings   *ProxySettings  `json:"proxy_settings"`
	TmdbApiSettings TmdbApiSettings `json:"tmdb_api_settings"`
	SubNameFormatter int            `json:"sub_name_formatter"` // 字幕命名格式(默认不填写或者超出范围，则为 emby 格式)，0，emby 支持的的格式（AAA.chinese(简英,subhd).ass or AAA.chinese(简英,xunlei).default.ass），1常规格式（兼容性更好，AAA.zh.ass or AAA.zh.default.ass）
	CustomVideoExts []string        `json:"custom_video_exts""` // 自定义视频扩展名，是在原有基础上新增。
	FixTimeLine     bool            `json:"fix_time_line"`      // 开启校正字幕时间轴，默认 false
	// SubtitleSearchSites 字幕搜索站点地址模板，关键词用 %s 占位，为空则不提供搜索入口
	SubtitleSearchSites []string `json:"subtitle_search_sites"`
}

func NewAdvancedSettings() *AdvancedSettings {
	return &AdvancedSettings{
		ProxySettings:   NewProxySettings(false, "http", local_http_proxy_server.LocalHttpProxyPort, "127.0.0.1", "10809", "", ""),
		TmdbApiSettings: *NewTmdbApiSettings(false, "", false),
		CustomVideoExts:     make([]string, 0),
		SubtitleSearchSites: make([]string, 0),
	}
}

func (a *AdvancedSettings) ensureDefaults() {
	defaults := NewAdvancedSettings()

	if a.ProxySettings == nil {
		a.ProxySettings = defaults.ProxySettings
	}
	if a.CustomVideoExts == nil {
		a.CustomVideoExts = defaults.CustomVideoExts
	}
	if a.SubtitleSearchSites == nil {
		a.SubtitleSearchSites = defaults.SubtitleSearchSites
	}
}
