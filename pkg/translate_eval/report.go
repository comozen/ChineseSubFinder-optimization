package translate_eval

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

// CaseReport 单个样本的评测结果
type CaseReport struct {
	ID         string           `json:"id"`
	Tags       []string         `json:"tags,omitempty"`
	Difficulty string           `json:"difficulty,omitempty"`
	Structural StructuralResult `json:"structural"`
	Heuristic  HeuristicResult  `json:"heuristic"`
	Judge      *JudgeResult     `json:"judge,omitempty"`
	Usage      Usage            `json:"usage"`
	Error      string           `json:"error,omitempty"`
}

// DifficultySummary 某一难度下的汇总，用来判断基础档在该难度上是否够用
type DifficultySummary struct {
	CaseCount            int          `json:"case_count"`
	StructuralPassRate   float64      `json:"structural_pass_rate"`
	EnglishOnlyRatio     float64      `json:"english_only_line_ratio"`
	MixedRatio           float64      `json:"mixed_line_ratio"`
	PunctuationArtifacts int          `json:"punctuation_artifacts"`
	JudgeScores          *JudgeScores `json:"judge_scores,omitempty"`
	Usage                Usage        `json:"usage"`
}

// Summary 全部样本的汇总
type Summary struct {
	CaseCount            int                          `json:"case_count"`
	StructuralPassRate   float64                      `json:"structural_pass_rate"`
	EnglishOnlyRatio     float64                      `json:"english_only_line_ratio"`
	MixedRatio           float64                      `json:"mixed_line_ratio"`
	PunctuationArtifacts int                          `json:"punctuation_artifacts"`
	JudgeScores          *JudgeScores                 `json:"judge_scores,omitempty"`
	Usage                Usage                        `json:"usage"`
	ByDifficulty         map[string]DifficultySummary `json:"by_difficulty,omitempty"`
}

// Report 一次评测的完整结果
type Report struct {
	Model       string       `json:"model"`
	JudgeModel  string       `json:"judge_model,omitempty"`
	GeneratedAt time.Time    `json:"generated_at"`
	Cases       []CaseReport `json:"cases"`
	Summary     Summary      `json:"summary"`
}

// Summarize 汇总所有样本，并按难度分组，失败样本不参与启发式与评分统计
func Summarize(cases []CaseReport) Summary {

	summary := aggregate(cases)
	summary.ByDifficulty = make(map[string]DifficultySummary)

	for _, difficulty := range []string{DifficultyEasy, DifficultyHard} {
		subset := make([]CaseReport, 0, len(cases))
		for _, oneCase := range cases {
			if oneCase.Difficulty == difficulty {
				subset = append(subset, oneCase)
			}
		}
		if len(subset) == 0 {
			continue
		}

		aggregated := aggregate(subset)
		summary.ByDifficulty[difficulty] = DifficultySummary{
			CaseCount:            aggregated.CaseCount,
			StructuralPassRate:   aggregated.StructuralPassRate,
			EnglishOnlyRatio:     aggregated.EnglishOnlyRatio,
			MixedRatio:           aggregated.MixedRatio,
			PunctuationArtifacts: aggregated.PunctuationArtifacts,
			JudgeScores:          aggregated.JudgeScores,
			Usage:                aggregated.Usage,
		}
	}

	return summary
}

