package models

import "gorm.io/gorm"

// TranslateRecord 一次内置字幕 AI 翻译的记录，用于回看译文与源字幕的对照
type TranslateRecord struct {
	gorm.Model
	VideoFPath       string
	VideoName        string
	StreamIndex      int
	SourceLang       string
	TargetLang       string
	SubFPath         string
	ModelName        string
	CueCount         int
	PromptTokens     int
	CompletionTokens int
	// 异步翻译的进度状态
	Status       string // pending / running / done / failed
	Stage        string // exporting / translating / writing / done
	TotalCues    int
	DoneCues     int
	BatchSize    int
	ErrorMessage string
	// SourceSubContent 导出过的源字幕原文，中英对照直接读它，避免再扫一遍视频文件
	SourceSubContent string
}

const (
	TranslateStatusPending = "pending"
	TranslateStatusRunning = "running"
	TranslateStatusDone    = "done"
	TranslateStatusFailed  = "failed"
)

const (
	TranslateStageExporting   = "exporting"
	TranslateStageTranslating = "translating"
	TranslateStageWriting     = "writing"
	TranslateStageDone        = "done"
)
