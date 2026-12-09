package v1

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/ChineseSubFinder/ChineseSubFinder/internal/dao"
	"github.com/ChineseSubFinder/ChineseSubFinder/internal/models"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/ffmpeg_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/local_http_proxy_server"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/sub_translate"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/translate_eval"

	backend2 "github.com/ChineseSubFinder/ChineseSubFinder/pkg/types/backend"
	"github.com/gin-gonic/gin"
)

// translateMaxTokens 推理模型的 reasoning_content 会先占掉输出额度，按整片规模留足余量
const translateMaxTokens = 128000

// TranslateEmbeddedSub 受理一条内置字幕轨的 AI 翻译，立即返回记录 ID。
// 导出源字幕轨在 4K 文件上要扫描全片，耗时以分钟计，所以整条链路都放在后台。
func (cb *ControllerBase) TranslateEmbeddedSub(c *gin.Context) {

	var err error
	defer func() {
		// 统一的异常处理
		cb.ErrorProcess(c, "TranslateEmbeddedSub", err)
	}()

	req := backend2.ReqTranslateEmbedded{}
	err = c.ShouldBindJSON(&req)
	if err != nil {
		return
	}

	aiSettings := settings.Get().AiSettings
	if aiSettings == nil || aiSettings.Enable == false {
		err = errors.New("AI 能力未启用，请先在设置里配置")
		return
	}
	if aiSettings.BaseUrl == "" || aiSettings.Model == "" {
		err = errors.New("AI 接口地址或模型未配置")
		return
	}

	// ffprobe 只读文件头，拿源语言不会卡住接口
	sourceLang := ""
	if subs, perr := ffmpeg_helper.ProbeEmbeddedTextSubs(req.VideoFPath); perr == nil {
		for _, sub := range subs {
			if sub.Index == req.StreamIndex {
				sourceLang = sub.Language
				break
			}
		}
	}

	record := models.TranslateRecord{
		VideoFPath:  req.VideoFPath,
		VideoName:   filepath.Base(req.VideoFPath),
		StreamIndex: req.StreamIndex,
		SourceLang:  sourceLang,
		TargetLang:  "zh",
		ModelName:   aiSettings.Model,
		Status:      models.TranslateStatusRunning,
		Stage:       models.TranslateStageExporting,
		BatchSize:   sub_translate.DefaultBatchSize,
	}
	err = dao.GetDb().Create(&record).Error
	if err != nil {
		return
	}

	client := &translate_eval.LLMClient{
		Provider:    aiSettings.Provider,
		BaseUrl:     aiSettings.BaseUrl,
		APIKey:      aiSettings.APIKey,
		Model:       aiSettings.Model,
		ProxyUrl:    local_http_proxy_server.GetProxyUrl(),
		Temperature: 0.2,
		MaxTokens:   translateMaxTokens,
	}

	go cb.runTranslate(record.ID, req.VideoFPath, req.StreamIndex, client)

	cb.log.Infoln("TranslateEmbeddedSub accepted", record.ID, record.VideoName, "stream", req.StreamIndex)

	c.JSON(http.StatusOK, backend2.ReplyTranslateEmbedded{
		RecordID: record.ID,
		Status:   models.TranslateStatusRunning,
	})
}

// runTranslate 在后台完成导出、翻译与落盘，请求断开不影响它继续跑
func (cb *ControllerBase) runTranslate(recordID uint, videoFPath string, streamIndex int,
	client *translate_eval.LLMClient) {

	db := dao.GetDb()

	updateRecord := func(values map[string]interface{}) {
		if err := db.Model(&models.TranslateRecord{}).Where("id = ?", recordID).Updates(values).Error; err != nil {
			cb.log.Errorln("runTranslate.UpdateRecord", recordID, err)
		}
	}

	fail := func(reason string) {
		cb.log.Errorln("runTranslate", recordID, reason)
		updateRecord(map[string]interface{}{
			"status":        models.TranslateStatusFailed,
			"error_message": reason,
		})
	}

	srtContent, err := ffmpeg_helper.ExportEmbeddedSubContent(videoFPath, streamIndex)
	if err != nil {
		fail(err.Error())
		return
	}

	sourceCues, err := translate_eval.ParseSrt(srtContent)
	if err != nil {
		fail(err.Error())
		return
	}

	updateRecord(map[string]interface{}{
		"stage":              models.TranslateStageTranslating,
		"total_cues":         len(sourceCues),
		"cue_count":          len(sourceCues),
		"source_sub_content": srtContent,
	})

	translated, usage, err := sub_translate.Translate(client, sourceCues, 0, func(doneCues int) {
		updateRecord(map[string]interface{}{"done_cues": doneCues})
	})
	if err != nil {
		updateRecord(map[string]interface{}{
			"status":            models.TranslateStatusFailed,
			"error_message":     err.Error(),
			"prompt_tokens":     usage.PromptTokens,
			"completion_tokens": usage.CompletionTokens,
		})
		cb.log.Errorln("runTranslate", recordID, err)
		return
	}

	updateRecord(map[string]interface{}{"stage": models.TranslateStageWriting})

	videoDir := filepath.Dir(videoFPath)
	videoName := strings.TrimSuffix(filepath.Base(videoFPath), filepath.Ext(videoFPath))
	subFPath := filepath.Join(videoDir, videoName+".zh.srt")

	if err = os.WriteFile(subFPath, []byte(translate_eval.ToSrt(translated)), 0644); err != nil {
		fail(err.Error())
		return
	}

	updateRecord(map[string]interface{}{
		"status":            models.TranslateStatusDone,
		"stage":             models.TranslateStageDone,
		"sub_f_path":        subFPath,
		"cue_count":         len(translated),
		"prompt_tokens":     usage.PromptTokens,
		"completion_tokens": usage.CompletionTokens,
		"error_message":     "",
	})

	cb.log.Infoln("runTranslate done", recordID, subFPath, len(translated), "cues",
		usage.PromptTokens, usage.CompletionTokens)

	cb.refreshEmbyAfterSubtitleChange(videoFPath)
}
