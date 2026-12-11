package backend

type ReqCheckMediaServer struct {
	Kind       string `json:"kind"`
	AddressUrl string `json:"address_url" binding:"required"`
	APIKey     string `json:"api_key" binding:"required"`
}
