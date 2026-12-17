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

type MovieWithFile struct {
	Movie Movie
	File  *MovieFile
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

func (l *Library) ListWithFiles() ([]MovieWithFile, error) {
	rows, err := l.database.Query(`
		SELECT
			movies.tmdb_id, movies.title, movies.year, movies.added_at, movies.monitored,
			movie_files.path, movie_files.quality, movie_files.size_bytes, movie_files.imported_at
		FROM movies
		LEFT JOIN movie_files USING (tmdb_id)
		ORDER BY movies.title`,
	)
	if err != nil {
		return nil, fmt.Errorf("querying movies with files: %w", err)
	}
	defer rows.Close()

	var movies []MovieWithFile
	for rows.Next() {
		var movie Movie
		var path sql.NullString
		var quality sql.NullString
		var sizeBytes sql.NullInt64
		var importedAt sql.NullTime

		if err := rows.Scan(
			&movie.TMDBID,
			&movie.Title,
			&movie.Year,
			&movie.AddedOn,
			&movie.Monitored,
			&path,
			&quality,
			&sizeBytes,
			&importedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning movie with file row: %w", err)
		}

		entry := MovieWithFile{Movie: movie}
		if path.Valid {
			entry.File = &MovieFile{
				TMDBID:     movie.TMDBID,
				Path:       path.String,
				Quality:    quality.String,
				SizeBytes:  sizeBytes.Int64,
				ImportedAt: importedAt.Time,
			}
		}
		movies = append(movies, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing movies with files: %w", err)
	}
	return movies, nil
}
