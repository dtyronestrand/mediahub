package library

import (
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type EpisodeDownload struct {
	ID            int
	ShowTMDBID    int
	SeasonNumber  int
	EpisodeNumber int
	ReleaseTitle  string
	GUID          string
	Quality       string
	SizeBytes     int64
	Status        DownloadStatus
	GrabbedAt     time.Time
}

func (l *Library) AddEpisodeDownload(download EpisodeDownload) (EpisodeDownload, error) {
	download.Status = DownloadStatusDownloading
	if download.GrabbedAt.IsZero() {
		download.GrabbedAt = time.Now()
	}

	result, err := l.database.Exec(
		`INSERT INTO episode_downloads (show_tmdb_id, season_number, episode_number, release_title, guid, quality, size_bytes, status, grabbed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		download.ShowTMDBID,
		download.SeasonNumber,
		download.EpisodeNumber,
		download.ReleaseTitle,
		download.GUID,
		download.Quality,
		download.SizeBytes,
		download.Status,
		download.GrabbedAt)
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return EpisodeDownload{}, fmt.Errorf("recording download for S%02dE%02d of show %d: %w", download.SeasonNumber, download.EpisodeNumber, download.ShowTMDBID, ErrEpisodeAlreadyDownloading)
		}
		return EpisodeDownload{}, fmt.Errorf("recording download: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return EpisodeDownload{}, fmt.Errorf("getting last insert ID: %w", err)
	}
	download.ID = int(id)
	return download, nil
}
