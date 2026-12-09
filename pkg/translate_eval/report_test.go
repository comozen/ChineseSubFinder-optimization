package translate_eval

import "testing"

func TestSummarizeCountsFailedCaseAsNotPassed(t *testing.T) {

	cases := []CaseReport{
		{
			ID:         "ok",
			Structural: StructuralResult{Pass: true},
			Heuristic:  HeuristicResult{DialogueLines: 10, EnglishOnlyLines: 1, MixedLines: 2},
		},
		{ID: "failed", Error: "boom"},
	}

	summary := Summarize(cases)

	if summary.CaseCount != 2 {
		t.Errorf("want 2 cases, got %d", summary.CaseCount)
	}
	if summary.StructuralPassRate != 0.5 {
		t.Errorf("want pass rate 0.5, got %v", summary.StructuralPassRate)
	}
	if summary.EnglishOnlyRatio != 0.1 {
		t.Errorf("want english ratio 0.1, got %v", summary.EnglishOnlyRatio)
	}
	if summary.MixedRatio != 0.2 {
		t.Errorf("want mixed ratio 0.2, got %v", summary.MixedRatio)
	}
}

func TestSummarizeWeightsJudgeBySegments(t *testing.T) {

	cases := []CaseReport{
		{Judge: &JudgeResult{Scores: JudgeScores{Accuracy: 4, Overreach: 1}, Segments: 1}},
		{Judge: &JudgeResult{Scores: JudgeScores{Accuracy: 2, Overreach: 3}, Segments: 3}},
	}

	summary := Summarize(cases)

	if summary.JudgeScores == nil {
		t.Fatal("want judge scores, got nil")
	}
	if summary.JudgeScores.Accuracy != 2.5 {
		t.Errorf("want weighted accuracy 2.5, got %v", summary.JudgeScores.Accuracy)
	}
	if summary.JudgeScores.Overreach != 2.5 {
		t.Errorf("want weighted overreach 2.5, got %v", summary.JudgeScores.Overreach)
	}
}

func TestSummarizeAccumulatesUsage(t *testing.T) {

	cases := []CaseReport{
		{Usage: Usage{PromptTokens: 100, CompletionTokens: 20}, Judge: &JudgeResult{Usage: Usage{PromptTokens: 30, CompletionTokens: 5}}},
		{Usage: Usage{PromptTokens: 50, CompletionTokens: 10}},
	}

	summary := Summarize(cases)

	if summary.Usage.PromptTokens != 180 || summary.Usage.CompletionTokens != 35 {
		t.Errorf("unexpected usage: %+v", summary.Usage)
	}
}

func TestSummarizeEmpty(t *testing.T) {

	summary := Summarize(nil)

	if summary.CaseCount != 0 || summary.StructuralPassRate != 0 || summary.JudgeScores != nil {
		t.Errorf("unexpected summary for empty input: %+v", summary)
	}
}

func TestSummarizeGroupsByDifficulty(t *testing.T) {

	cases := []CaseReport{
		{
			Difficulty: DifficultyEasy,
			Structural: StructuralResult{Pass: true},
			Heuristic:  HeuristicResult{DialogueLines: 10, EnglishOnlyLines: 1},
		},
		{
			Difficulty: DifficultyHard,
			Structural: StructuralResult{Pass: false},
			Heuristic:  HeuristicResult{DialogueLines: 20, EnglishOnlyLines: 4},
		},
	}

	summary := Summarize(cases)

	if len(summary.ByDifficulty) != 2 {
		t.Fatalf("want 2 difficulty groups, got %d", len(summary.ByDifficulty))
	}

	easy := summary.ByDifficulty[DifficultyEasy]
	if easy.CaseCount != 1 || easy.StructuralPassRate != 1 || easy.EnglishOnlyRatio != 0.1 {
		t.Errorf("unexpected easy summary: %+v", easy)
	}

	hard := summary.ByDifficulty[DifficultyHard]
	if hard.CaseCount != 1 || hard.StructuralPassRate != 0 || hard.EnglishOnlyRatio != 0.2 {
		t.Errorf("unexpected hard summary: %+v", hard)
	}

	if summary.CaseCount != 2 {
		t.Errorf("total case count should stay 2, got %d", summary.CaseCount)
	}
}

func TestSummarizeSkipsCasesWithoutDifficulty(t *testing.T) {

	cases := []CaseReport{{Structural: StructuralResult{Pass: true}}}

	summary := Summarize(cases)

	if len(summary.ByDifficulty) != 0 {
		t.Fatalf("want no difficulty group, got %+v", summary.ByDifficulty)
	}
	if summary.CaseCount != 1 {
		t.Errorf("total should still count the case, got %d", summary.CaseCount)
	}
}

func TestSummarizeDifficultyGroupExcludesFailedCases(t *testing.T) {

	cases := []CaseReport{
		{Difficulty: DifficultyEasy, Structural: StructuralResult{Pass: true}, Heuristic: HeuristicResult{DialogueLines: 10}},
		{Difficulty: DifficultyEasy, Error: "boom"},
	}

	summary := Summarize(cases)

	easy := summary.ByDifficulty[DifficultyEasy]
	if easy.CaseCount != 2 {
		t.Errorf("failed case should still count toward case_count, got %d", easy.CaseCount)
	}
	if easy.StructuralPassRate != 0.5 {
		t.Errorf("want pass rate 0.5, got %v", easy.StructuralPassRate)
	}
}
