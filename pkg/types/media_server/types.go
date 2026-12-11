package media_server

// RecentlyItems Emby 与 Jellyfin 的条目查询响应结构一致
type RecentlyItems struct {
	Items            []RecentlyItem `json:"Items,omitempty"`
	TotalRecordCount int            `json:"TotalRecordCount,omitempty"`
}

type RecentlyItem struct {
	Name              string `json:"Name,omitempty"`
	Id                string `json:"Id,omitempty"`
	Path              string `json:"Path,omitempty"`
	IndexNumber       int    `json:"IndexNumber,omitempty"`
	ParentIndexNumber int    `json:"ParentIndexNumber,omitempty"`
	Type              string `json:"Type,omitempty"`
	UserData          struct {
		PlaybackPositionTicks int  `json:"PlaybackPositionTicks"`
		PlayCount             int  `json:"PlayCount"`
		IsFavorite            bool `json:"IsFavorite"`
		Played                bool `json:"Played"`
	} `json:"UserData"`
	SeriesName string `json:"SeriesName,omitempty"`
}

type Users struct {
	Items            []User `json:"Items"`
	TotalRecordCount int    `json:"TotalRecordCount"`
}

type User struct {
	Name string `json:"Name"`
	Id   string `json:"Id"`
}
