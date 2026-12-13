package library

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const createDownloadsTable = `
CREATE TABLE IF NOT EXISTS downloads (
id INTEGER PRIMARY KEY AUTOINCREMENT,
tmdb_id INTEGER NOT NULL,
release_title TEXT NOT NULL,
guid TEXT NOT NULL,
quality TEXT NOT NULL,
size_bytes INTEGER NOT NULL,
status TEXT NOT NULL,
grabbed_at DATETIME NOT NULL)`

const createDownloadsActiveIndex = `
CREATE UNIQUE INDEX IF NOT EXISTS downloads_one_active_per_movie ON downloads(tmdb_id)
WHERE status = 'downloading'`

type DownloadStatus string

const (
	DownloadStatusDownloading DownloadStatus = "downloading"
	DownloadStatusCompleted   DownloadStatus = "completed"
	DownloadStatusFailed      DownloadStatus = "failed"
)

type Download struct {
	ID           int
	TMDBID       int
	ReleaseTitle string
	GUID         string
	Quality      string
	SizeBytes    int64
	Status       DownloadStatus
	GrabbedAt    time.Time
}

func (l *Library) AddDownload(download Download) (Download, error) {
	download.Status = DownloadStatusDownloading
	if download.GrabbedAt.IsZero() {
		download.GrabbedAt = time.Now()
	}

	result, err := l.database.Exec(
		"INSERT INTO downloads (tmdb_id, release_title, guid, quality, size_bytes, status, grabbed_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		download.TMDBID,
		download.ReleaseTitle,
		download.GUID,
		download.Quality,
		download.SizeBytes,
		download.Status,
		download.GrabbedAt,
	)

	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return Download{}, fmt.Errorf("recording download for TMDB ID %d: %w", download.TMDBID, ErrAlreadyDownloading)
		}
		return Download{}, fmt.Errorf("recording download: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Download{}, fmt.Errorf("getting last insert ID: %w", err)
	}
	download.ID = int(id)
	return download, nil
}

func (l *Library) ActiveDownload(tmdbID int) (Download, bool, error) {
	var download Download
	err := l.database.QueryRow(
		`SELECT id, tmdb_id, release_title, guid, quality, size_bytes, status, grabbed_at
		FROM downloads
		WHERE tmdb_id = ? AND status = ?`,
		tmdbID, DownloadStatusDownloading,
	).Scan(
		&download.ID,
		&download.TMDBID,
		&download.ReleaseTitle,
		&download.GUID,
		&download.Quality,
		&download.SizeBytes,
		&download.Status,
		&download.GrabbedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Download{}, false, nil
	}
	if err != nil {
		return Download{}, false, fmt.Errorf("checking active download for TMDB ID %d: %w", tmdbID, err)
	}
	return download, true, nil
}
