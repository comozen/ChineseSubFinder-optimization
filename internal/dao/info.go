package dao

import (
	"github.com/comozen/SubHUB/internal/models"
	"github.com/comozen/SubHUB/pkg"
	"github.com/comozen/SubHUB/pkg/settings"
)

func UpdateInfo(version string, curSettings *settings.Settings) *models.Info {
	var infos []models.Info
	GetDb().Find(&infos)

	mediaServerName := "None"
	if ms := curSettings.MediaServerSettings; ms != nil && ms.Enable == true {
		if ms.NormalizeKind() == settings.MediaServerKindJellyfin {
			mediaServerName = "Jellyfin"
		} else {
			mediaServerName = "Emby"
		}
	}
	if len(infos) == 0 {
		// 不存在则新增
		saveInfo := &models.Info{
			Id:           pkg.RandStringBytesMaskImprSrcSB(64),
			MediaServer:  mediaServerName,
			Version:      version,
			EnableApiKey: curSettings.ExperimentalFunction.ApiKeySettings.Enabled,
		}
		GetDb().Save(saveInfo)

		return saveInfo
	} else {
		// 存在则更新
		infos[0].Version = version
		infos[0].MediaServer = mediaServerName
		infos[0].EnableApiKey = curSettings.ExperimentalFunction.ApiKeySettings.Enabled
		GetDb().Save(&infos[0])
		return &infos[0]
	}
}
