package core

import (
	"errors"
	"fmt"
	"testing"
)

func TestDescribeDownloadFailureCredentialsExpired(t *testing.T) {
	wrapped := fmt.Errorf("start download: %w", ErrCredentialsExpired)
	failure := DescribeDownloadFailure(wrapped)
	if failure.Code != "credentials_expired" {
		t.Fatalf("code = %q, want credentials_expired", failure.Code)
	}
	if failure.Retryable {
		t.Fatal("credentials_expired must not be advertised as retryable without new credentials")
	}
	if failure.Message == "" {
		t.Fatal("credentials_expired needs a user-readable message")
	}
}

func TestDownloadFailureFromCodeCredentialsExpired(t *testing.T) {
	failure := DownloadFailureFromCode("credentials_expired")
	if failure.Code != "credentials_expired" {
		t.Fatalf("code = %q, want credentials_expired", failure.Code)
	}
	if !errors.Is(ErrCredentialsExpired, ErrCredentialsExpired) {
		t.Fatal("sentinel must stay an error")
	}
	// Unknown codes still fall back to the generic failure instead of leaking.
	if fallback := DownloadFailureFromCode("something_new"); fallback.Code != "download_failed" {
		t.Fatalf("fallback code = %q, want download_failed", fallback.Code)
	}
}
