package backend

type ReplyMainList struct {
	MovieInfos  []MovieInfoV2  `json:"movie_infos_v2"`
	SeasonInfos []SeasonInfoV2 `json:"season_infos_v2"`
}
