package settings

// AiSettings AI 接入配置，当前只维护一个默认服务商
type AiSettings struct {
	Enable   bool   `json:"enable"`
	Provider string `json:"provider"`
	BaseUrl  string `json:"base_url"`
	APIKey   string `json:"api_key"`
	Model    string `json:"model"`
}

func NewAiSettings() *AiSettings {
	return &AiSettings{Provider: AiProviderOpenAI}
}

const (
	AiProviderOpenAI   = "openai"
	AiProviderDeepSeek = "deepseek"
	AiProviderClaude   = "claude"
	AiProviderQwen     = "qwen"
	AiProviderOllama   = "ollama"
	AiProviderCustom   = "custom"
)
