package v1

import (
	"net/http"
	"strconv"

	"github.com/ChineseSubFinder/ChineseSubFinder/internal/dao"
	"github.com/ChineseSubFinder/ChineseSubFinder/internal/models"

	backend2 "github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// DeleteTranslateRecord 删除一条翻译记录，译文文件保留在原位置
func (cb *ControllerBase) DeleteTranslateRecord(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "DeleteTranslateRecord", err)
	}()

	recordID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return
	}

	err = dao.GetDb().Delete(&models.TranslateRecord{}, recordID).Error
	if err != nil {
		return
	}

	cb.log.Infoln("DeleteTranslateRecord", recordID)

	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
}
