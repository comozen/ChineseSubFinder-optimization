package v1

import (
	"fmt"
	"net/http"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/mix_media_info"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
	"github.com/Tnze/go.num/v2/zh"
	"github.com/jinzhu/now"
	PTN "github.com/middelink/go-parse-torrent-name"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/decode"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg"

	backend2 "github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

func (cb *ControllerBase) PreviewCleanUp(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "PreviewCleanUp", err)
	}()

	if len(cb.downloader.PreviewQueue.ListJob()) > 0 {
		c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "false"})
		return
	}

	err = pkg.ClearVideoAndSubPreviewCacheFolder()
	if err != nil {
		return
	}
	c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "true"})
	return
}

func (cb *ControllerBase) PreviewSearchOtherWeb(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "PreviewSearchOtherWeb", err)
	}()

	searchOtherWeb := SearchOtherWebReq{}
	err = c.ShouldBindJSON(&searchOtherWeb)
	if err != nil {
		return
	}

	if pkg.IsFile(searchOtherWeb.VideoFPath) == false {
		c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "video file not found"})
		return
	}

	mixMediaInfo, err := mix_media_info.GetMixMediaInfo(cb.fileDownloader.MediaInfoDealers,
		searchOtherWeb.VideoFPath, searchOtherWeb.IsMovie)
	if err != nil {
		return
	}

	// 搜索网站的地址模板，关键词用 %s 占位，由用户在设置中自行填写
	searchOtherWebReply := SearchOtherWebReply{}
	searchOtherWebReply.SearchUrls = make([]string, 0)
	for _, site := range settings.Get().AdvancedSettings.SubtitleSearchSites {
		if site == "" {
			continue
		}
		searchOtherWebReply.SearchUrls = append(searchOtherWebReply.SearchUrls, site)
	}

	year, err := now.Parse(mixMediaInfo.Year)
	if err != nil {
		return
	}
	strYear := fmt.Sprintf("%d", year.Year())
	// 返回多种关键词
	searchOtherWebReply.KeyWords = make([]string, 0)
	// imdb id
	searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.ImdbId)

	if searchOtherWeb.IsMovie == true {
		// 电影
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn+" "+strYear)
		if mixMediaInfo.TitleCn != mixMediaInfo.TitleEn {
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn+" "+strYear)
		}
		if mixMediaInfo.TitleCn != mixMediaInfo.OriginalTitle && mixMediaInfo.OriginalTitle != mixMediaInfo.TitleEn {
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle+" "+strYear)
		}
	} else {
		// 电视剧
		var ptn *PTN.TorrentInfo
		ptn, err = decode.GetVideoInfoFromFileName(searchOtherWeb.VideoFPath)
		if err != nil {
			return
		}
		seasonKeyWord0 := " 第" + zh.Uint64(ptn.Season).String() + "季"
		seasonKeyWord1 := fmt.Sprintf(" S%02d", ptn.Season)
		seasonKeyWord2 := " " + pkg.GetEpisodeKeyName(ptn.Season, ptn.Episode, true)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn+seasonKeyWord0)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn+seasonKeyWord1)
		searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleCn+seasonKeyWord2)
		if mixMediaInfo.TitleCn != mixMediaInfo.TitleEn {
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn+seasonKeyWord0)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn+seasonKeyWord1)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.TitleEn+seasonKeyWord2)
		}
		if mixMediaInfo.TitleCn != mixMediaInfo.OriginalTitle && mixMediaInfo.OriginalTitle != mixMediaInfo.TitleEn {
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle+seasonKeyWord0)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle+seasonKeyWord1)
			searchOtherWebReply.KeyWords = append(searchOtherWebReply.KeyWords, mixMediaInfo.OriginalTitle+seasonKeyWord2)
		}
	}

	c.JSON(http.StatusOK, searchOtherWebReply)
}

func (cb *ControllerBase) PreviewVideoFPath2IMDBInfo(c *gin.Context) {
	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "PreviewVideoFPath2IMDBInfo", err)
	}()

	searchOtherWeb := VideoFPath2IMDBInfoReq{}
	err = c.ShouldBindJSON(&searchOtherWeb)
	if err != nil {
		return
	}

	if pkg.IsFile(searchOtherWeb.VideoFPath) == false {
		c.JSON(http.StatusOK, backend2.ReplyCommon{Message: "video file not found"})
		return
	}

	mixMediaInfo, err := mix_media_info.GetMixMediaInfo(cb.fileDownloader.MediaInfoDealers,
		searchOtherWeb.VideoFPath, searchOtherWeb.IsMovie)
	if err != nil {
		return
	}

	c.JSON(http.StatusOK, &mixMediaInfo)
}

type SearchOtherWebReq struct {
	VideoFPath string `json:"video_f_path"`
	IsMovie    bool   `json:"is_movie"`
}

type SearchOtherWebReply struct {
	KeyWords   []string `json:"key_words"`
	SearchUrls []string `json:"search_url"`
}

type VideoFPath2IMDBInfoReq struct {
	VideoFPath string `json:"video_f_path"`
	IsMovie    bool   `json:"is_movie"`
}
