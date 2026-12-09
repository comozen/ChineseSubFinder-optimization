package backend

// EmbeddedSubInfo 视频内置的文本型字幕轨
type EmbeddedSubInfo struct {
	Index     int    `json:"index"`
	Codec     string `json:"codec"`
	Language  string `json:"language"`
	Title     string `json:"title"`
	IsDefault bool   `json:"is_default"`
	IsForced  bool   `json:"is_forced"`
}

type ReqEmbeddedSubContent struct {
	VideoFPath  string `json:"video_f_path"`
	StreamIndex int    `json:"stream_index"`
}

type ReplyEmbeddedSubContent struct {
	Content string `json:"content"`
}
