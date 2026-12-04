package service

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestStartDownloadModeRestartClearsSegments(t *testing.T) {
	svc, videoRepo, downloader := newTestService(t)
	video := createVideo(t, videoRepo, "restart-task", "failed", false)
	scratch := filepath.Join(downloader.config.localDir, "restart-task")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "seg-1.ts"), []byte("segment"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := svc.StartDownloadMode(video.ID, downloader.config.localDir, true, true); err != nil {
		t.Fatalf("start: %v", err)
	}
	params := <-downloader.params
	if params.Resumed {
		t.Fatal("restart must not resume from discarded segments")
	}
	if _, err := os.Stat(scratch); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("restart kept the scratch directory: %v", err)
	}
}

func TestStartDownloadModeContinueKeepsSegments(t *testing.T) {
	svc, videoRepo, downloader := newTestService(t)
	video := createVideo(t, videoRepo, "continue-task", "stopped", false)
	scratch := filepath.Join(downloader.config.localDir, "continue-task")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "seg-1.ts"), []byte("segment"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := svc.StartDownloadMode(video.ID, downloader.config.localDir, true, false); err != nil {
		t.Fatalf("start: %v", err)
	}
	params := <-downloader.params
	if !params.Resumed {
		t.Fatal("continue must report that previous segments are reused")
	}
	if _, err := os.Stat(filepath.Join(scratch, "seg-1.ts")); err != nil {
		t.Fatalf("continue removed existing segments: %v", err)
	}
}
