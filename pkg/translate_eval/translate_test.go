package translate_eval

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseTranslateReply(t *testing.T) {

	reply := `[{"i":0,"zh":"你好"},{"i":1,"zh":"世界"}]`

	texts, err := parseTranslateReply(reply)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if len(texts) != 2 || texts[0] != "你好" || texts[1] != "世界" {
		t.Fatalf("unexpected texts: %#v", texts)
	}
}

func TestParseTranslateReplyWithCodeFence(t *testing.T) {

	reply := "```json\n[{\"i\":0,\"zh\":\"你好\"}]\n```"

	texts, err := parseTranslateReply(reply)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if len(texts) != 1 || texts[0] != "你好" {
		t.Fatalf("unexpected texts: %#v", texts)
	}
}

func TestParseTranslateReplyKeepsBracketInsideText(t *testing.T) {

	reply := `[{"i":0,"zh":"数组[0]和列表[1]"}]`

	texts, err := parseTranslateReply(reply)
	if err != nil {
		t.Fatalf("parseTranslateReply error: %v", err)
	}
	if len(texts) != 1 || texts[0] != "数组[0]和列表[1]" {
		t.Fatalf("unexpected texts: %#v", texts)
	}
}

func TestParseTranslateReplyWithoutArray(t *testing.T) {

	if _, err := parseTranslateReply("抱歉，我无法翻译。"); err == nil {
		t.Fatal("want error when reply has no json array")
	}
}

func TestBuildTranslateUserListsAllCues(t *testing.T) {

	source := []Cue{{Text: "Ask Rick yourself."}, {Text: "Fine."}}

	user := buildTranslateUser(source)

	if strings.Contains(user, `"i":0`) == false || strings.Contains(user, `"i":1`) == false {
		t.Errorf("every cue should be listed with its index: %s", user)
	}
	if strings.Contains(user, "Ask Rick yourself.") == false || strings.Contains(user, "Fine.") == false {
		t.Errorf("cue text missing from prompt: %s", user)
	}
}

func TestBuildTranslateUserEscapesQuotesInCue(t *testing.T) {

	target := []Cue{{Text: `He said "take the job".`}}

	user := buildTranslateUser(target)

	cueLine := ""
	for _, line := range strings.Split(user, "\n") {
		if strings.Contains(line, `"en":`) {
			cueLine = line
			break
		}
	}
	if cueLine == "" {
		t.Fatalf("no cue line in prompt: %s", user)
	}

	start := strings.Index(cueLine, "{")
	end := strings.LastIndex(cueLine, "}")
	parsed := struct {
		En string `json:"en"`
	}{}
	if err := json.Unmarshal([]byte(cueLine[start:end+1]), &parsed); err != nil {
		t.Fatalf("cue line is not valid json: %v, line: %s", err, cueLine)
	}
	if parsed.En != `He said "take the job".` {
		t.Errorf("cue text not preserved through escaping: %q", parsed.En)
	}
}
