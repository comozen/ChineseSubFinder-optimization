package v1

import (
	"context"
	"net/http"
	"strconv"

	"github.com/ChineseSubFinder/ChineseSubFinder/internal/dao"
	"github.com/ChineseSubFinder/ChineseSubFinder/internal/models"

	backend2 "github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// DeleteTask 删除一条任务记录，任务产出的文件保留在原位置
func (cb *ControllerBase) DeleteTask(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "DeleteTask", err)
	}()

	recordID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return
	}

	// 记录还在翻译时先终止，否则后台任务会继续消耗 token
	if cancel, bok := translateTasks.Load(uint(recordID)); bok {
		cancel.(context.CancelFunc)()
		translateTasks.Delete(uint(recordID))
		cb.log.Infoln("DeleteTask cancel running task", recordID)
	}

	// 硬删除：记录和缓存的源字幕一起清掉，不再保留软删除标记
	err = dao.GetDb().Unscoped().Delete(&models.TaskRecord{}, recordID).Error
	if err != nil {
		return
	}

	cb.log.Infoln("DeleteTask", recordID)

	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "ok"})
}
