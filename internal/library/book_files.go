package library

import (
	"fmt"
	"time"
)

const createBookFilesTable = `
CREATE TABLE IF NOT EXISTS book_files (
book_hardcover_id INTEGER PRIMARY KEY REFERENCES books(hardcover_id) ON DELETE CASCADE,
path TEXT NOT NULL,
format TEXT NOT NULL,
size_bytes INTEGER NOT NULL,
imported_at DATETIME NOT NULL
)
`

type BookFile struct {
	BookHardcoverID int
	Path            string
	Format          string
	SizeBytes       int64
	ImportedAt      time.Time
}

func (l *Library) SaveBookFile(file BookFile) error {
	if file.ImportedAt.IsZero() {
		file.ImportedAt = time.Now()
	}

	_, err := l.database.Exec(
		`INSERT INTO book_files (book_hardcover_id, path, format, size_bytes, imported_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(book_hardcover_id) DO UPDATE SET
			path = excluded.path,
			format = excluded.format,
			size_bytes = excluded.size_bytes,
			imported_at = excluded.imported_at`,
		file.BookHardcoverID, file.Path, file.Format, file.SizeBytes, file.ImportedAt,
	)
	if err != nil {
		return fmt.Errorf("saving file for book %d: %w", file.BookHardcoverID, err)
	}
	return nil
}

func (l *Library) BookFiles() (map[int]BookFile, error) {
	rows, err := l.database.Query("SELECT book_hardcover_id, path, format, size_bytes, imported_at FROM book_files")
	if err != nil {
		return nil, fmt.Errorf("querying book files: %w", err)
	}
	defer rows.Close()

	files := make(map[int]BookFile)
	for rows.Next() {
		var file BookFile
		if err := rows.Scan(&file.BookHardcoverID, &file.Path, &file.Format, &file.SizeBytes, &file.ImportedAt); err != nil {
			return nil, fmt.Errorf("scanning book file: %w", err)
		}
		files[file.BookHardcoverID] = file
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating book files: %w", err)
	}
	return files, nil
}
