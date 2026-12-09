package translate_eval

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// LoadReport 读取一份 JSON 报告
func LoadReport(path string) (*Report, error) {

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	report := &Report{}
	if err = json.Unmarshal(content, report); err != nil {
		return nil, err
	}

	return report, nil
}

// Compare 并排对比两份报告，用于判断新流程相对基线是否值得
func Compare(base, candidate *Report) string {

	builder := strings.Builder{}
	builder.WriteString(fmt.Sprintf("base:      model=%s\n", base.Model))
	builder.WriteString(fmt.Sprintf("candidate: model=%s\n\n", candidate.Model))

	builder.WriteString(fmt.Sprintf("%-28s %12s %12s %12s\n", "指标", "base", "candidate", "变化"))
	builder.WriteString(strings.Repeat("-", 68) + "\n")

	writeRatioRow(&builder, "structural_pass_rate", base.Summary.StructuralPassRate, candidate.Summary.StructuralPassRate)
	writeRatioRow(&builder, "english_only_line_ratio", base.Summary.EnglishOnlyRatio, candidate.Summary.EnglishOnlyRatio)
	writeRatioRow(&builder, "mixed_line_ratio", base.Summary.MixedRatio, candidate.Summary.MixedRatio)
	writeCountRow(&builder, "punctuation_artifacts", base.Summary.PunctuationArtifacts, candidate.Summary.PunctuationArtifacts)

	if base.Summary.JudgeScores != nil && candidate.Summary.JudgeScores != nil {
		writeRatioRow(&builder, "judge.accuracy", base.Summary.JudgeScores.Accuracy, candidate.Summary.JudgeScores.Accuracy)
		writeRatioRow(&builder, "judge.fluency", base.Summary.JudgeScores.Fluency, candidate.Summary.JudgeScores.Fluency)
		writeRatioRow(&builder, "judge.terminology", base.Summary.JudgeScores.Terminology, candidate.Summary.JudgeScores.Terminology)
		writeRatioRow(&builder, "judge.style", base.Summary.JudgeScores.Style, candidate.Summary.JudgeScores.Style)
		writeRatioRow(&builder, "judge.overreach", base.Summary.JudgeScores.Overreach, candidate.Summary.JudgeScores.Overreach)
	} else {
		builder.WriteString("judge.*                      缺少评审数据，两份报告至少一份未跑 L2\n")
	}

	writeMultipleRow(&builder, "tokens.prompt", base.Summary.Usage.PromptTokens, candidate.Summary.Usage.PromptTokens)
	writeMultipleRow(&builder, "tokens.completion", base.Summary.Usage.CompletionTokens, candidate.Summary.Usage.CompletionTokens)

	if len(base.Summary.ByDifficulty) > 0 || len(candidate.Summary.ByDifficulty) > 0 {
		builder.WriteString("\n按难度（判断基础档在该难度上是否够用）：\n")
		for _, difficulty := range []string{DifficultyEasy, DifficultyHard} {
			baseSub, baseOk := base.Summary.ByDifficulty[difficulty]
			candidateSub, candidateOk := candidate.Summary.ByDifficulty[difficulty]
			if baseOk == false && candidateOk == false {
				continue
			}
			writeDifficultyCompare(&builder, difficulty, baseSub, baseOk, candidateSub, candidateOk)
		}
	}

	builder.WriteString("\n逐样本：\n")
	for _, id := range unionCaseIDs(base, candidate) {
		builder.WriteString(fmt.Sprintf("  %-28s %-22s %-22s\n", id, describeCase(base, id), describeCase(candidate, id)))
	}

	return builder.String()
}

func writeDifficultyCompare(builder *strings.Builder, difficulty string,
	base DifficultySummary, baseOk bool, candidate DifficultySummary, candidateOk bool) {

	builder.WriteString(fmt.Sprintf("\n  [%s]\n", difficulty))

	if baseOk == false || candidateOk == false {
		builder.WriteString("    其中一份报告缺少该难度的样本\n")
		return
	}

	writeRatioRow(builder, "  structural_pass_rate", base.StructuralPassRate, candidate.StructuralPassRate)
	writeRatioRow(builder, "  english_only_line_ratio", base.EnglishOnlyRatio, candidate.EnglishOnlyRatio)

	if base.JudgeScores != nil && candidate.JudgeScores != nil {
		writeRatioRow(builder, "  judge.accuracy", base.JudgeScores.Accuracy, candidate.JudgeScores.Accuracy)
		writeRatioRow(builder, "  judge.fluency", base.JudgeScores.Fluency, candidate.JudgeScores.Fluency)
		writeRatioRow(builder, "  judge.terminology", base.JudgeScores.Terminology, candidate.JudgeScores.Terminology)
		writeRatioRow(builder, "  judge.overreach", base.JudgeScores.Overreach, candidate.JudgeScores.Overreach)
	} else {
		builder.WriteString("  judge.*                      缺少评审数据\n")
	}

	writeMultipleRow(builder, "  tokens.prompt", base.Usage.PromptTokens, candidate.Usage.PromptTokens)
	writeMultipleRow(builder, "  tokens.completion", base.Usage.CompletionTokens, candidate.Usage.CompletionTokens)
}

func unionCaseIDs(base, candidate *Report) []string {
	seen := make(map[string]bool)
	ids := make([]string, 0)

	for _, oneCase := range base.Cases {
		if seen[oneCase.ID] == false {
			seen[oneCase.ID] = true
			ids = append(ids, oneCase.ID)
		}
	}
	for _, oneCase := range candidate.Cases {
		if seen[oneCase.ID] == false {
			seen[oneCase.ID] = true
			ids = append(ids, oneCase.ID)
		}
	}

	return ids
}

func describeCase(report *Report, id string) string {

	for _, oneCase := range report.Cases {
		if oneCase.ID != id {
			continue
		}
		if oneCase.Error != "" {
			return "ERROR"
		}
		judge := "-"
		if oneCase.Judge != nil {
			judge = fmt.Sprintf("%.2f", oneCase.Judge.Scores.Accuracy)
		}
		return fmt.Sprintf("L0=%t en=%.4f acc=%s", oneCase.Structural.Pass, oneCase.Heuristic.EnglishOnlyRatio, judge)
	}

	return "缺失"
}

func writeRatioRow(builder *strings.Builder, name string, base, candidate float64) {

	delta := candidate - base
	builder.WriteString(fmt.Sprintf("%-28s %12.4f %12.4f %+12.4f\n", name, base, candidate, delta))
}

func writeCountRow(builder *strings.Builder, name string, base, candidate int) {

	builder.WriteString(fmt.Sprintf("%-28s %12d %12d %+12d\n", name, base, candidate, candidate-base))
}

func writeMultipleRow(builder *strings.Builder, name string, base, candidate int) {

	change := "-"
	if base > 0 {
		change = fmt.Sprintf("%.2fx", float64(candidate)/float64(base))
	}
	builder.WriteString(fmt.Sprintf("%-28s %12d %12d %12s\n", name, base, candidate, change))
}
