package core

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// TaskScratchName is the name of the downloader scratch directory for a task.
// N_m3u8DL-RE receives the same download root for --tmp-dir and --save-dir and
// stores unfinished segments under a directory named after --save-name.
func TaskScratchName(name string) string {
	return outputBaseName(name)
}

// TaskScratchDirectory resolves the scratch directory of one task without
// creating anything. The returned path is empty when the download directory
// does not exist yet.
func TaskScratchDirectory(defaultDir, downloadDir, folder, name string, desktop bool) (string, error) {
	scratch := TaskScratchName(name)
	if scratch == "" || scratch == "." || !filepath.IsLocal(scratch) || strings.ContainsAny(scratch, `/\`) {
		return "", ErrInvalidDownloadFolder
	}
	location, err := resolveDownloadLocation(defaultDir, downloadDir, folder, desktop)
	if err != nil {
		return "", err
	}
	directory := location.directory
	if info, statErr := os.Stat(directory); statErr != nil || !info.IsDir() {
		if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
			return "", statErr
		}
		return "", nil
	}
	return filepath.Join(directory, scratch), nil
}

// TaskScratchFileCount reports how many unfinished files a previous attempt
// left behind. A non-zero count means the downloader will skip those segments
// when the task runs again.
func TaskScratchFileCount(directory string) int {
	if directory == "" {
		return 0
	}
	count := 0
	_ = filepath.WalkDir(directory, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !entry.IsDir() {
			count++
		}
		return nil
	})
	return count
}

// ClearTaskScratchDirectory removes the unfinished download scratch directory
// of one task so the next attempt starts from scratch. Only the single
// directory named after the sanitized task name is removed; completed outputs
// and other tasks in the same download directory are untouched.
func ClearTaskScratchDirectory(directory string) error {
	if directory == "" {
		return nil
	}
	info, err := os.Lstat(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		// A symlink or a stray file is not a scratch directory; leave it alone.
		return nil
	}
	return os.RemoveAll(directory)
}
