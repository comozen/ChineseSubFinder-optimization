package base

import (
	"net/http"

	"github.com/comozen/SubHUB/pkg"

	"github.com/comozen/SubHUB/pkg/settings"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) DefSettingsHandler(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "DefSettingsHandler", err)
	}()

	c.JSON(http.StatusOK, settings.NewSettings(pkg.ConfigRootDirFPath()))
}
