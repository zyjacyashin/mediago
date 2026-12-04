package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetDownloadTaskReportsResumedSegments(t *testing.T) {
	svc, videoRepo, downloader := newTestService(t)
	video := createVideo(t, videoRepo, "resumed-dto", "downloading", false)
	scratch := filepath.Join(downloader.config.localDir, "resumed-dto")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "seg-1.ts"), []byte("segment"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := svc.StartDownloadMode(video.ID, downloader.config.localDir, true, false); err != nil {
		t.Fatalf("start: %v", err)
	}
	<-downloader.params

	record, err := svc.GetDownloadTask(video.ID, downloader.config.localDir)
	if err != nil {
		t.Fatalf("get task: %v", err)
	}
	if !record.Resumed {
		t.Fatal("serialized task does not expose the resumed state")
	}
}
