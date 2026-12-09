package translate_eval

import (
	"encoding/json"
	"fmt"
	"strings"
)

const translateSystemPrompt = `你是专业的影视字幕译者，把整部影片的英文字幕翻译成简体中文。

规则：
1. 只输出 JSON 数组，不要任何解释或代码块标记。
2. 数组顺序与输入条目顺序一致，数量必须完全相同。
3. 每条只翻译该条自身的内容，不得把相邻条目的内容挪进当前条。
4. 片段含义不清时宁可保守直译，不要借用相邻内容补全。
5. 人名、地名在全片范围内使用同一个中文译名，优先采用通用译名，不要中英混排。
6. 斜体、系统提示、广播文字按对应语气处理，不要一律当对白。

字幕排版必须遵守中文字幕惯例：
7. 只去掉句末的句号和逗号；问号、感叹号、省略号必须保留，句中的逗号也必须保留。
8. 原文用换行或斜杠分隔的多个短句，译成中文后合并成一行，去掉分隔符。
9. 只有标点的行（如 ...）保持原样；方括号里的音效和场景描述要翻译成中文。
10. 保留 <i>、<b>、<u> 这类标准样式标签，去掉其他非标准标签。`

type translateItem struct {
	I  int    `json:"i"`
	En string `json:"en,omitempty"`
	Zh string `json:"zh,omitempty"`
}

// Translate 整片一次交给模型，返回与原文一一对应的译文与累计 token 消耗
func Translate(client *LLMClient, source []Cue) ([]Cue, Usage, error) {

	texts, usage, err := callTranslate(client, translateSystemPrompt, buildTranslateUser(source))
	if err != nil {
		return nil, usage, err
	}
	if len(texts) != len(source) {
		return nil, usage, fmt.Errorf("model returned %d translations for %d cues", len(texts), len(source))
	}

	out := make([]Cue, len(source))
	copy(out, source)
	for i, text := range texts {
		out[i].Text = text
	}

	return out, usage, nil
}

func callTranslate(client *LLMClient, system, user string) ([]string, Usage, error) {

	reply, usage, err := client.Chat(system, user)
	if err != nil {
		return nil, usage, err
	}

	texts, err := parseTranslateReply(reply)
	if err != nil {
		return nil, usage, err
	}

	return texts, usage, nil
}

func buildTranslateUser(source []Cue) string {

	builder := strings.Builder{}
	builder.WriteString("待翻译条目（逐条翻译，按顺序返回 JSON 数组，格式 [{\"i\":序号,\"zh\":\"译文\"}]）：\n")
	for i, cue := range source {
		builder.WriteString(fmt.Sprintf("- {\"i\":%d,\"en\":%s}\n", i, jsonString(cue.Text)))
	}

	return builder.String()
}

func parseTranslateReply(reply string) ([]string, error) {

	start := strings.Index(reply, "[")
	end := strings.LastIndex(reply, "]")
	if start == -1 || end == -1 || end < start {
		return nil, fmt.Errorf("reply has no json array: %s", truncateForError([]byte(reply)))
	}

	items := make([]translateItem, 0)
	if err := json.Unmarshal([]byte(reply[start:end+1]), &items); err != nil {
		return nil, fmt.Errorf("parse reply failed: %w", err)
	}

	texts := make([]string, len(items))
	for i, item := range items {
		texts[i] = item.Zh
	}

	return texts, nil
}

func jsonString(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "\"\""
	}
	return string(encoded)
}