func aggregate(cases []CaseReport) Summary {

	summary := Summary{CaseCount: len(cases)}

	structuralPass := 0
	dialogueLines := 0
	englishOnly := 0
	mixed := 0
	judgeSegments := 0
	judgeSums := JudgeScores{}

	for _, oneCase := range cases {
		if oneCase.Error != "" {
			continue
		}

		if oneCase.Structural.Pass {
			structuralPass++
		}
		dialogueLines += oneCase.Heuristic.DialogueLines
		englishOnly += oneCase.Heuristic.EnglishOnlyLines
		mixed += oneCase.Heuristic.MixedLines
		summary.PunctuationArtifacts += oneCase.Heuristic.PunctuationArtifacts
		summary.Usage = summary.Usage.Add(oneCase.Usage)

		if oneCase.Judge != nil {
			judgeSegments += oneCase.Judge.Segments
			judgeSums.Accuracy += oneCase.Judge.Scores.Accuracy * float64(oneCase.Judge.Segments)
			judgeSums.Fluency += oneCase.Judge.Scores.Fluency * float64(oneCase.Judge.Segments)
			judgeSums.Terminology += oneCase.Judge.Scores.Terminology * float64(oneCase.Judge.Segments)
			judgeSums.Style += oneCase.Judge.Scores.Style * float64(oneCase.Judge.Segments)
			judgeSums.Overreach += oneCase.Judge.Scores.Overreach * float64(oneCase.Judge.Segments)
			summary.Usage = summary.Usage.Add(oneCase.Judge.Usage)
		}
	}

	if len(cases) > 0 {
		summary.StructuralPassRate = round4(float64(structuralPass) / float64(len(cases)))
	}
	if dialogueLines > 0 {
		summary.EnglishOnlyRatio = round4(float64(englishOnly) / float64(dialogueLines))
		summary.MixedRatio = round4(float64(mixed) / float64(dialogueLines))
	}
	if judgeSegments > 0 {
		summary.JudgeScores = &JudgeScores{
			Accuracy:    round4(judgeSums.Accuracy / float64(judgeSegments)),
			Fluency:     round4(judgeSums.Fluency / float64(judgeSegments)),
			Terminology: round4(judgeSums.Terminology / float64(judgeSegments)),
			Style:       round4(judgeSums.Style / float64(judgeSegments)),
			Overreach:   round4(judgeSums.Overreach / float64(judgeSegments)),
		}
	}

	return summary
}

// Save 写出 JSON 报告
func (r *Report) Save(path string) error {

	encoded, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, encoded, 0644)
}

// Text 输出终端摘要
func (r *Report) Text() string {

	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("model=%s judge=%s\n", r.Model, r.JudgeModel))
	builder.WriteString(fmt.Sprintf("samples=%d structural_pass=%.2f\n", r.Summary.CaseCount, r.Summary.StructuralPassRate))
	builder.WriteString(fmt.Sprintf("english_only=%.4f mixed=%.4f punctuation_artifacts=%d\n",
		r.Summary.EnglishOnlyRatio, r.Summary.MixedRatio, r.Summary.PunctuationArtifacts))
	if r.Summary.JudgeScores != nil {
		builder.WriteString(fmt.Sprintf("judge accuracy=%.2f fluency=%.2f terminology=%.2f style=%.2f overreach=%.2f\n",
			r.Summary.JudgeScores.Accuracy, r.Summary.JudgeScores.Fluency, r.Summary.JudgeScores.Terminology,
			r.Summary.JudgeScores.Style, r.Summary.JudgeScores.Overreach))
	}
	builder.WriteString(fmt.Sprintf("tokens prompt=%d completion=%d\n",
		r.Summary.Usage.PromptTokens, r.Summary.Usage.CompletionTokens))

	if len(r.Summary.ByDifficulty) > 0 {
		builder.WriteString("\n按难度：\n")
		for _, difficulty := range []string{DifficultyEasy, DifficultyHard} {
			sub, bok := r.Summary.ByDifficulty[difficulty]
			if bok == false {
				continue
			}
			builder.WriteString(fmt.Sprintf("  %-5s samples=%d L0=%.2f en_only=%.4f",
				difficulty, sub.CaseCount, sub.StructuralPassRate, sub.EnglishOnlyRatio))
			if sub.JudgeScores != nil {
				builder.WriteString(fmt.Sprintf(" judge_acc=%.2f judge_overreach=%.2f",
					sub.JudgeScores.Accuracy, sub.JudgeScores.Overreach))
			}
			builder.WriteString(fmt.Sprintf(" tokens=%d/%d\n", sub.Usage.PromptTokens, sub.Usage.CompletionTokens))
		}
	}

	for _, oneCase := range r.Cases {
		if oneCase.Error != "" {
			builder.WriteString(fmt.Sprintf("  %-28s ERROR %s\n", oneCase.ID, oneCase.Error))
			continue
		}
		builder.WriteString(fmt.Sprintf("  %-28s L0=%t en_only=%.4f\n",
			oneCase.ID, oneCase.Structural.Pass, oneCase.Heuristic.EnglishOnlyRatio))
	}

	return builder.String()
}
