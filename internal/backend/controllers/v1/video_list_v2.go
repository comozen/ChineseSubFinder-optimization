package v1

import (
	"fmt"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/search"

	embyHelper "github.com/ChineseSubFinder/ChineseSubFinder/pkg/logic/emby_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/ffmpeg_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/sub_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/video_list_helper"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/path_helper"
	backend2 "github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// RefreshMainList 重构后的视频列表，比如 x:\电影\壮志凌云\壮志凌云.mp4 或者是连续剧的 x:\连续剧\绝命毒师 根目录
func (cb *ControllerBase) RefreshMainList(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "RefreshMainList", err)
	}()

	if cb.videoScanAndRefreshHelperLocker.Lock() == false {
		// 已经在执行，跳过
		c.JSON(http.StatusOK, backend2.ReplyRefreshVideoList{
			Status: "running"})
		return
	}
	cb.videoScanAndRefreshHelperIsRunning = true

	go func() {

		startT := time.Now()
		cb.log.Infoln("------------------------------------")
		cb.log.Infoln("Video Scan Started By webui...")

		pathUrlMap := cb.GetPathUrlMap()
		cb.log.Infoln("---------------------------------")
		cb.log.Infoln("GetPathUrlMap")
		for s, s2 := range pathUrlMap {
			cb.log.Infoln("pathUrlMap", s, s2)
		}
		cb.log.Infoln("---------------------------------")

		defer func() {
			cb.videoScanAndRefreshHelperIsRunning = false
			cb.videoScanAndRefreshHelperLocker.Unlock()
			cb.log.Infoln("Video Scan Finished By webui, cost:", time.Since(startT).Minutes(), "min")
			cb.log.Infoln("------------------------------------")
		}()

		var err2 error
		cb.videoScanAndRefreshHelperErrMessage = ""
		var mainList *backend2.NormalScanVideoResult
		mainList, err2 = cb.videoListHelper.RefreshMainList()
		if err2 != nil {
			cb.log.Errorln("RefreshMainList", err2)
			cb.videoScanAndRefreshHelperErrMessage = err2.Error()
			return
		}
		err2 = cb.downloader.SetMovieAndSeasonInfoV2(mainList)
		if err2 != nil {
			cb.log.Errorln("SetMovieAndSeasonInfoV2", err2)
			cb.videoScanAndRefreshHelperErrMessage = err2.Error()
			return
		}
		// 手动刷新媒体库时字幕信息缓存一并作废，下次打开媒体库重新扫盘和 ffprobe
		cb.videoListHelper.ClearSubInfoCache()

		embySettings := settings.Get().EmbySettings
		if embySettings != nil && embySettings.Enable == true {
			emHelper := embyHelper.NewEmbyHelper(cb.fileDownloader.MediaInfoDealers)
			if err3 := emHelper.RebuildItemIDCache(embySettings); err3 != nil {
				cb.log.Errorln("RefreshMainList.RebuildItemIDCache", err3)
			}
		}
	}()

	c.JSON(http.StatusOK, backend2.ReplyRefreshVideoList{
		Status: "running"})
	return
}

// VideoMainList 获取电影和连续剧的基础结构
func (cb *ControllerBase) VideoMainList(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "MoviePoster", err)
	}()
	outMovieInfos, outSeasonInfo, err := cb.downloader.GetMovieInfoAndSeasonInfoV2()
	if err != nil {
		cb.log.Errorln("GetMovieInfoAndSeasonInfoV2", err)
		return
	}

	c.JSON(http.StatusOK, backend2.ReplyMainList{
		MovieInfos:  outMovieInfos,
		SeasonInfos: outSeasonInfo,
	})
}

// MoviePoster 获取电影海报
func (cb *ControllerBase) MoviePoster(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "MoviePoster", err)
	}()

	movieInfo := backend2.MovieInfoV2{}
	err = c.ShouldBindJSON(&movieInfo)
	if err != nil {
		return
	}

	// 然后还需要将这个全路径信息转换为 静态文件服务器对应的路径返回给前端
	desUrl, found := findSharePrefixPath(cb.GetPathUrlMap(), movieInfo.MainRootDirFPath)
	posterFPath := cb.videoListHelper.GetMoviePoster(movieInfo.VideoFPath)
	if found == false {
		cb.log.Warningln(fmt.Sprintf("MoviePoster.GetPathUrlMap can not find url for path %s", movieInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, backend2.PosterInfo{})
		return
	}
	posterUrl := path_helper.ChangePhysicalPathToSharePath(posterFPath, movieInfo.MainRootDirFPath, desUrl)

	c.JSON(http.StatusOK, backend2.PosterInfo{
		Url: posterUrl,
	})
}

