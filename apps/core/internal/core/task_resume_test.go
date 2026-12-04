package core

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTaskScratchDirectoryStaysInsideRoot(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"../escape", "a/b", "..", "task.mp4"} {
		dir, err := TaskScratchDirectory(TypeM3U8, root, "", "", name, false)
		if err != nil {
			t.Fatalf("name %q: unexpected error: %v", name, err)
		}
		relative, err := filepath.Rel(root, dir)
		if err != nil || !filepath.IsLocal(relative) || strings.ContainsRune(relative, filepath.Separator) {
			t.Fatalf("name %q resolved outside the download root: %q", name, relative)
		}
	}
}

func TestTaskScratchDirectoryMissingRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "does-not-exist")
	dir, err := TaskScratchDirectory(TypeM3U8, root, "", "", "task", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dir != "" {
		t.Fatalf("dir = %q, want empty for a missing download root", dir)
	}
}

func TestClearTaskScratchDirectoryOnlyRemovesThatTask(t *testing.T) {
	root := t.TempDir()
	scratch := filepath.Join(root, "task")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(scratch, "seg-1.ts"), []byte("segment"), 0o600); err != nil {
		t.Fatal(err)
	}
	sibling := filepath.Join(root, "other")
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "task.mp4")
	if err := os.WriteFile(output, []byte("media"), 0o600); err != nil {
		t.Fatal(err)
	}

	dir, err := TaskScratchDirectory(TypeM3U8, root, "", "", "task.mp4", false)
	if err != nil {
		t.Fatalf("resolve scratch: %v", err)
	}
	if count := TaskScratchFileCount(dir); count != 1 {
		t.Fatalf("scratch file count = %d, want 1", count)
	}
	if err := ClearTaskScratchDirectory(dir); err != nil {
		t.Fatalf("clear scratch: %v", err)
	}
	if _, err := os.Stat(scratch); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("scratch still present: %v", err)
	}
	for _, keep := range []string{sibling, output} {
		if _, err := os.Stat(keep); err != nil {
			t.Fatalf("unexpected removal of %s: %v", keep, err)
		}
	}
}

func TestClearTaskScratchDirectoryLeavesSymlinkAlone(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "task")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := ClearTaskScratchDirectory(link); err != nil {
		t.Fatalf("clear scratch: %v", err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatalf("symlink target was removed: %v", err)
	}
}

func TestTaskScratchDirectoryOnlyAppliesToN_m3u8DLRETypes(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "task"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, downloadType := range []DownloadType{TypeM3U8, TypeMediago} {
		dir, err := TaskScratchDirectory(downloadType, root, "", "", "task", false)
		if err != nil {
			t.Fatalf("%s: %v", downloadType, err)
		}
		if dir != filepath.Join(root, "task") {
			t.Fatalf("%s: dir = %q", downloadType, dir)
		}
	}
	// BBDown writes the finished file into --work-dir, and aria2/yt-dlp keep
	// partial files next to the output; none of them owns a scratch directory.
	for _, downloadType := range []DownloadType{TypeBilibili, TypeDirect, TypeYoutube, TypeXiaohongshu} {
		dir, err := TaskScratchDirectory(downloadType, root, "", "", "task", false)
		if err != nil {
			t.Fatalf("%s: %v", downloadType, err)
		}
		if dir != "" {
			t.Fatalf("%s: dir = %q, want empty", downloadType, dir)
		}
	}
}
