package translate_eval

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

const maxLineLength = 42

var (
	punctuationOnlyLineRegexp = regexp.MustCompile(`^[\s\p{P}\p{S}]+$`)
	slashArtifactRegexp       = regexp.MustCompile(`/\s*[，。！？、；：]`)
	// 样式标签不算中英混排，判断前先剥掉
	styleTagRegexp = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
)

// StructuralResult L0 结构门，任一项不过即判失败
type StructuralResult struct {
	Pass           bool     `json:"pass"`
	CueCountMatch  bool     `json:"cue_count_match"`
	TimelineIntact bool     `json:"timeline_intact"`
	EmptyCueCount  int      `json:"empty_cue_count"`
	OverlongLines  int      `json:"overlong_lines"`
	FailReasons    []string `json:"fail_reasons,omitempty"`
}

// HeuristicResult L1 启发式门
type HeuristicResult struct {
	DialogueLines        int     `json:"dialogue_lines"`
	EnglishOnlyLines     int     `json:"english_only_lines"`
	EnglishOnlyRatio     float64 `json:"english_only_line_ratio"`
	MixedLines           int     `json:"mixed_lines"`
	MixedRatio           float64 `json:"mixed_line_ratio"`
	PunctuationArtifacts int     `json:"punctuation_artifacts"`
}

// CheckStructural 校验译文与原文的结构一致性
func CheckStructural(source, translated []Cue) StructuralResult {

	result := StructuralResult{
		Pass:           true,
		CueCountMatch:  len(source) == len(translated),
		TimelineIntact: true,
	}

	if result.CueCountMatch == false {
		result.FailReasons = append(result.FailReasons,
			fmt.Sprintf("cue count mismatch: source %d, translated %d", len(source), len(translated)))
	} else {
		for i := range source {
			if source[i].Start != translated[i].Start || source[i].End != translated[i].End {
				result.TimelineIntact = false
				break
			}
		}
		if result.TimelineIntact == false {
			result.FailReasons = append(result.FailReasons, "timeline changed")
		}
	}

	for _, cue := range translated {
		if strings.TrimSpace(cue.Text) == "" {
			result.EmptyCueCount++
		}
		for _, line := range strings.Split(cue.Text, "\n") {
			if len([]rune(strings.TrimSpace(line))) > maxLineLength {
				result.OverlongLines++
			}
		}
	}

	if result.EmptyCueCount > 0 {
		result.FailReasons = append(result.FailReasons, fmt.Sprintf("%d empty cues", result.EmptyCueCount))
	}
	if result.OverlongLines > 0 {
		result.FailReasons = append(result.FailReasons, fmt.Sprintf("%d lines over %d chars", result.OverlongLines, maxLineLength))
	}

	result.Pass = len(result.FailReasons) == 0

	return result
}

// CheckHeuristic 统计英文残留、中英混排与标点伪影
func CheckHeuristic(translated []Cue) HeuristicResult {

	result := HeuristicResult{}

	for _, cue := range translated {
		for _, line := range strings.Split(cue.Text, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			result.DialogueLines++

			if punctuationOnlyLineRegexp.MatchString(trimmed) || slashArtifactRegexp.MatchString(trimmed) {
				result.PunctuationArtifacts++
			}

			hasLatin, hasHan := classifyLine(trimmed)
			switch {
			case hasLatin && hasHan:
				result.MixedLines++
			case hasLatin && hasHan == false:
				result.EnglishOnlyLines++
			}
		}
	}

	if result.DialogueLines > 0 {
		result.EnglishOnlyRatio = round4(float64(result.EnglishOnlyLines) / float64(result.DialogueLines))
		result.MixedRatio = round4(float64(result.MixedLines) / float64(result.DialogueLines))
	}

	return result
}

func classifyLine(line string) (hasLatin, hasHan bool) {

	stripped := styleTagRegexp.ReplaceAllString(line, "")

	for _, r := range stripped {
		switch {
		case unicode.Is(unicode.Han, r):
			hasHan = true
		case unicode.Is(unicode.Latin, r):
			hasLatin = true
		}
	}

	return hasLatin, hasHan
}

func round4(value float64) float64 {
	return float64(int(value*10000+0.5)) / 10000
}
