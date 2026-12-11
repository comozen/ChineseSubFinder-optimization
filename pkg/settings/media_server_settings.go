package settings

import (
	"github.com/comozen/SubHUB/pkg/types/common"
)

const (
	MediaServerKindEmby     = "emby"
	MediaServerKindJellyfin = "jellyfin"
)

type MediaServerSettings struct {
	Kind                  string `json:"kind"`                     // emby / jellyfin
	Enable                bool   `json:"enable"`                   // 是否启用
	AddressUrl            string `json:"address_url"`              // 内网服务器的 url
	APIKey                string `json:"api_key"`                  // API key
	MaxRequestVideoNumber int    `json:"max_request_video_number"` // 最大请求获取视频的数量
	Threads               int    `json:"threads"`                  // 同时扫描的并发数
}

func NewMediaServerSettings() *MediaServerSettings {
	return &MediaServerSettings{
		Kind:                  MediaServerKindEmby,
		MaxRequestVideoNumber: 500,
		Threads:               4,
	}
}

// NormalizeKind 未知或空值一律按 Emby 处理，兼容没有 kind 字段的老配置
func (m *MediaServerSettings) NormalizeKind() string {
	if m.Kind == MediaServerKindJellyfin {
		return MediaServerKindJellyfin
	}
	return MediaServerKindEmby
}

func (m *MediaServerSettings) IsConfigured() bool {
	return m.Enable || m.AddressUrl != "" || m.APIKey != ""
}

func (m *MediaServerSettings) Check() {
	m.Kind = m.NormalizeKind()

	if m.MaxRequestVideoNumber < common.MediaServerGetItemsLimitMin ||
		m.MaxRequestVideoNumber > common.MediaServerGetItemsLimitMax {

		m.MaxRequestVideoNumber = common.MediaServerGetItemsLimitMin
	}

	if m.Threads < 1 || m.Threads > 6 {
		m.Threads = 6
	}
}
