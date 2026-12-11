package base

import (
	"net/http"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/common"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/web_token"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) LogoutHandler(c *gin.Context) {

	// 注销
	common.SetAccessToken("")
	if err := web_token.Save(""); err != nil {
		cb.fileDownloader.Log.Warningln("LogoutHandler.SaveAccessToken", err)
	}
	c.JSON(http.StatusOK, backend.ReplyCommon{Message: "ok, need ReLogin"})
}
