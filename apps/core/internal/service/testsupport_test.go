package service

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"caorushizi.cn/mediago/internal/core"
	"caorushizi.cn/mediago/internal/db"
	"caorushizi.cn/mediago/internal/db/repo"
	"caorushizi.cn/mediago/internal/logger"
)

func TestMain(m *testing.M) {
	cfg := logger.DefaultConfig()
	cfg.LogDir = filepath.Join(os.TempDir(), "mediago-service-tests")
	cfg.Level = "error"
	cfg.Console = false
	if err := logger.Init(cfg); err != nil {
		panic(err)
	}
	code := m.Run()
	logger.Sync()
	os.Exit(code)
}

type testDownloadConfig struct {
	localDir string
}

func (c testDownloadConfig) GetLocalDir() string     { return c.localDir }
func (c testDownloadConfig) GetDeleteSegments() bool { return true }
func (c testDownloadConfig) GetProxy() string        { return "" }
func (c testDownloadConfig) GetUseProxy() bool       { return false }
func (c testDownloadConfig) IsDesktop() bool         { return false }

// blockingDownloader keeps tasks active until the test releases them so queue
// membership can be observed the way it is during a real download.
type blockingDownloader struct {
	config testDownloadConfig
	params chan core.DownloadParams
	hold   chan struct{}
	once   sync.Once
}

func newBlockingDownloader(dir string) *blockingDownloader {
	return &blockingDownloader{
		config: testDownloadConfig{localDir: dir},
		params: make(chan core.DownloadParams, 32),
		hold:   make(chan struct{}),
	}
}

func (d *blockingDownloader) Download(ctx context.Context, p core.DownloadParams, cb core.Callbacks) (core.DownloadResult, error) {
	select {
	case d.params <- p:
	default:
	}
	select {
	case <-ctx.Done():
		return core.DownloadResult{}, ctx.Err()
	case <-d.hold:
		path := filepath.Join(d.config.localDir, p.Name+".mp4")
		return core.DownloadResult{PrimaryPath: path, ArtifactPaths: []string{path}}, nil
	}
}

func (d *blockingDownloader) Config() interface{} { return d.config }

func (d *blockingDownloader) release() { d.once.Do(func() { close(d.hold) }) }

func newTestService(t *testing.T) (*DownloadTaskService, *repo.VideoRepository, *blockingDownloader) {
	t.Helper()
	dir := t.TempDir()
	database, err := db.New(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	videoRepo := repo.NewVideoRepository(database)
	downloader := newBlockingDownloader(dir)
	queue := core.NewTaskQueue(downloader, 4)
	t.Cleanup(downloader.release)
	return NewDownloadTaskService(videoRepo, queue, nil), videoRepo, downloader
}

func createVideo(t *testing.T, videoRepo *repo.VideoRepository, name, status string, requiresHeaders bool) *db.Video {
	t.Helper()
	return createTypedVideo(t, videoRepo, name, "m3u8", status, requiresHeaders)
}

func createTypedVideo(t *testing.T, videoRepo *repo.VideoRepository, name, downloadType, status string, requiresHeaders bool) *db.Video {
	t.Helper()
	video, err := videoRepo.Create(&db.Video{
		Name:                   name,
		Type:                   downloadType,
		URL:                    "https://example.test/" + name + ".m3u8",
		Status:                 status,
		RequiresRuntimeHeaders: requiresHeaders,
	})
	if err != nil {
		t.Fatalf("create video: %v", err)
	}
	return video
}
