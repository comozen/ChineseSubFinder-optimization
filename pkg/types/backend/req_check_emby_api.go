package backend

type ReqCheckEmbyAPI struct {
	AddressUrl string `json:"address_url" binding:"required"`
	APIKey     string `json:"api_key" binding:"required"`
}