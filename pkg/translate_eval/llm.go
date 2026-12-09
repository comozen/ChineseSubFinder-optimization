package translate_eval

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
)

const (
	llmRequestTimeout = 300 * time.Second
	// 整片一次翻译时输出可能上万 token，Claude 必须显式给上限
	defaultClaudeMaxTokens = 32000
)

// Usage 单次调用的 token 消耗，用于对比不同流程的成本
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

func (u Usage) Add(other Usage) Usage {
	return Usage{
		PromptTokens:     u.PromptTokens + other.PromptTokens,
		CompletionTokens: u.CompletionTokens + other.CompletionTokens,
	}
}

// LLMClient 翻译与评测共用的对话客户端
type LLMClient struct {
	Provider    string
	BaseUrl     string
	APIKey      string
	Model       string
	ProxyUrl    string
	Temperature float64
	MaxTokens   int
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Chat 发送一轮对话，返回回复内容与 token 消耗
func (c *LLMClient) Chat(system, user string) (string, Usage, error) {

	if c.Provider == settings.AiProviderClaude {
		return c.chatClaude(system, user)
	}
	return c.chatOpenAICompatible(system, user)
}

func (c *LLMClient) chatOpenAICompatible(system, user string) (string, Usage, error) {

	payload := map[string]interface{}{
		"model":       c.Model,
		"temperature": c.Temperature,
		"messages": []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
	}
	if c.MaxTokens > 0 {
		payload["max_tokens"] = c.MaxTokens
	}

	body, err := c.post("/chat/completions", payload, nil)
	if err != nil {
		return "", Usage{}, err
	}

	var parsed struct {
		Choices []struct {
			Message chatMessage `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err = json.Unmarshal(body, &parsed); err != nil {
		return "", Usage{}, err
	}
	if len(parsed.Choices) == 0 {
		return "", Usage{}, fmt.Errorf("empty choices: %s", truncateForError(body))
	}

	return parsed.Choices[0].Message.Content, Usage{
		PromptTokens:     parsed.Usage.PromptTokens,
		CompletionTokens: parsed.Usage.CompletionTokens,
	}, nil
}

func (c *LLMClient) chatClaude(system, user string) (string, Usage, error) {

	maxTokens := c.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultClaudeMaxTokens
	}

	payload := map[string]interface{}{
		"model":       c.Model,
		"max_tokens":  maxTokens,
		"temperature": c.Temperature,
		"system":      system,
		"messages":    []chatMessage{{Role: "user", Content: user}},
	}

	headers := map[string]string{
		"x-api-key":         c.APIKey,
		"anthropic-version": "2023-06-01",
	}

	body, err := c.post("/messages", payload, headers)
	if err != nil {
		return "", Usage{}, err
	}

	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err = json.Unmarshal(body, &parsed); err != nil {
		return "", Usage{}, err
	}

	text := strings.Builder{}
	for _, block := range parsed.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	if text.Len() == 0 {
		return "", Usage{}, fmt.Errorf("empty content: %s", truncateForError(body))
	}

	return text.String(), Usage{
		PromptTokens:     parsed.Usage.InputTokens,
		CompletionTokens: parsed.Usage.OutputTokens,
	}, nil
}

func (c *LLMClient) post(path string, payload interface{}, extraHeaders map[string]string) ([]byte, error) {

	endpoint := strings.TrimSuffix(strings.TrimSpace(c.BaseUrl), "/") + path
	requestBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(requestBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	for key, value := range extraHeaders {
		req.Header.Set(key, value)
	}

	client := &http.Client{Timeout: llmRequestTimeout}
	if c.ProxyUrl != "" {
		proxy, perr := url.Parse(c.ProxyUrl)
		if perr != nil {
			return nil, perr
		}
		client.Transport = &http.Transport{Proxy: http.ProxyURL(proxy)}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d %s", resp.StatusCode, truncateForError(body))
	}

	return body, nil
}

func truncateForError(body []byte) string {
	const maxLen = 512
	if len(body) <= maxLen {
		return strings.TrimSpace(string(body))
	}
	return strings.TrimSpace(string(body[:maxLen]))
}
