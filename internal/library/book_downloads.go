package library

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const createBookDownloadsTable = `
CREATE TABLE IF NOT EXISTS book_downloads (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	book_hardcover_id INTEGER NOT NULL REFERENCES books(hardcover_id) ON DELETE CASCADE,
	release_title TEXT NOT NULL,
	guid TEXT NOT NULL,
	size_bytes INTEGER NOT NULL,
	status TEXT NOT NULL,
	grabbed_at DATETIME NOT NULL
)
`
const createBookDownloadsActiveIndex = `
CREATE UNIQUE INDEX IF NOT EXISTS downloads_one_active_per_book ON book_downloads
(book_hardcover_id) WHERE status = 'downloading'`

type BookDownload struct {
	ID              int
	BookHardcoverID int
	ReleaseTitle    string
	GUID            string
	SizeBytes       int64
	Status          DownloadStatus
	GrabbedAt       time.Time
}

func (l *Library) AddBookDownload(download BookDownload) (BookDownload, error) {
	download.Status = DownloadStatusDownloading
	if download.GrabbedAt.IsZero() {
		download.GrabbedAt = time.Now()
	}

	result, err := l.database.Exec(
		"INSERT INTO book_downloads (book_hardcover_id, release_title, guid, size_bytes, status, grabbed_at) VALUES (?, ?, ?, ?, ?, ?)",
		download.BookHardcoverID, download.ReleaseTitle, download.GUID, download.SizeBytes, download.Status, download.GrabbedAt,
	)
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return BookDownload{}, fmt.Errorf("recording download for book %d: %w", download.BookHardcoverID, ErrBookAlreadyDownloading)
		}
		return BookDownload{}, fmt.Errorf("recording book download: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return BookDownload{}, fmt.Errorf("getting last insert ID: %w", err)
	}
	download.ID = int(id)
	return download, nil
}

const selectBookDownloadColumns = `
SELECT id, book_hardcover_id, release_title, guid, size_bytes, status, grabbed_at
FROM book_downloads`

func scanBookDownload(row interface{ Scan(...any) error }) (BookDownload, error) {
	var download BookDownload
	err := row.Scan(
		&download.ID,
		&download.BookHardcoverID,
		&download.ReleaseTitle,
		&download.GUID,
		&download.SizeBytes,
		&download.Status,
		&download.GrabbedAt)
	return download, err
}

func (l *Library) ActiveBookDownload(hardcoverID int) (BookDownload, bool, error) {
	row := l.database.QueryRow(
		selectBookDownloadColumns+" WHERE book_hardcover_id = ? AND status = ?",
		hardcoverID, DownloadStatusDownloading,
	)
	download, err := scanBookDownload(row)
	if errors.Is(err, sql.ErrNoRows) {
		return BookDownload{}, false, nil
	}
	if err != nil {
		return BookDownload{}, false, fmt.Errorf("querying active download for book %d: %w", hardcoverID, err)
	}
	return download, true, nil
}

func (l *Library) ActiveBookDownloads() ([]BookDownload, error) {
	rows, err := l.database.Query(
		selectBookDownloadColumns+" WHERE status = ? ORDER BY grabbed_at",
		DownloadStatusDownloading,
	)
	if err != nil {
		return nil, fmt.Errorf("querying active book downloads: %w", err)
	}
	defer rows.Close()

	var downloads []BookDownload
	for rows.Next() {
		download, err := scanBookDownload(rows)
		if err != nil {

			return nil, fmt.Errorf("scanning active book download: %w", err)

		}
		downloads = append(downloads, download)

	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating active book downloads: %w", err)
	}
	return downloads, nil
}

func (l *Library) UpdateBookDownloadStatus(id int, status DownloadStatus) error {
	result, err := l.database.Exec(
		`UPDATE book_downloads SET status = ? WHERE id = ?`,
		status, id,
	)
	if err != nil {
		return fmt.Errorf("updating book download status: %w", err)
	}
	rowsChanged, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected when updating book download status: %w", err)
	}
	if rowsChanged == 0 {
		return fmt.Errorf("updating status of book download %d: %w", id, ErrDownloadNotFound)
	}
	return nil
}

func (l *Library) FailedBookGUIDs(hardcoverID int) ([]string, error) {
	rows, err := l.database.Query(
		`SELECT guid
		FROM book_downloads
		WHERE book_hardcover_id = ? AND status = ?`,
		hardcoverID, DownloadStatusFailed,
	)
	if err != nil {
		return nil, fmt.Errorf("querying failed book downloads: %w", err)
	}
	defer rows.Close()

	var guids []string
	for rows.Next() {
		var guid string
		if err := rows.Scan(&guid); err != nil {
			return nil, fmt.Errorf("scanning failed book download: %w", err)
		}
		guids = append(guids, guid)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating failed book downloads: %w", err)
	}
	return guids, nil
}
