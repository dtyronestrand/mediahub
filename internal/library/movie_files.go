package library

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const CreateMovieFilesTable = `
CREATE TABLE IF NOT EXISTS movie_files (
tmdb_id INTEGER PRIMARY KEY,
path TEXT NOT NULL,
quality TEXT NOT NULL,
size_bytes INTEGER NOT NULL,
imported_at DATETIME NOT NULL)`

type MovieFile struct {
	TMDBID     int
	Path       string
	Quality    string
	SizeBytes  int64
	ImportedAt time.Time
}

func (l *Library) SaveMovieFile(file MovieFile) error {
	if file.ImportedAt.IsZero() {
		file.ImportedAt = time.Now()
	}
	_, err := l.database.Exec(
		`INSERT INTO movie_files (tmdb_id, path, quality, size_bytes, imported_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(tmdb_id) DO UPDATE SET
		path=excluded.path,
		quality=excluded.quality,
		size_bytes=excluded.size_bytes,
		imported_at=excluded.imported_at`,
		file.TMDBID,
		file.Path,
		file.Quality,
		file.SizeBytes,
		file.ImportedAt,
	)
	if err != nil {
		return fmt.Errorf("saving file for movie %d: %w", file.TMDBID, err)
	}
	return nil
}

func (l *Library) MovieFileFor(tmdbID int) (MovieFile, bool, error) {
	var file MovieFile
	err := l.database.QueryRow(
		`SELECT tmdb_id, path, quality, size_bytes, imported_at FROM movie_files WHERE tmdb_id = ?`,
		tmdbID,
	).Scan(
		&file.TMDBID,
		&file.Path,
		&file.Quality,
		&file.SizeBytes,
		&file.ImportedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return MovieFile{}, false, nil
	}
	if err != nil {
		return MovieFile{}, false, fmt.Errorf("getting file for movie %d: %w", tmdbID, err)
	}
	return file, true, nil
}
