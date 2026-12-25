package library

import (
	"database/sql"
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

func (l *Library) ActiveEpisodeDownload(showTMDBID, season, episode int) (EpisodeDownload, bool, error) {
	var download EpisodeDownload
	err := l.database.QueryRow(
		`SELECT id, show_tmdb_id, season_number, episode_number, release_title, guid, quality, size_bytes, status, grabbed_at
		FROM episode_downloads
		WHERE show_tmdb_id = ? AND season_number = ? AND episode_number = ? AND status = ?`,
		showTMDBID, season, episode, DownloadStatusDownloading,
	).Scan(&download.ID, &download.ShowTMDBID, &download.SeasonNumber, &download.EpisodeNumber, &download.ReleaseTitle, &download.GUID, &download.Quality, &download.SizeBytes, &download.Status, &download.GrabbedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return EpisodeDownload{}, false, nil
	}
	if err != nil {
		return EpisodeDownload{}, false, fmt.Errorf("querying active episode download: %w", err)
	}
	return download, true, nil
}

func (l *Library) ActiveEpisodeDownloads() ([]EpisodeDownload, error) {
	rows, err := l.database.Query(
		`SELECT id, show_tmdb_id, season_number, episode_number, release_title, guid, quality, size_bytes, status, grabbed_at
		FROM episode_downloads
		WHERE status = ?
		ORDER BY grabbed_at`,
		DownloadStatusDownloading,
	)
	if err != nil {
		return nil, fmt.Errorf("querying active episode downloads: %w", err)
	}
	defer rows.Close()

	var downloads []EpisodeDownload
	for rows.Next() {
		var download EpisodeDownload
		if err := rows.Scan(&download.ID, &download.ShowTMDBID, &download.SeasonNumber, &download.EpisodeNumber, &download.ReleaseTitle, &download.GUID, &download.Quality, &download.SizeBytes, &download.Status, &download.GrabbedAt); err != nil {
			return nil, fmt.Errorf("scanning active episode download: %w", err)
		}
		downloads = append(downloads, download)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating active episode downloads: %w", err)
	}
	return downloads, nil
}

func (l *Library) UpdateEpisodeDownloadStatus(id int, status DownloadStatus) error {
	result, err := l.database.Exec(
		`UPDATE episode_downloads SET status = ? WHERE id = ?`,
		status, id,
	)
	if err != nil {
		return fmt.Errorf("updating episode download status: %w", err)
	}
	rowsChanged, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected when updating episode download status: %w", err)
	}
	if rowsChanged == 0 {
		return fmt.Errorf("updating status of episode download %d: %w", id, ErrDownloadNotFound)
	}
	return nil
}

func (l *Library) FailedEpisodeGUIDs(showTMDBID, season, episode int) ([]string, error) {
	rows, err := l.database.Query(
		`SELECT guid FROM episode_downloads
		WHERE show_tmdb_id = ? AND season_number = ? AND episode_number = ? AND status = ?`,
		showTMDBID, season, episode, DownloadStatusFailed,
	)
	if err != nil {
		return nil, fmt.Errorf("querying failed episode downloads: %w", err)
	}
	defer rows.Close()

	var guids []string
	for rows.Next() {
		var guid string
		if err := rows.Scan(&guid); err != nil {
			return nil, fmt.Errorf("scanning failed episode download GUID: %w", err)
		}
		guids = append(guids, guid)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating failed episode downloads: %w", err)
	}
	return guids, nil
}
