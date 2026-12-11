package base

import (
	"net/http"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg"

	backend2 "github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"

	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) CheckPathHandler(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "CheckPathHandler", err)
	}()

	reqCheckPath := backend2.ReqCheckPath{}
	err = c.ShouldBindJSON(&reqCheckPath)
	if err != nil {
		return
	}

	if pkg.IsDir(reqCheckPath.Path) == true {
		c.JSON(http.StatusOK, backend2.ReplyCheckPath{
			Valid: true,
		})
	} else {
		c.JSON(http.StatusOK, backend2.ReplyCheckPath{
			Valid: false,
		})
	}
}
