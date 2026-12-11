package sub_timeline_fixer

import (
	"errors"
	"strings"
	"testing"

	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/ffmpeg_helper"
	"github.com/ChineseSubFinder/ChineseSubFinder/pkg/settings"
	"github.com/sirupsen/logrus"
)

func TestProcessReturnsErrorWhenDependenciesAreNotReady(t *testing.T) {
	originalFFmpegProbe := ffmpegVersionProbe
	originalFFSubSyncProbe := ffsubsyncVersionProbe
	t.Cleanup(func() {
		ffmpegVersionProbe = originalFFmpegProbe
		ffsubsyncVersionProbe = originalFFSubSyncProbe
	})

	ffmpegVersionProbe = func(_ *ffmpeg_helper.FFMPEGHelper) (string, error) {
		return "", errors.New("ffmpeg missing")
	}
	ffsubsyncVersionProbe = func() (string, error) {
		return "ffsubsync 0.5.0", nil
	}

	helper := NewSubTimelineFixerHelperEx(logrus.New(), *settings.NewTimelineFixerSettings())
	_, err := helper.Process("video.mkv", "subtitle.srt")
	if err == nil {
		t.Fatal("expected Process() to return error when dependencies are unavailable")
	}
	if !strings.Contains(err.Error(), "ffmpeg/ffprobe not ready") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseFFSubSyncReport(t *testing.T) {
	output := `
           INFO     score: 604299.000                           ffsubsync.py:255
           INFO     offset seconds: -3.500                       ffsubsync.py:256
           INFO     framerate scale factor: 1.001               ffsubsync.py:257
`
	report, ok := parseFFSubSyncReport(output)
	if !ok {
		t.Fatal("expected report to be parsed")
	}
	if report.OffsetSeconds != -3.5 {
		t.Fatalf("offset = %v, want -3.5", report.OffsetSeconds)
	}
	if report.ScaleFactor != 1.001 {
		t.Fatalf("scale = %v, want 1.001", report.ScaleFactor)
	}
	if report.Score != 604299 {
		t.Fatalf("score = %v, want 604299", report.Score)
	}

	if _, ok := parseFFSubSyncReport("no useful output here"); ok {
		t.Fatal("expected report parse to fail without offset line")
	}
}
