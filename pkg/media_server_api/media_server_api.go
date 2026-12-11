package media_server_api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/types/media_server"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

const timeOut = 5 * time.Minute

// MediaServer 只约束“做什么”，路径、认证和刷新参数由各实现负责
type MediaServer interface {
	Check(ms *settings.MediaServerSettings) error
	ListRecentItems(ms *settings.MediaServerSettings, maxRequestVideoNumber int) (media_server.RecentlyItems, error)
	RefreshItem(ms *settings.MediaServerSettings, id string) error
}

func New(kind string, log *logrus.Logger) MediaServer {
	if kind == settings.MediaServerKindJellyfin {
		return &jellyfinApi{log: log}
	}
	return &embyApi{log: log}
}

func createClient() *resty.Client {
	// 见 https://github.com/comozen/SubHUB/issues/140
	return resty.New().SetTransport(&http.Transport{
		DisableKeepAlives:   true,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
	}).RemoveProxy().SetTimeout(timeOut)
}

func recentItemsQueryParams(maxRequestVideoNumber int) map[string]string {
	return map[string]string{
		"IsUnaired":        "false",
		"Limit":            fmt.Sprintf("%d", maxRequestVideoNumber),
		"Recursive":        "true",
		"SortOrder":        "Descending",
		"IncludeItemTypes": "Episode,Movie",
		"Filters":          "IsNotFolder",
		"SortBy":           "DateCreated",
		"Fields":           "Path",
	}
}

func checkResponse(serverName string, resp *resty.Response) error {
	if resp.IsError() {
		return fmt.Errorf("%s api error: status=%d body=%s", serverName, resp.StatusCode(), resp.String())
	}
	return nil
}
