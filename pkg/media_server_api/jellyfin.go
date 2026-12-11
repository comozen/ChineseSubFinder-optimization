package media_server_api

import (
	"fmt"

	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/types/media_server"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

type jellyfinApi struct {
	log *logrus.Logger
}

// Jellyfin 12 只接受 Authorization 头，api_key 查询参数和 X-Emby-Token 都会 401
func (j *jellyfinApi) request(ms *settings.MediaServerSettings) *resty.Request {
	return createClient().R().SetHeader("Authorization", fmt.Sprintf(`MediaBrowser Token="%s"`, ms.APIKey))
}

func (j *jellyfinApi) Check(ms *settings.MediaServerSettings) error {
	resp, err := j.request(ms).Get(ms.AddressUrl + "/System/Info")
	if err != nil {
		return err
	}
	return checkResponse("jellyfin", resp)
}

func (j *jellyfinApi) ListRecentItems(ms *settings.MediaServerSettings, maxRequestVideoNumber int) (media_server.RecentlyItems, error) {
	var recItems media_server.RecentlyItems
	recItems.Items = make([]media_server.RecentlyItem, 0)

	resp, err := j.request(ms).
		SetQueryParams(recentItemsQueryParams(maxRequestVideoNumber)).
		SetResult(&recItems).
		Get(ms.AddressUrl + "/Items")
	if err != nil {
		return media_server.RecentlyItems{}, err
	}
	if err = checkResponse("jellyfin", resp); err != nil {
		return media_server.RecentlyItems{}, err
	}

	return recItems, nil
}

func (j *jellyfinApi) RefreshItem(ms *settings.MediaServerSettings, id string) error {
	resp, err := j.request(ms).
		SetQueryParams(map[string]string{
			"metadataRefreshMode": "Default",
			"imageRefreshMode":    "Default",
			"replaceAllMetadata":  "false",
			"replaceAllImages":    "false",
		}).
		Post(ms.AddressUrl + "/Items/" + id + "/Refresh")
	if err != nil {
		return err
	}
	if j.log != nil {
		j.log.Debugln("jellyfin RefreshItem status:", resp.StatusCode())
	}
	return checkResponse("jellyfin", resp)
}