// SeriesPoster 从一个连续剧的根目录中，获取连续剧的海报
func (cb *ControllerBase) SeriesPoster(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "SeriesPoster", err)
	}()

	seriesInfo := backend2.SeasonInfoV2{}
	err = c.ShouldBindJSON(&seriesInfo)
	if err != nil {
		return
	}

	// 然后还需要将这个全路径信息转换为 静态文件服务器对应的路径返回给前端
	desUrl, found := findSharePrefixPath(cb.GetPathUrlMap(), seriesInfo.MainRootDirFPath)
	posterFPath := cb.videoListHelper.GetSeriesPoster(seriesInfo.RootDirPath)
	if found == false {
		cb.log.Warningln(fmt.Sprintf("SeriesPoster.GetPathUrlMap can not find url for path %s", seriesInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, backend2.PosterInfo{})
		return
	}
	posterUrl := path_helper.ChangePhysicalPathToSharePath(posterFPath, seriesInfo.MainRootDirFPath, desUrl)

	c.JSON(http.StatusOK, backend2.PosterInfo{
		Url: posterUrl,
	})
}

// OneMovieSubs 由一部电影去搜索其当前目录下的对应字幕
func (cb *ControllerBase) OneMovieSubs(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "OneMovieSubs", err)
	}()

	movieInfo := backend2.MovieInfoV2{}
	err = c.ShouldBindJSON(&movieInfo)
	if err != nil {
		return
	}

	// 然后还需要将这个全路径信息转换为 静态文件服务器对应的路径返回给前端
	desUrl, found := findSharePrefixPath(cb.GetPathUrlMap(), movieInfo.MainRootDirFPath)

	// 命中缓存就不再扫盘和 ffprobe
	cacheEntry, hit := cb.videoListHelper.GetMovieSubCache(movieInfo.VideoFPath)
	if hit == false {
		var matchedSubs []string
		matchedSubs, err = sub_helper.SearchMatchedSubFileByOneVideo(cb.log, movieInfo.VideoFPath)
		if err != nil {
			cb.log.Errorln("OneMovieSubs.SearchMatchedSubFileByOneVideo", err)
			return
		}
		cacheEntry = video_list_helper.MovieSubCacheEntry{
			SubFPathList: matchedSubs,
			EmbeddedSubs: cb.probeEmbeddedSubs(movieInfo.VideoFPath),
		}
		cb.videoListHelper.PutMovieSubCache(movieInfo.VideoFPath, cacheEntry)
	}

	subFPathList := cacheEntry.SubFPathList
	movieSubsInfo := backend2.MovieSubsInfo{
		SubUrlList:   make([]string, 0),
		SubFPathList: append(make([]string, 0), subFPathList...),
		EmbeddedSubs: cacheEntry.EmbeddedSubs,
	}
	if found == false {
		cb.log.Warningln(fmt.Sprintf("OneMovieSubs.GetPathUrlMap can not find url for path %s", movieInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, movieSubsInfo)
		return
	}
	// 将匹配到的字幕文件转换为 URL
	for _, sub := range subFPathList {
		subUrl := path_helper.ChangePhysicalPathToSharePath(sub, movieInfo.MainRootDirFPath, desUrl)
		movieSubsInfo.SubUrlList = append(movieSubsInfo.SubUrlList, subUrl)
	}
	movieSubsInfo.VideoUrl = path_helper.ChangePhysicalPathToSharePath(movieInfo.VideoFPath, movieInfo.MainRootDirFPath, desUrl)

	c.JSON(http.StatusOK, movieSubsInfo)
}

