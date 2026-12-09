package translate_eval

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

const (
	DifficultyEasy = "easy"
	DifficultyHard = "hard"
)

// Case 一个回归样本
type Case struct {
	ID         string
	Tags       []string
	Difficulty string
	Note       string
	Source     []Cue
}

type caseTags struct {
	Tags       []string `json:"tags"`
	Difficulty string   `json:"difficulty"`
	Note       string   `json:"note"`
}

// LoadCorpus 遍历语料目录，每个子目录是一个样本，按 ID 排序保证多次运行顺序一致
func LoadCorpus(rootDir string) ([]Case, error) {

	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return nil, err
	}

	cases := make([]Case, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() == false {
			continue
		}

		caseDir := filepath.Join(rootDir, entry.Name())
		sourceBytes, err := os.ReadFile(filepath.Join(caseDir, "source.srt"))
		if err != nil {
			return nil, err
		}
		cues, err := ParseSrt(string(sourceBytes))
		if err != nil {
			return nil, err
		}

		oneCase := Case{ID: entry.Name(), Source: cues}

		if tagsBytes, err := os.ReadFile(filepath.Join(caseDir, "tags.json")); err == nil {
			tags := caseTags{}
			if err = json.Unmarshal(tagsBytes, &tags); err != nil {
				return nil, err
			}
			oneCase.Tags = tags.Tags
			oneCase.Difficulty = tags.Difficulty
			oneCase.Note = tags.Note
		}

		cases = append(cases, oneCase)
	}

	sort.Slice(cases, func(i, j int) bool { return cases[i].ID < cases[j].ID })

	return cases, nil
}
