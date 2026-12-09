package translate_eval

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCorpus(t *testing.T) {

	root := t.TempDir()

	second := filepath.Join(root, "b-case")
	if err := os.MkdirAll(second, 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(second, "source.srt"), "1\n00:00:01,000 --> 00:00:01,600\nSecond.\n")

	first := filepath.Join(root, "a-case")
	if err := os.MkdirAll(first, 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(first, "source.srt"), "1\n00:00:01,000 --> 00:00:01,600\nFirst.\n")
	writeFile(t, filepath.Join(first, "tags.json"), `{"tags":["dense_short_dialogue"],"difficulty":"hard","note":"note text"}`)

	cases, err := LoadCorpus(root)
	if err != nil {
		t.Fatalf("LoadCorpus error: %v", err)
	}
	if len(cases) != 2 {
		t.Fatalf("want 2 cases, got %d", len(cases))
	}
	if cases[0].ID != "a-case" || cases[1].ID != "b-case" {
		t.Errorf("cases not sorted by id: %s, %s", cases[0].ID, cases[1].ID)
	}
	if len(cases[0].Tags) != 1 || cases[0].Tags[0] != "dense_short_dialogue" {
		t.Errorf("unexpected tags: %+v", cases[0].Tags)
	}
	if cases[0].Difficulty != DifficultyHard || cases[0].Note != "note text" {
		t.Errorf("unexpected difficulty/note: %+v", cases[0])
	}
	if cases[1].Tags != nil || cases[1].Difficulty != "" {
		t.Errorf("optional tags.json should be absent: %+v", cases[1])
	}
	if len(cases[0].Source) != 1 || cases[0].Source[0].Text != "First." {
		t.Errorf("unexpected source: %+v", cases[0].Source)
	}
}

func TestLoadCorpusMissingSource(t *testing.T) {

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "broken"), 0755); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadCorpus(root); err == nil {
		t.Fatal("want error when source.srt is missing")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
