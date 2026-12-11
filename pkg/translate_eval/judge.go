package translate_eval

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

const judgeSegmentSize = 10

// rubric 冻结的评分标准，judge 模型和这段文本都不能随版本改动，否则前后两次分数不可比
const judgeSystemPrompt = `你是字幕翻译质量评审。给定英文原文和中文译文，按下列维度打分，每项 1-5 分，5 分最好。

- accuracy：译文是否准确传达原意，有无误译、漏译
- fluency：中文是否自然流畅，是否像影视字幕而非机翻
- terminology：人名、地名、术语的译名是否稳定一致，是否中英混排
- style：语气、标点、排版是否符合字幕规范
- overreach：是否越界改写，即把相邻条目的内容挪进当前条，或擅自添加原文没有的信息。1 分表示完全没有越界，5 分表示严重越界

只输出 JSON 对象，不要任何解释：
{"accuracy":4,"fluency":3,"terminology":5,"style":4,"overreach":1,"issues":["具体问题"]}

issues 只记录确实存在的问题，没有就留空数组。`

// JudgeScores 五个维度的平均分
type JudgeScores struct {
	Accuracy    float64 `json:"accuracy"`
	Fluency     float64 `json:"fluency"`
	Terminology float64 `json:"terminology"`
	Style       float64 `json:"style"`
	Overreach   float64 `json:"overreach"`
}

// JudgeResult L2 语义门的汇总结果
type JudgeResult struct {
	Scores   JudgeScores `json:"scores"`
	Segments int         `json:"segments"`
	Usage    Usage       `json:"usage"`
	Issues   []string    `json:"issues,omitempty"`
}

type judgeReply struct {
	Accuracy    float64  `json:"accuracy"`
	Fluency     float64  `json:"fluency"`
	Terminology float64  `json:"terminology"`
	Style       float64  `json:"style"`
	Overreach   float64  `json:"overreach"`
	Issues      []string `json:"issues"`
}

// Judge 逐段送评后取各维度平均分，避免长文本一次性打分带来的漂移
func Judge(ctx context.Context, client *LLMClient, source, translated []Cue) (JudgeResult, error) {

	result := JudgeResult{}
	if len(source) != len(translated) {
		return result, fmt.Errorf("judge needs aligned cues: source %d, translated %d", len(source), len(translated))
	}

	sums := judgeReply{}
	segmentCount := 0

	for start := 0; start < len(source); start += judgeSegmentSize {
		end := start + judgeSegmentSize
		if end > len(source) {
			end = len(source)
		}

		reply, usage, err := client.Chat(ctx, judgeSystemPrompt, buildJudgeUser(source[start:end], translated[start:end]))
		result.Usage = result.Usage.Add(usage)
		if err != nil {
			return result, err
		}

		parsed, err := parseJudgeReply(reply)
		if err != nil {
			return result, fmt.Errorf("segment %d-%d: %w", start, end, err)
		}

		sums.Accuracy += parsed.Accuracy
		sums.Fluency += parsed.Fluency
		sums.Terminology += parsed.Terminology
		sums.Style += parsed.Style
		sums.Overreach += parsed.Overreach
		result.Issues = append(result.Issues, parsed.Issues...)
		segmentCount++
	}

	if segmentCount == 0 {
		return result, nil
	}

	result.Segments = segmentCount
	result.Scores = JudgeScores{
		Accuracy:    round4(sums.Accuracy / float64(segmentCount)),
		Fluency:     round4(sums.Fluency / float64(segmentCount)),
		Terminology: round4(sums.Terminology / float64(segmentCount)),
		Style:       round4(sums.Style / float64(segmentCount)),
		Overreach:   round4(sums.Overreach / float64(segmentCount)),
	}

	return result, nil
}

func buildJudgeUser(source, translated []Cue) string {

	builder := strings.Builder{}
	builder.WriteString("原文与译文：\n")
	for i := range source {
		builder.WriteString(fmt.Sprintf("%d.\nEN: %s\nZH: %s\n", i+1, source[i].Text, translated[i].Text))
	}

	return builder.String()
}

func parseJudgeReply(reply string) (judgeReply, error) {

	start := strings.Index(reply, "{")
	end := strings.LastIndex(reply, "}")
	if start == -1 || end == -1 || end < start {
		return judgeReply{}, fmt.Errorf("reply has no json object: %s", truncateForError([]byte(reply)))
	}

	parsed := judgeReply{}
	if err := json.Unmarshal([]byte(reply[start:end+1]), &parsed); err != nil {
		return judgeReply{}, fmt.Errorf("parse reply failed: %w", err)
	}

	return parsed, nil
}
