package ai_helper

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
)

const (
	requestTimeout = 30 * time.Second
	// 失败原因里回显服务端响应，限制长度避免把整页内容塞进提示
	maxErrorBodyLen = 512
)

// CheckConnection 用最小请求验证 AI 服务的地址与密钥是否可用，返回是否成功与失败原因
func CheckConnection(provider, baseUrl, apiKey, proxyUrl string) (bool, string) {

	endpoint := strings.TrimSuffix(strings.TrimSpace(baseUrl), "/")
	if endpoint == "" {
		return false, "接口地址不能为空"
	}
	endpoint += "/models"

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return false, err.Error()
	}

	if provider == settings.AiProviderClaude {
		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")
	} else if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{Timeout: requestTimeout}
	if proxyUrl != "" {
		proxy, perr := url.Parse(proxyUrl)
		if perr != nil {
			return false, perr.Error()
		}
		client.Transport = &http.Transport{Proxy: http.ProxyURL(proxy)}
	}

	resp, err := client.Do(req)
	if err != nil {
		return false, err.Error()
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true, ""
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyLen))
	return false, fmt.Sprintf("HTTP %d %s", resp.StatusCode, strings.TrimSpace(string(body)))
}
