package v1

import (
	"net/http"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/downloader"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/hls_center"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/lock"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/file_downloader"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/video_list_helper"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ControllerBase struct {
	log                                 *logrus.Logger
	fileDownloader                      *file_downloader.FileDownloader
	downloader                          *downloader.Downloader
	pathUrlMap                          map[string]string
	videoListHelper                     *video_list_helper.VideoListHelper
	hslCenter                           *hls_center.Center
	videoScanAndRefreshHelperIsRunning  bool
	videoScanAndRefreshHelperLocker     lock.Lock
	videoScanAndRefreshHelperErrMessage string
	restartSignal                       chan interface{}
}

func NewControllerBase(
	fileDownloader *file_downloader.FileDownloader,
	downloader *downloader.Downloader,
	restartSignal chan interface{},
) *ControllerBase {
	cb := &ControllerBase{
		log:                             fileDownloader.Log,
		fileDownloader:                  fileDownloader,
		downloader:                      downloader,
		pathUrlMap:                      make(map[string]string),
		videoListHelper:                 video_list_helper.NewVideoListHelper(fileDownloader.Log),
		hslCenter:                       hls_center.NewCenter(fileDownloader.Log),
		videoScanAndRefreshHelperLocker: lock.NewLock(),
		restartSignal:                   restartSignal,
	}

	return cb
}

func (cb *ControllerBase) SetPathUrlMapItem(path string, url string) {
	cb.pathUrlMap[path] = url
}

// GetPathUrlMap x://电影 -- /movie_dir_0  or x://电视剧 -- /series_dir_0
func (cb *ControllerBase) GetPathUrlMap() map[string]string {
	return cb.pathUrlMap
}

func (cb *ControllerBase) Close() {
	cb.videoScanAndRefreshHelperLocker.Close()
}

func (cb *ControllerBase) GetVersion() string {
	return "v1"
}

func (cb *ControllerBase) ErrorProcess(c *gin.Context, funcName string, err error) {
	if err != nil {
		cb.log.Errorln(funcName, err.Error())
		c.JSON(http.StatusInternalServerError, backend.ReplyCommon{Message: err.Error()})
	}
}
