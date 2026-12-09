package translate_eval

import (
	"strings"
	"testing"
)

func TestCompareShowsDeltas(t *testing.T) {

	base := &Report{
		Model: "deepseek-chat",
		Summary: Summary{
			CaseCount:            2,
			StructuralPassRate:   1,
			EnglishOnlyRatio:     0.02,
			PunctuationArtifacts: 3,
			JudgeScores:          &JudgeScores{Accuracy: 3.5, Overreach: 1},
			Usage:                Usage{PromptTokens: 1000, CompletionTokens: 200},
		},
		Cases: []CaseReport{
			{ID: "a", Structural: StructuralResult{Pass: true}, Heuristic: HeuristicResult{EnglishOnlyRatio: 0.02},
				Judge: &JudgeResult{Scores: JudgeScores{Accuracy: 3.5}}},
		},
	}

	candidate := &Report{
		Model: "claude-sonnet-4",
		Summary: Summary{
			CaseCount:            2,
			StructuralPassRate:   1,
			EnglishOnlyRatio:     0.01,
			PunctuationArtifacts: 1,
			JudgeScores:          &JudgeScores{Accuracy: 4.2, Overreach: 1.5},
			Usage:                Usage{PromptTokens: 3000, CompletionTokens: 600},
		},
		Cases: []CaseReport{
			{ID: "a", Structural: StructuralResult{Pass: true}, Heuristic: HeuristicResult{EnglishOnlyRatio: 0.01},
				Judge: &JudgeResult{Scores: JudgeScores{Accuracy: 4.2}}},
		},
	}

	output := Compare(base, candidate)

	for _, want := range []string{
		"model=deepseek-chat",
		"model=claude-sonnet-4",
		"english_only_line_ratio",
		"+0.5000", // judge.overreach 1 -> 1.5
		"3.00x",   // prompt tokens 1000 -> 3000
		"L0=true",
	} {
		if strings.Contains(output, want) == false {
			t.Errorf("missing %q in compare output:\n%s", want, output)
		}
	}
}

func TestCompareMarksMissingJudge(t *testing.T) {

	base := &Report{Model: "a", Summary: Summary{CaseCount: 1}}
	candidate := &Report{Model: "b", Summary: Summary{CaseCount: 1}}

	output := Compare(base, candidate)

	if strings.Contains(output, "缺少评审数据") == false {
		t.Errorf("want judge-missing notice, got:\n%s", output)
	}
}

func TestCompareHandlesCaseOnlyInOneReport(t *testing.T) {

	base := &Report{
		Model: "a",
		Cases: []CaseReport{{ID: "only-in-base", Structural: StructuralResult{Pass: true}}},
	}
	candidate := &Report{
		Model: "b",
		Cases: []CaseReport{{ID: "only-in-candidate", Structural: StructuralResult{Pass: true}}},
	}

	output := Compare(base, candidate)

	if strings.Contains(output, "only-in-base") == false || strings.Contains(output, "only-in-candidate") == false {
		t.Errorf("both case ids should appear:\n%s", output)
	}
	if strings.Contains(output, "缺失") == false {
		t.Errorf("want 缺失 marker for the report lacking a case:\n%s", output)
	}
}

func TestCompareMarksFailedCase(t *testing.T) {

	base := &Report{Model: "a", Cases: []CaseReport{{ID: "a", Error: "timeout"}}}
	candidate := &Report{Model: "b", Cases: []CaseReport{{ID: "a", Structural: StructuralResult{Pass: true}}}}

	output := Compare(base, candidate)

	if strings.Contains(output, "ERROR") == false {
		t.Errorf("want ERROR marker for failed case:\n%s", output)
	}
}

func TestWriteMultipleRowWithoutBase(t *testing.T) {

	builder := strings.Builder{}
	writeMultipleRow(&builder, "tokens.prompt", 0, 500)

	if strings.Contains(builder.String(), "0.00x") {
		t.Errorf("want dash instead of ratio when base is zero: %s", builder.String())
	}
	if strings.Contains(builder.String(), "-") == false {
		t.Errorf("want dash marker: %s", builder.String())
	}
}

func TestCompareShowsDifficultyGroups(t *testing.T) {

	base := &Report{
		Model: "a",
		Summary: Summary{
			ByDifficulty: map[string]DifficultySummary{
				DifficultyEasy: {CaseCount: 2, StructuralPassRate: 1, EnglishOnlyRatio: 0.01,
					JudgeScores: &JudgeScores{Accuracy: 4}, Usage: Usage{PromptTokens: 1000}},
				DifficultyHard: {CaseCount: 6, StructuralPassRate: 1, EnglishOnlyRatio: 0.05,
					JudgeScores: &JudgeScores{Accuracy: 3}, Usage: Usage{PromptTokens: 3000}},
			},
		},
	}
	candidate := &Report{
		Model: "b",
		Summary: Summary{
			ByDifficulty: map[string]DifficultySummary{
				DifficultyEasy: {CaseCount: 2, StructuralPassRate: 1, EnglishOnlyRatio: 0.01,
					JudgeScores: &JudgeScores{Accuracy: 4.2}, Usage: Usage{PromptTokens: 3000}},
				DifficultyHard: {CaseCount: 6, StructuralPassRate: 1, EnglishOnlyRatio: 0.02,
					JudgeScores: &JudgeScores{Accuracy: 4}, Usage: Usage{PromptTokens: 9000}},
			},
		},
	}

	output := Compare(base, candidate)

	for _, want := range []string{"按难度", "[easy]", "[hard]", "3.00x"} {
		if strings.Contains(output, want) == false {
			t.Errorf("missing %q in compare output:\n%s", want, output)
		}
	}
}

func TestCompareMarksMissingDifficultyGroup(t *testing.T) {

	base := &Report{
		Model: "a",
		Summary: Summary{
			ByDifficulty: map[string]DifficultySummary{DifficultyEasy: {CaseCount: 2}},
		},
	}
	candidate := &Report{
		Model:   "b",
		Summary: Summary{},
	}

	output := Compare(base, candidate)

	if strings.Contains(output, "其中一份报告缺少该难度的样本") == false {
		t.Errorf("want missing-difficulty notice:\n%s", output)
	}
}
