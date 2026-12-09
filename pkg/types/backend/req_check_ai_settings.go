package backend

import "github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"

type ReqCheckAiSettings struct {
	Provider      string                 `json:"provider"`
	BaseUrl       string                 `json:"base_url"`
	APIKey        string                 `json:"api_key"`
	ProxySettings settings.ProxySettings `json:"proxy_settings"`
}
