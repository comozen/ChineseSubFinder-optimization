package translate_eval

import "testing"

func sourceCues() []Cue {
	return []Cue{
		{Index: 1, Start: "00:00:01,000", End: "00:00:01,600", Text: "Rick said the vault is upstairs."},
		{Index: 2, Start: "00:00:01,700", End: "00:00:02,300", Text: "Ask Rick yourself."},
		{Index: 3, Start: "00:00:02,400", End: "00:00:03,000", Text: "..."},
	}
}

func TestCheckStructuralPass(t *testing.T) {

	translated := []Cue{
		{Index: 1, Start: "00:00:01,000", End: "00:00:01,600", Text: "瑞克说金库在楼上。"},
		{Index: 2, Start: "00:00:01,700", End: "00:00:02,300", Text: "你自己去问瑞克。"},
		{Index: 3, Start: "00:00:02,400", End: "00:00:03,000", Text: "……"},
	}

	result := CheckStructural(sourceCues(), translated)
	if result.Pass == false {
		t.Fatalf("want pass, got fail reasons: %v", result.FailReasons)
	}
}

func TestCheckStructuralCueCountMismatch(t *testing.T) {

	result := CheckStructural(sourceCues(), sourceCues()[:2])
	if result.Pass || result.CueCountMatch {
		t.Fatal("want fail on cue count mismatch")
	}
}

func TestCheckStructuralTimelineChanged(t *testing.T) {

	translated := sourceCues()
	translated[1].Start = "00:00:09,000"

	result := CheckStructural(sourceCues(), translated)
	if result.Pass || result.TimelineIntact {
		t.Fatal("want fail on timeline change")
	}
}

func TestCheckStructuralEmptyCue(t *testing.T) {

	translated := sourceCues()
	translated[0].Text = "   "

	result := CheckStructural(sourceCues(), translated)
	if result.Pass || result.EmptyCueCount != 1 {
		t.Fatalf("want fail on empty cue, got %+v", result)
	}
}

func TestCheckStructuralOverlongLine(t *testing.T) {

	translated := sourceCues()
	translated[0].Text = "这是一行明显超过四十二个字符上限的中文字幕内容用来触发结构门的超长行检查需要再长一点才能超过上限"

	result := CheckStructural(sourceCues(), translated)
	if result.Pass || result.OverlongLines != 1 {
		t.Fatalf("want fail on overlong line, got %+v", result)
	}
}

func TestCheckHeuristicCountsResidualEnglish(t *testing.T) {

	translated := []Cue{
		{Text: "瑞克说金库在楼上。"},
		{Text: "Ask Rick yourself."},
		{Text: "瑞克 said no."},
	}

	result := CheckHeuristic(translated)
	if result.DialogueLines != 3 {
		t.Fatalf("want 3 dialogue lines, got %d", result.DialogueLines)
	}
	if result.EnglishOnlyLines != 1 {
		t.Errorf("want 1 english-only line, got %d", result.EnglishOnlyLines)
	}
	if result.MixedLines != 1 {
		t.Errorf("want 1 mixed line, got %d", result.MixedLines)
	}
	if result.EnglishOnlyRatio != 0.3333 {
		t.Errorf("want english ratio 0.3333, got %v", result.EnglishOnlyRatio)
	}
}

func TestCheckHeuristicPunctuationArtifacts(t *testing.T) {

	translated := []Cue{
		{Text: "瑞克说金库在楼上。"},
		{Text: "是的 / 。"},
		{Text: "……"},
	}

	result := CheckHeuristic(translated)
	if result.PunctuationArtifacts != 2 {
		t.Fatalf("want 2 punctuation artifacts, got %d", result.PunctuationArtifacts)
	}
}

func TestCheckHeuristicSkipsBlankLines(t *testing.T) {

	translated := []Cue{
		{Text: "瑞克说金库在楼上。\n   \n"},
	}

	result := CheckHeuristic(translated)
	if result.DialogueLines != 1 {
		t.Fatalf("blank lines should not count, got %d", result.DialogueLines)
	}
}

func TestCheckHeuristicEmptyInput(t *testing.T) {

	result := CheckHeuristic(nil)
	if result.DialogueLines != 0 || result.EnglishOnlyRatio != 0 {
		t.Fatalf("unexpected result for empty input: %+v", result)
	}
}
