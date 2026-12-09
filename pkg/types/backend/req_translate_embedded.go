package backend

import "time"

type ReqTranslateEmbedded struct {
	VideoFPath  string `json:"video_f_path"`
	StreamIndex int    `json:"stream_index"`
}

type ReplyTranslateEmbedded struct {
	RecordID  uint   `json:"record_id"`
	TotalCues int    `json:"total_cues"`
	Status    string `json:"status"`
}

type ReplyTranslateRecord struct {
	ID               uint      `json:"id"`
	VideoName        string    `json:"video_name"`
	PosterUrl        string    `json:"poster_url,omitempty"`
	SourceLang       string    `json:"source_lang"`
	TargetLang       string    `json:"target_lang"`
	Model            string    `json:"model"`
	CueCount         int       `json:"cue_count"`
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTokens int       `json:"completion_tokens"`
	Status           string    `json:"status"`
	Stage            string    `json:"stage"`
	TotalCues        int       `json:"total_cues"`
	DoneCues         int       `json:"done_cues"`
	BatchSize        int       `json:"batch_size"`
	ErrorMessage     string    `json:"error_message,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type ReqTranslateRecordCompare struct {
	ID uint `json:"id"`
}

const (
	CompareStatusPreparing = "preparing"
	CompareStatusReady     = "ready"
)

type TranslateCompareCue struct {
	Start  string `json:"start"`
	End    string `json:"end"`
	Source string `json:"source"`
	Target string `json:"target"`
}

type ReplyTranslateRecordCompare struct {
	VideoName  string                `json:"video_name"`
	SourceLang string                `json:"source_lang"`
	TargetLang string                `json:"target_lang"`
	Status     string                `json:"status"`
	Cues       []TranslateCompareCue `json:"cues"`
}
