package translate_eval

import (
	"strings"
	"testing"
)

func TestSrtTimeToAssTime(t *testing.T) {

	cases := []struct {
		in   string
		want string
	}{
		{"00:00:10,369", "0:00:10.36"},
		{"01:23:45,678", "1:23:45.67"},
		{"00:00:00,000", "0:00:00.00"},
		{"00:00:59,999", "0:00:59.99"},
	}

	for _, oneCase := range cases {
		got, err := srtTimeToAssTime(oneCase.in)
		if err != nil {
			t.Fatalf("srtTimeToAssTime(%q) error: %v", oneCase.in, err)
		}
		if got != oneCase.want {
			t.Errorf("srtTimeToAssTime(%q) = %q, want %q", oneCase.in, got, oneCase.want)
		}
	}
}

func TestToAssBuildsBilingualLines(t *testing.T) {

	source := []Cue{{Index: 1, Start: "00:00:10,369", End: "00:00:12,337", Text: "Hello there."}}
	translated := []Cue{{Index: 1, Start: "00:00:10,369", End: "00:00:12,337", Text: "你好。"}}

	ass, err := ToAss(source, translated)
	if err != nil {
		t.Fatalf("ToAss error: %v", err)
	}

	if strings.Contains(ass, "[Script Info]") == false || strings.Contains(ass, "[Events]") == false {
		t.Fatal("ass header missing")
	}
	if strings.Contains(ass, "PlayResX: 1920") == false {
		t.Error("play resolution missing")
	}

	// 中文用 Default 样式，英文切到 English 样式
	wantLine := `你好。\N{\rEnglish}Hello there.`
	if strings.Contains(ass, wantLine) == false {
		t.Errorf("bilingual line missing, got:\n%s", ass)
	}
	if strings.Contains(ass, "Dialogue: 0,0:00:10.36,0:00:12.33,Default,,0,0,0,,") == false {
		t.Errorf("dialogue timing wrong, got:\n%s", ass)
	}
}

func TestToAssConvertsStyleTags(t *testing.T) {

	source := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "<i>He didn't look back.</i>"}}
	translated := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "他没有回头。"}}

	ass, err := ToAss(source, translated)
	if err != nil {
		t.Fatalf("ToAss error: %v", err)
	}

	if strings.Contains(ass, `<i>`) {
		t.Error("html italic tag should be converted")
	}
	if strings.Contains(ass, `{\i1}He didn't look back.{\i0}`) == false {
		t.Errorf("ass italic tags missing, got:\n%s", ass)
	}
}

func TestToAssEscapesBraces(t *testing.T) {

	source := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "a {brace} here"}}
	translated := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "括号"}}

	ass, err := ToAss(source, translated)
	if err != nil {
		t.Fatalf("ToAss error: %v", err)
	}

	if strings.Contains(ass, "{brace}") {
		t.Error("raw braces should be escaped so ass doesn't parse them as tags")
	}
	if strings.Contains(ass, "a (brace) here") == false {
		t.Errorf("escaped text missing, got:\n%s", ass)
	}
}

func TestToAssRejectsMismatchedCues(t *testing.T) {

	source := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "a"}}
	translated := []Cue{}

	if _, err := ToAss(source, translated); err == nil {
		t.Fatal("want error on cue count mismatch")
	}
}
func TestParseBilingualAssRoundTrip(t *testing.T) {

	source := []Cue{{Start: "00:00:10,369", End: "00:00:12,337", Text: "Hello there."}}
	translated := []Cue{{Start: "00:00:10,369", End: "00:00:12,337", Text: "你好。"}}

	ass, err := ToAss(source, translated)
	if err != nil {
		t.Fatalf("ToAss error: %v", err)
	}

	cues, err := ParseBilingualAss(ass)
	if err != nil {
		t.Fatalf("ParseBilingualAss error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("want 1 cue, got %d", len(cues))
	}
	if cues[0].Start != "0:00:10.36" || cues[0].End != "0:00:12.33" {
		t.Errorf("unexpected timing: %+v", cues[0])
	}
	if cues[0].Chinese != "你好。" {
		t.Errorf("want chinese 你好。, got %q", cues[0].Chinese)
	}
	if cues[0].English != "Hello there." {
		t.Errorf("want english Hello there., got %q", cues[0].English)
	}
}

func TestParseBilingualAssStripsStyleTags(t *testing.T) {

	source := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "<i>He didn't look back.</i>"}}
	translated := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "他没有回头。"}}

	ass, err := ToAss(source, translated)
	if err != nil {
		t.Fatalf("ToAss error: %v", err)
	}

	cues, err := ParseBilingualAss(ass)
	if err != nil {
		t.Fatalf("ParseBilingualAss error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("want 1 cue, got %d", len(cues))
	}
	if cues[0].English != "He didn't look back." {
		t.Errorf("style tags not stripped, got %q", cues[0].English)
	}
	if cues[0].Chinese != "他没有回头。" {
		t.Errorf("unexpected chinese %q", cues[0].Chinese)
	}
}

func TestParseBilingualAssWithoutEvents(t *testing.T) {

	if _, err := ParseBilingualAss("[Script Info]\nScriptType: v4.00+"); err == nil {
		t.Fatal("want error when no dialogue parsed")
	}
}

func TestToSrtCarriesMarker(t *testing.T) {

	srt := ToSrt([]Cue{{Index: 1, Start: "00:00:01,000", End: "00:00:02,000", Text: "你好"}})

	if HasSubHubMarker(srt) == false {
		t.Error("generated srt should carry the marker")
	}

	// 标记块不能被当成字幕
	cues, err := ParseSrt(srt)
	if err != nil {
		t.Fatalf("ParseSrt error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("marker should not become a cue, got %d cues", len(cues))
	}
}

func TestToAssCarriesMarker(t *testing.T) {

	source := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "Hello."}}
	translated := []Cue{{Start: "00:00:01,000", End: "00:00:02,000", Text: "你好。"}}

	ass, err := ToAss(source, translated)
	if err != nil {
		t.Fatalf("ToAss error: %v", err)
	}

	if HasSubHubMarker(ass) == false {
		t.Error("generated ass should carry the marker")
	}

	// 标记行不能被解析成对白
	cues, err := ParseBilingualAss(ass)
	if err != nil {
		t.Fatalf("ParseBilingualAss error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("marker should not become a cue, got %d cues", len(cues))
	}
}

func TestHasSubHubMarker(t *testing.T) {

	if HasSubHubMarker("1\n00:00:01,000 --> 00:00:02,000\n你好\n") {
		t.Error("plain subtitle should not carry the marker")
	}
	if HasSubHubMarker("anything Powered by SubHUB anything") == false {
		t.Error("marker text should be detected")
	}
}
