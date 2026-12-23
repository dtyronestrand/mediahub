package library

import (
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
		var sqlitaErr *sqlite.Error
		if errors.As(err, &sqlitaErr) && sqlitaErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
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
