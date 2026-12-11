package translate_eval

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	llmRequestTimeout = 300 * time.Second
	// 整片一次翻译时输出可能上万 token，Claude 必须显式给上限
	defaultClaudeMaxTokens = 32000
	llmMaxRetries          = 3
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
func (c *LLMClient) Chat(ctx context.Context, system, user string) (string, Usage, error) {

	spec := specFor(c.Provider)
	if spec.SystemInTopLevel {
		return c.chatMessages(ctx, system, user, spec)
	}

	return c.chatCompletions(ctx, system, user, spec)
}

func (c *LLMClient) chatCompletions(ctx context.Context, system, user string, spec providerSpec) (string, Usage, error) {

	payload := map[string]interface{}{
		"model": c.Model,
		"messages": []chatMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
	}
	if spec.SupportsTemperature {
		payload["temperature"] = c.Temperature
	}
	if c.MaxTokens > 0 {
		payload[spec.MaxTokensField] = c.MaxTokens
	}

	body, err := c.post(ctx, spec.Path, payload, spec.AuthHeaders(c.APIKey))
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

func (c *LLMClient) chatMessages(ctx context.Context, system, user string, spec providerSpec) (string, Usage, error) {

	maxTokens := c.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultClaudeMaxTokens
	}

	payload := map[string]interface{}{
		"model":             c.Model,
		spec.MaxTokensField: maxTokens,
		"system":            system,
		"messages":          []chatMessage{{Role: "user", Content: user}},
	}
	if spec.SupportsTemperature {
		payload["temperature"] = c.Temperature
	}

	body, err := c.post(ctx, spec.Path, payload, spec.AuthHeaders(c.APIKey))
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

func (c *LLMClient) post(ctx context.Context, path string, payload interface{}, extraHeaders map[string]string) ([]byte, error) {

	endpoint := strings.TrimSuffix(strings.TrimSpace(c.BaseUrl), "/") + path
	requestBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt <= llmMaxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if attempt > 0 {
			time.Sleep(llmRetryDelay(attempt))
		}

		body, retryable, err := c.doPost(ctx, endpoint, requestBytes, extraHeaders)
		if err == nil {
			return body, nil
		}
		if !retryable {
			return nil, err
		}
		lastErr = err
	}

	return nil, fmt.Errorf("request failed after %d retries: %w", llmMaxRetries, lastErr)
}

func llmRetryDelay(attempt int) time.Duration {
	base := time.Second << (attempt - 1)
	return base + time.Duration(rand.Float64()*0.8+0.1)*time.Second
}

func (c *LLMClient) doPost(ctx context.Context, endpoint string, requestBytes []byte, extraHeaders map[string]string) ([]byte, bool, error) {

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(requestBytes))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	for key, value := range extraHeaders {
		req.Header.Set(key, value)
	}

	client := &http.Client{Timeout: llmRequestTimeout}
	if c.ProxyUrl != "" {
		proxy, perr := url.Parse(c.ProxyUrl)
		if perr != nil {
			return nil, false, perr
		}
		client.Transport = &http.Transport{Proxy: http.ProxyURL(proxy)}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	if resp.StatusCode != http.StatusOK {
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError
		return nil, retryable, fmt.Errorf("HTTP %d %s", resp.StatusCode, truncateForError(body))
	}

	return body, false, nil
}

func truncateForError(body []byte) string {
	const maxLen = 512
	if len(body) <= maxLen {
		return strings.TrimSpace(string(body))
	}
	return strings.TrimSpace(string(body[:maxLen]))
}
