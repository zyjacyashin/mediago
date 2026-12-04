package service

import (
	"testing"
	"time"
)

func TestRefreshRuntimeHeadersExtendsExpiry(t *testing.T) {
	svc, _, _ := newTestService(t)
	const id int64 = 42
	svc.rememberRuntimeHeaders(id, "https://example.test/a.m3u8", []string{"Cookie: session=abc"})

	// Force the entry to look expired, then refresh as a terminal callback would.
	svc.runtimeMu.Lock()
	entry := svc.runtimeHeaders[id]
	entry.timer.Stop()
	entry.expiresAt = time.Now().UTC().Add(-time.Minute)
	svc.runtimeHeaders[id] = entry
	svc.runtimeMu.Unlock()

	svc.RefreshRuntimeHeaders(id)
	headers, expiresAt, ok := svc.runtimeHeadersFor(id, "https://example.test/a.m3u8")
	if !ok {
		t.Fatal("refreshed credentials were dropped")
	}
	if len(headers) != 1 || headers[0] != "Cookie: session=abc" {
		t.Fatalf("headers = %v", headers)
	}
	if remaining := time.Until(expiresAt); remaining < RuntimeHeaderTTL/2 {
		t.Fatalf("expiry was not extended: %v remaining", remaining)
	}
}

func TestRuntimeHeadersSurviveExpiryWhileTaskIsScheduled(t *testing.T) {
	svc, videoRepo, downloader := newTestService(t)
	video := createVideo(t, videoRepo, "credential-task", "pending", true)
	if err := svc.StartDownloadWithRuntimeHeaders(video.ID, video.URL, downloader.config.localDir, true, []string{"Cookie: session=abc"}); err != nil {
		t.Fatalf("start with headers: %v", err)
	}

	svc.runtimeMu.Lock()
	entry := svc.runtimeHeaders[video.ID]
	entry.timer.Stop()
	entry.expiresAt = time.Now().UTC().Add(-time.Minute)
	svc.runtimeHeaders[video.ID] = entry
	svc.runtimeMu.Unlock()

	if _, _, ok := svc.runtimeHeadersFor(video.ID, video.URL); !ok {
		t.Fatal("credentials of a scheduled task expired")
	}
}

func TestExpiredRuntimeHeadersAreDroppedWhenIdle(t *testing.T) {
	svc, _, _ := newTestService(t)
	const id int64 = 7
	svc.rememberRuntimeHeaders(id, "https://example.test/b.m3u8", []string{"Cookie: session=abc"})
	svc.runtimeMu.Lock()
	entry := svc.runtimeHeaders[id]
	entry.timer.Stop()
	entry.expiresAt = time.Now().UTC().Add(-time.Minute)
	svc.runtimeHeaders[id] = entry
	svc.runtimeMu.Unlock()

	if _, _, ok := svc.runtimeHeadersFor(id, "https://example.test/b.m3u8"); ok {
		t.Fatal("expired credentials of an idle task were kept")
	}
}

func TestGetDownloadTaskExposesPersistedFailureCode(t *testing.T) {
	svc, videoRepo, downloader := newTestService(t)
	video := createVideo(t, videoRepo, "failed-task", "failed", false)
	if _, err := videoRepo.Update(video.ID, map[string]any{"lastErrorCode": "credentials_expired"}); err != nil {
		t.Fatalf("update failure code: %v", err)
	}

	record, err := svc.GetDownloadTask(video.ID, downloader.config.localDir)
	if err != nil {
		t.Fatalf("get task: %v", err)
	}
	if record.FailureCode != "credentials_expired" {
		t.Fatalf("failureCode = %q, want credentials_expired", record.FailureCode)
	}
}
