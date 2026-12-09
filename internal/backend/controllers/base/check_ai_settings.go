package base

import (
	"net/http"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/ai_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/local_http_proxy_server"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) CheckAiSettingsHandler(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "CheckAiSettingsHandler", err)
	}()

	req := backend.ReqCheckAiSettings{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		return
	}

	// 备份一份
	bkProxySettings := settings.Get().AdvancedSettings.ProxySettings.CopyOne()
	// 赋值 Web 传递过来的需要测试的代理参数
	settings.Get().AdvancedSettings.ProxySettings = &req.ProxySettings
	defer func() {
		// 还原
		settings.Get().AdvancedSettings.ProxySettings = bkProxySettings
		err = local_http_proxy_server.SetProxyInfo(settings.Get().AdvancedSettings.ProxySettings.GetInfos())
		if err != nil {
			return
		}
		local_http_proxy_server.GetProxyUrl()
	}()
	// 设置代理
	err = local_http_proxy_server.SetProxyInfo(settings.Get().AdvancedSettings.ProxySettings.GetInfos())
	if err != nil {
		return
	}

	alive, message := ai_helper.CheckConnection(req.Provider, req.BaseUrl, req.APIKey, local_http_proxy_server.GetProxyUrl())
	if alive == false {
		cb.fileDownloader.Log.Errorln("CheckAiSettingsHandler", message)
		c.JSON(http.StatusOK, backend.ReplyCommon{Message: message})
		return
	}

	cb.fileDownloader.Log.Infoln("CheckAiSettingsHandler alive")
	c.JSON(http.StatusOK, backend.ReplyCommon{Message: "true"})
}
