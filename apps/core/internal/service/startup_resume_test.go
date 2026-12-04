package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResumeInterruptedDownloads(t *testing.T) {
	svc, videoRepo, downloader := newTestService(t)
	pending := createVideo(t, videoRepo, "pending-task", "pending", false)
	running := createVideo(t, videoRepo, "running-task", "downloading", false)
	blocked := createVideo(t, videoRepo, "blocked-task", "pending", true)
	done := createVideo(t, videoRepo, "done-task", "success", false)

	resumed, credentials, err := svc.ResumeInterruptedDownloads(downloader.config.localDir, true)
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if resumed != 2 || credentials != 1 {
		t.Fatalf("resumed=%d credentials=%d, want 2 and 1", resumed, credentials)
	}
	for _, id := range []int64{pending.ID, running.ID} {
		if !svc.IsScheduled(id) {
			t.Fatalf("task %d was not scheduled after recovery", id)
		}
	}
	stored, err := videoRepo.FindByIDOrFail(blocked.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != "failed" || stored.LastErrorCode != "credentials_expired" {
		t.Fatalf("blocked task = %s/%q, want failed/credentials_expired", stored.Status, stored.LastErrorCode)
	}
	untouched, err := videoRepo.FindByIDOrFail(done.ID)
	if err != nil {
		t.Fatal(err)
	}
	if untouched.Status != "success" {
		t.Fatalf("completed task changed to %s", untouched.Status)
	}

	// A second pass must not double-enqueue scheduled tasks or re-fail the
	// blocked one.
	resumed, credentials, err = svc.ResumeInterruptedDownloads(downloader.config.localDir, true)
	if err != nil {
		t.Fatalf("second resume: %v", err)
	}
	if resumed != 0 || credentials != 0 {
		t.Fatalf("second pass resumed=%d credentials=%d, want 0 and 0", resumed, credentials)
	}
}

func TestResumeInterruptedDownloadsResumesFromExistingSegments(t *testing.T) {
	svc, videoRepo, downloader := newTestService(t)
	createVideo(t, videoRepo, "resumed-task", "downloading", false)
	scratch := filepath.Join(downloader.config.localDir, "resumed-task")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "seg-1.ts"), []byte("segment"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, _, err := svc.ResumeInterruptedDownloads(downloader.config.localDir, true); err != nil {
		t.Fatalf("resume: %v", err)
	}
	params := <-downloader.params
	if !params.Resumed {
		t.Fatal("recovered task did not report that it continues from existing segments")
	}
	if _, err := os.Stat(filepath.Join(scratch, "seg-1.ts")); err != nil {
		t.Fatalf("resume removed existing segments: %v", err)
	}
}
