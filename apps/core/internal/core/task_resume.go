package core

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// TaskScratchSupported reports whether a download type keeps unfinished work
// in a per-task directory under the download root. Only the N_m3u8DL-RE types
// do: both --tmp-dir and --save-dir point at the download root and segments
// live in <root>/<save-name>/ (see schema.DefaultSchemas).
//
// bilibili writes its output through BBDown --work-dir, and aria2/yt-dlp keep
// partial files next to the output file, so their directories contain
// completed media and must never be treated as scratch space.
func TaskScratchSupported(downloadType DownloadType) bool {
	switch downloadType {
	case TypeM3U8, TypeMediago:
		return true
	default:
		return false
	}
}

// TaskScratchName is the name of the downloader scratch directory for a task.
// N_m3u8DL-RE receives the same download root for --tmp-dir and --save-dir and
// stores unfinished segments under a directory named after --save-name.
func TaskScratchName(name string) string {
	return outputBaseName(name)
}

// TaskScratchDirectory resolves the scratch directory of one task without
// creating anything. The returned path is empty when the download type does
// not use a scratch directory or the download directory does not exist yet.
func TaskScratchDirectory(downloadType DownloadType, defaultDir, downloadDir, folder, name string, desktop bool) (string, error) {
	if !TaskScratchSupported(downloadType) {
		return "", nil
	}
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
// of one task so the next attempt starts from scratch. Callers must only pass
// directories resolved for a type where TaskScratchSupported is true; the
// directory is then exclusively the downloader's temporary segment store.
// Other tasks and completed outputs in the download root are untouched.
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
