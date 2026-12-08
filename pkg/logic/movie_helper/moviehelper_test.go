package movie_helper

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/log_helper"
)

func TestMovieHasChineseSubExcludesDanmaku(t *testing.T) {
	root := t.TempDir()
	videoPath := filepath.Join(root, "希望.WEB-DL.2160p.DDP 5.1 Atmos.mkv")
	normalSubName := "希望.WEB-DL.2160p.DDP 5.1 Atmos.zh.ass"
	danmakuSubName := "希望.WEB-DL.2160p.DDP 5.1 Atmos.chs[MgtvID_danmu].ass"

	writeAss := func(name string) {
		t.Helper()
		content := strings.Join([]string{
			"[Script Info]",
			"Title: danmaku",
			"",
			"[V4+ Styles]",
			"Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, Alignment, MarginL, MarginR, MarginV, Encoding",
			"Style: Danmaku,Arial,20,&H00FFFFFF,&H000000FF,&H00000000,&H00000000,0,0,0,0,100,100,0,0,1,2,2,2,10,10,10,1",
			"",
			"[Events]",
			"Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text",
			`Dialogue: 0,0:00:01.00,0:00:05.00,Danmaku,,0,0,0,,{\move(1920,100,-500,100)}这一段剧情实在是太精彩了`,
			`Dialogue: 0,0:00:02.00,0:00:06.00,Danmaku,,0,0,0,,前方高能请注意大家快躲开一点`,
			`Dialogue: 0,0:00:03.00,0:00:07.00,Danmaku,,0,0,0,,这个画面的细节做得非常漂亮`,
			"",
		}, "\n")
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile(%s) error = %v", name, err)
		}
	}

	// 同名内容以普通字幕命名时，应当判定为已有中文字幕
	writeAss(normalSubName)
	found, _, _, err := MovieHasChineseSub(log_helper.GetLogger4Tester(), videoPath)
	if err != nil {
		t.Fatalf("MovieHasChineseSub() error = %v", err)
	}
	if found != true {
		t.Fatal("MovieHasChineseSub() = false, want true for normal chinese sub")
	}

	// 同样的内容改名为弹幕命名后，不应再计入已有中文字幕
	normalSubPath := filepath.Join(root, normalSubName)
	if err := os.Rename(normalSubPath, filepath.Join(root, danmakuSubName)); err != nil {
		t.Fatalf("Rename error = %v", err)
	}
	found, _, fitSubList, err := MovieHasChineseSub(log_helper.GetLogger4Tester(), videoPath)
	if err != nil {
		t.Fatalf("MovieHasChineseSub() error = %v", err)
	}
	if found == true {
		t.Fatal("MovieHasChineseSub() = true, want false when only danmaku exists")
	}
	for _, subPath := range fitSubList {
		if strings.Contains(subPath, "danmu") {
			t.Fatalf("danmaku file %s should not be in fit sub list", subPath)
		}
	}
}