func (cb *ControllerBase) OneSeriesSubs(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "OneSeriesSubs", err)
	}()

	seriesInfo := backend2.SeasonInfoV2{}
	err = c.ShouldBindJSON(&seriesInfo)
	if err != nil {
		return
	}

	// 然后还需要将这个全路径信息转换为 静态文件服务器对应的路径返回给前端
	desUrl, found := findSharePrefixPath(cb.GetPathUrlMap(), seriesInfo.MainRootDirFPath)

	// 命中缓存就不再遍历目录和 ffprobe
	seasonInfo, hit := cb.videoListHelper.GetSeriesSubCache(seriesInfo.RootDirPath)
	if hit == false {
		seasonInfo, err = search.SeriesAllEpsAndSubtitles(cb.log, seriesInfo.RootDirPath)
		if err != nil {
			cb.log.Errorln("OneSeriesSubs.SeriesAllEpsAndSubtitles", err)
			return
		}

		cb.fillSeriesEmbeddedSubs(seasonInfo)
		cb.videoListHelper.PutSeriesSubCache(seriesInfo.RootDirPath, seasonInfo)
	}

	if found == false {
		cb.log.Warningln(fmt.Sprintf("OneSeriesSubs.GetPathUrlMap can not find url for path %s", seriesInfo.MainRootDirFPath))
		c.JSON(http.StatusOK, seasonInfo)
		return
	}

	for i, videoInfo := range seasonInfo.OneVideoInfos {
		for _, subFPath := range videoInfo.SubFPathList {
			subUrl := path_helper.ChangePhysicalPathToSharePath(subFPath, seriesInfo.MainRootDirFPath, desUrl)
			seasonInfo.OneVideoInfos[i].SubUrlList = append(seasonInfo.OneVideoInfos[i].SubUrlList, subUrl)
		}

		videoUrl := path_helper.ChangePhysicalPathToSharePath(videoInfo.VideoFPath, seriesInfo.MainRootDirFPath, desUrl)
		seasonInfo.OneVideoInfos[i].VideoUrl = videoUrl
	}

	c.JSON(http.StatusOK, seasonInfo)
}

// EmbeddedSubContent 把视频内封字幕的某条字幕轨导出为文本，供前端预览
func (cb *ControllerBase) EmbeddedSubContent(c *gin.Context) {

	var err error
	defer func() {
		cb.ErrorProcess(c, "EmbeddedSubContent", err)
	}()

	req := backend2.ReqEmbeddedSubContent{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		return
	}

	var content string
	content, err = ffmpeg_helper.ExportEmbeddedSubContent(req.VideoFPath, req.StreamIndex)
	if err != nil {
		cb.log.Errorln("EmbeddedSubContent.ExportEmbeddedSubContent", req.VideoFPath, req.StreamIndex, err)
		return
	}

	c.JSON(http.StatusOK, backend2.ReplyEmbeddedSubContent{Content: content})
}

// probeEmbeddedSubs 探测失败时降级为空列表，不影响字幕列表本身
func (cb *ControllerBase) probeEmbeddedSubs(videoFPath string) []backend2.EmbeddedSubInfo {

	subs, err := ffmpeg_helper.ProbeEmbeddedTextSubs(videoFPath)
	if err != nil {
		cb.log.Warningln("probeEmbeddedSubs", videoFPath, err)
		return make([]backend2.EmbeddedSubInfo, 0)
	}

	out := make([]backend2.EmbeddedSubInfo, 0, len(subs))
	for _, sub := range subs {
		out = append(out, backend2.EmbeddedSubInfo{
			Index:     sub.Index,
			Codec:     sub.Codec,
			Language:  sub.Language,
			Title:     sub.Title,
			IsDefault: sub.IsDefault,
			IsForced:  sub.IsForced,
		})
	}

	return out
}

func (cb *ControllerBase) fillSeriesEmbeddedSubs(seasonInfo *backend2.SeasonInfo) {

	const maxConcurrent = 8
	sem := make(chan struct{}, maxConcurrent)
	wg := sync.WaitGroup{}

	for i := range seasonInfo.OneVideoInfos {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			seasonInfo.OneVideoInfos[index].EmbeddedSubs = cb.probeEmbeddedSubs(seasonInfo.OneVideoInfos[index].VideoFPath)
		}(i)
	}
	wg.Wait()
}

func findSharePrefixPath(pathURLMap map[string]string, mediaRootPath string) (string, bool) {
	if sharePrefixPath, found := pathURLMap[mediaRootPath]; found == true {
		return sharePrefixPath, true
	}

	cleanMediaRootPath := filepath.Clean(mediaRootPath)
	for pathKey, sharePrefixPath := range pathURLMap {
		if filepath.Clean(pathKey) == cleanMediaRootPath {
			return sharePrefixPath, true
		}
	}

	return "", false
}
