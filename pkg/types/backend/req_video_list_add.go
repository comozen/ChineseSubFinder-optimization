package backend

type ReqVideoSkipInfos struct {
	VideoSkipInfos []VideoSkipInfo `json:"video_skip_infos"` // 视频跳过信息
}

type ReplyVideoSkipInfo struct {
	IsSkips []bool `json:"is_skips"` // 是否跳过
}

type VideoSkipInfo struct {
	VideoType                 int    `json:"video_type"`                    // 0 是 movie or 1 是 series
	PhysicalVideoFileFullPath string `json:"physical_video_file_full_path"` // 视频的物理路径
	IsBluray                  bool   `json:"is_bluray"`                     // 是否是蓝光，目前只支持电影的蓝光，连续剧没有调试过
	IsSkip                    bool   `json:"is_skip"`                       // 是否跳过
}
