package media_server_api

import (
	"errors"

	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/comozen/SubHUB/pkg/types/media_server"
	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

type embyApi struct {
	log *logrus.Logger
}

func (em *embyApi) request(ms *settings.MediaServerSettings) *resty.Request {
	return createClient().R().SetQueryParam("api_key", ms.APIKey)
}

func (em *embyApi) Check(ms *settings.MediaServerSettings) error {
	var users media_server.Users
	resp, err := em.request(ms).
		SetResult(&users).
		Get(ms.AddressUrl + "/emby/Users/Query")
	if err != nil {
		return err
	}
	if err = checkResponse("emby", resp); err != nil {
		return err
	}
	if len(users.Items) <= 0 {
		return errors.New("your emby api key can't get info from emby server")
	}
	return nil
}

func (em *embyApi) ListRecentItems(ms *settings.MediaServerSettings, maxRequestVideoNumber int) (media_server.RecentlyItems, error) {
	var recItems media_server.RecentlyItems
	recItems.Items = make([]media_server.RecentlyItem, 0)

	resp, err := em.request(ms).
		SetQueryParams(recentItemsQueryParams(maxRequestVideoNumber)).
		SetResult(&recItems).
		Get(ms.AddressUrl + "/emby/Items")
	if err != nil {
		return media_server.RecentlyItems{}, err
	}
	if err = checkResponse("emby", resp); err != nil {
		return media_server.RecentlyItems{}, err
	}

	return recItems, nil
}

func (em *embyApi) RefreshItem(ms *settings.MediaServerSettings, id string) error {
	resp, err := em.request(ms).
		SetQueryParam("Recursive", "true").
		Post(ms.AddressUrl + "/emby/Items/" + id + "/Refresh")
	if err != nil {
		return err
	}
	if em.log != nil {
		em.log.Debugln("emby RefreshItem status:", resp.StatusCode())
	}
	return checkResponse("emby", resp)
}
