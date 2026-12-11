package translate_eval

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// missingRetryTimes 模型偶尔会漏掉个别条目，只重翻缺失的部分，避免整批白跑
const missingRetryTimes = 2

type translateItem struct {
	I  int    `json:"i"`
	En string `json:"en,omitempty"`
	Zh string `json:"zh,omitempty"`
}

// Translate 整片一次交给模型，返回与原文一一对应的译文与累计 token 消耗。
// systemPrompt 由调用方从配置传入，这里不持有任何提示词文本。
func Translate(ctx context.Context, client *LLMClient, source []Cue, systemPrompt string) ([]Cue, Usage, error) {

	out := make([]Cue, len(source))
	copy(out, source)

	texts, missing, usage, err := callTranslate(ctx, client, systemPrompt, buildTranslateUser(source), len(source))
	if err != nil {
		return nil, usage, err
	}
	for i, text := range texts {
		if text != "" {
			out[i].Text = text
		}
	}

	for attempt := 0; attempt < missingRetryTimes && len(missing) > 0; attempt++ {
		retryTexts, stillMissing, retryUsage, err := retryMissing(ctx, client, systemPrompt, source, missing)
		usage = usage.Add(retryUsage)
		if err != nil {
			break
		}

		for i, idx := range missing {
			if retryTexts[i] != "" {
				out[idx].Text = retryTexts[i]
			}
		}

		nextMissing := make([]int, 0, len(stillMissing))
		for _, subIndex := range stillMissing {
			nextMissing = append(nextMissing, missing[subIndex])
		}
		missing = nextMissing
	}

	// 重试后仍缺失的条目保留原文，不让个别条目拖垮整批翻译
	return out, usage, nil
}

func retryMissing(ctx context.Context, client *LLMClient, systemPrompt string, source []Cue, missing []int) ([]string, []int, Usage, error) {

	subset := make([]Cue, len(missing))
	for i, idx := range missing {
		subset[i] = source[idx]
	}

	return callTranslate(ctx, client, systemPrompt, buildTranslateUser(subset), len(subset))
}

func callTranslate(ctx context.Context, client *LLMClient, system, user string, expected int) ([]string, []int, Usage, error) {

	reply, usage, err := client.Chat(ctx, system, user)
	if err != nil {
		return nil, nil, usage, err
	}

	texts, missing, err := parseTranslateReply(reply, expected)
	if err != nil {
		return nil, nil, usage, err
	}

	return texts, missing, usage, nil
}

func buildTranslateUser(source []Cue) string {

	builder := strings.Builder{}
	builder.WriteString("待翻译条目（逐条翻译，按顺序返回 JSON 数组，格式 [{\"i\":序号,\"zh\":\"译文\"}]）：\n")
	for i, cue := range source {
		builder.WriteString(fmt.Sprintf("- {\"i\":%d,\"en\":%s}\n", i, jsonString(cue.Text)))
	}

	return builder.String()
}

// parseTranslateReply 解析译文数组，条数不足时不报错，返回缺失的下标由调用方重试。
// 输出被 max_tokens 截断时，尽可能恢复到最后一个完整条目。
func parseTranslateReply(reply string, expected int) ([]string, []int, error) {

	start := strings.Index(reply, "[")
	if start == -1 {
		return nil, nil, fmt.Errorf("reply has no json array: %s", truncateForError([]byte(reply)))
	}

	items, bok := decodeTranslateItems(reply[start:])
	if bok == false {
		items, bok = recoverTruncatedItems(reply[start:])
	}
	if bok == false {
		return nil, nil, fmt.Errorf("parse reply failed, no complete item: %s", truncateForError([]byte(reply)))
	}

	texts := make([]string, expected)
	seen := make([]bool, expected)
	for _, item := range items {
		if item.I < 0 || item.I >= expected {
			return nil, nil, fmt.Errorf("reply index %d out of range, expected %d items", item.I, expected)
		}
		if seen[item.I] {
			return nil, nil, fmt.Errorf("reply index %d duplicated", item.I)
		}
		texts[item.I] = item.Zh
		if strings.TrimSpace(item.Zh) != "" {
			seen[item.I] = true
		}
	}

	missing := make([]int, 0)
	for i, ok := range seen {
		if !ok {
			missing = append(missing, i)
		}
	}

	return texts, missing, nil
}

func decodeTranslateItems(body string) ([]translateItem, bool) {

	end := strings.LastIndex(body, "]")
	if end == -1 {
		return nil, false
	}

	items := make([]translateItem, 0)
	if err := json.Unmarshal([]byte(body[:end+1]), &items); err != nil {
		return nil, false
	}

	return items, true
}

// recoverTruncatedItems 从被截断的输出里最后一个完整对象处补齐 "]"，尽量救回已生成的条目
func recoverTruncatedItems(body string) ([]translateItem, bool) {

	searchEnd := len(body)
	for attempt := 0; attempt < 5; attempt++ {
		idx := strings.LastIndex(body[:searchEnd], "}")
		if idx < 0 {
			return nil, false
		}

		items := make([]translateItem, 0)
		if err := json.Unmarshal([]byte(body[:idx+1]+"]"), &items); err == nil {
			return items, true
		}

		searchEnd = idx
	}

	return nil, false
}

func jsonString(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "\"\""
	}
	return string(encoded)
}
