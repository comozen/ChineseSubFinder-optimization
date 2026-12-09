package translate_eval

import (
	"strings"
	"testing"
)

func TestParseSrt(t *testing.T) {

	content := `1
00:00:01,000 --> 00:00:01,600
What?

2
00:00:01,700 --> 00:00:02,300
You heard me.
`

	cues, err := ParseSrt(content)
	if err != nil {
		t.Fatalf("ParseSrt error: %v", err)
	}
	if len(cues) != 2 {
		t.Fatalf("want 2 cues, got %d", len(cues))
	}
	if cues[0].Index != 1 || cues[0].Start != "00:00:01,000" || cues[0].End != "00:00:01,600" {
		t.Errorf("unexpected first cue: %+v", cues[0])
	}
	if cues[0].Text != "What?" {
		t.Errorf("want text %q, got %q", "What?", cues[0].Text)
	}
}

func TestParseSrtKeepsMultiLineText(t *testing.T) {

	content := `1
00:01:20,000 --> 00:01:22,000
Wait, you mean the
whole thing?
`

	cues, err := ParseSrt(content)
	if err != nil {
		t.Fatalf("ParseSrt error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("want 1 cue, got %d", len(cues))
	}
	if cues[0].Text != "Wait, you mean the\nwhole thing?" {
		t.Errorf("multi line text not preserved: %q", cues[0].Text)
	}
}

func TestParseSrtSkipsBlockWithoutTimeline(t *testing.T) {

	content := `1
00:00:01,000 --> 00:00:01,600
Real cue

THIS BLOCK HAS NO TIMELINE
just noise
`

	cues, err := ParseSrt(content)
	if err != nil {
		t.Fatalf("ParseSrt error: %v", err)
	}
	if len(cues) != 1 {
		t.Fatalf("want 1 cue, got %d", len(cues))
	}
	if cues[0].Text != "Real cue" {
		t.Errorf("unexpected cue: %+v", cues[0])
	}
}

func TestParseSrtEmpty(t *testing.T) {

	if _, err := ParseSrt("   \n\n  "); err == nil {
		t.Fatal("want error for content without cues")
	}
}

func TestToSrtRoundTrip(t *testing.T) {

	content := `1
00:00:01,000 --> 00:00:01,600
What?

2
00:00:01,700 --> 00:00:02,300
Wait, you mean the
whole thing?
`

	cues, err := ParseSrt(content)
	if err != nil {
		t.Fatalf("ParseSrt error: %v", err)
	}

	reparsed, err := ParseSrt(ToSrt(cues))
	if err != nil {
		t.Fatalf("reparse error: %v", err)
	}
	if len(reparsed) != len(cues) {
		t.Fatalf("cue count changed: %d -> %d", len(cues), len(reparsed))
	}
	for i := range cues {
		if reparsed[i] != cues[i] {
			t.Errorf("cue %d changed: %+v -> %+v", i, cues[i], reparsed[i])
		}
	}
}

func TestParseSrtHandlesCarriageReturn(t *testing.T) {

	content := "1\r\n00:00:01,000 --> 00:00:01,600\r\nHello\r\n"

	cues, err := ParseSrt(content)
	if err != nil {
		t.Fatalf("ParseSrt error: %v", err)
	}
	if len(cues) != 1 || strings.TrimSpace(cues[0].Text) != "Hello" {
		t.Fatalf("unexpected cues: %+v", cues)
	}
}
