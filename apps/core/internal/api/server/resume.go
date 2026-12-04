package server

import "caorushizi.cn/mediago/internal/logger"

// ResumeInterruptedDownloads re-enqueues downloads that a Core restart
// interrupted. Tasks whose private headers are gone are persisted as failed
// with the credentials_expired code so the UI can ask the user to reopen the
// source page instead of showing a task that never moves.
func (s *Server) ResumeInterruptedDownloads(localPath string, deleteSegments bool) {
	if s.downloadService == nil {
		return
	}
	resumed, blocked, err := s.downloadService.ResumeInterruptedDownloads(localPath, deleteSegments)
	if err != nil {
		logger.Warnf("Could not resume interrupted downloads: %v", err)
		return
	}
	if resumed == 0 && blocked == 0 {
		logger.Info("No interrupted downloads to resume")
		return
	}
	logger.Infof("Resumed %d interrupted download(s); %d need fresh credentials", resumed, blocked)
}
