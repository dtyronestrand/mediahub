package library

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const createShowsTable = `
CREATE TABLE IF NOT EXISTS shows (
	tmdb_id INTEGER PRIMARY KEY,
	title TEXT NOT NULL,
	year INTEGER NOT NULL,
	added_at DATETIME NOT NULL,
	monitored BOOLEAN NOT NULL
)
`
const createEpisodesTable = `
CREATE TABLE IF NOT EXISTS episodes (
	show_tmdb_id INTEGER NOT NULL REFERENCES shows(tmdb_id) ON DELETE CASCADE,
	season_number INTEGER NOT NULL,
	episode_number INTEGER NOT NULL,
	title TEXT NOT NULL,
	air_date TEXT,
	monitored BOOLEAN NOT NULL,
	PRIMARY KEY (show_tmdb_id, season_number, episode_number)
)
`
const createShowAlternateTitlesTable = `
CREATE TABLE IF NOT EXISTS show_alternate_titles (
	show_tmdb_id INTEGER NOT NULL REFERENCES shows(tmdb_id) ON DELETE CASCADE,
	title TEXT NOT NULL,
	PRIMARY KEY (show_tmdb_id, title)
)
`
const createShowSearchTitlesTable = `
CREATE TABLE IF NOT EXISTS show_search_titles (
show_tmdb_id INTEGER NOT NULL REFERENCES shows(tmdb_id) ON DELETE CASCADE,
title TEXT NOT NULL,
PRIMARY KEY (show_tmdb_id, title)
)`

type Episode struct {
	ShowTMDBID    int
	SeasonNumber  int
	EpisodeNumber int
	Title         string
	AirDate       string
	Monitored     bool
}

type Show struct {
	TMDBID          int
	Title           string
	Year            int
	AddedOn         time.Time
	Monitored       bool
	AlternateTitles []string
	SearchTitles    []string
}

func (l *Library) AddShow(show Show, episodes []Episode) error {
	if show.AddedOn.IsZero() {
		show.AddedOn = time.Now()
	}

	transaction, err := l.database.Begin()
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	defer transaction.Rollback()

	_, err = transaction.Exec(
		"INSERT INTO shows (tmdb_id, title, year, added_at, monitored) VALUES (?, ?, ?, ?, ?)",
		show.TMDBID, show.Title, show.Year, show.AddedOn, show.Monitored,
	)
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && (sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY || sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE) {
			return fmt.Errorf("adding show with TMDB ID %d: %w", show.TMDBID, ErrShowAlreadyExists)
		}
		return fmt.Errorf("adding show: %w", err)
	}
	for _, title := range show.AlternateTitles {
		_, err = transaction.Exec(
			"INSERT OR IGNORE INTO show_alternate_titles (show_tmdb_id, title) VALUES (?, ?)",
			show.TMDBID, title,
		)
		if err != nil {
			return fmt.Errorf("adding alternate title %q of show %d: %w", title, show.TMDBID, err)
		}
	}

	for _, title := range show.SearchTitles {
		_, err = transaction.Exec(
			"INSERT OR IGNORE INTO show_search_titles (show_tmdb_id, title) VALUES (?, ?)", show.TMDBID, title,
		)
		if err != nil {
			return fmt.Errorf("adding search title %q of show %d: %w", title, show.TMDBID, err)
		}
	}

	for _, episode := range episodes {
		_, err = transaction.Exec(
			"INSERT INTO episodes (show_tmdb_id, season_number, episode_number, title, air_date, monitored) VALUES (?, ?, ?, ?, NULLIF(?, ''), ?)",
			show.TMDBID, episode.SeasonNumber, episode.EpisodeNumber, episode.Title, episode.AirDate, episode.Monitored,
		)
		if err != nil {
			return fmt.Errorf("adding S%02dE%02d of show %d: %w", episode.SeasonNumber, episode.EpisodeNumber, show.TMDBID, err)
		}
	}
	if err = transaction.Commit(); err != nil {
		return fmt.Errorf("committing show %d: %w", show.TMDBID, err)
	}
	return nil
}

func (l *Library) ListShows() ([]Show, error) {
	var rows *sql.Rows
	var err error

	rows, err = l.database.Query("SELECT tmdb_id, title, year, added_at, monitored FROM shows ORDER BY title")
	if err != nil {
		return nil, fmt.Errorf("querying shows: %w", err)
	}
	defer rows.Close()

	var shows []Show
	for rows.Next() {
		var show Show
		if err := rows.Scan(&show.TMDBID, &show.Title, &show.Year, &show.AddedOn, &show.Monitored); err != nil {
			return nil, fmt.Errorf("scanning show: %w", err)
		}
		shows = append(shows, show)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating shows: %w", err)
	}
	return shows, nil
}

func (l *Library) EpisodesFor(showTMDBID int) ([]Episode, error) {
	rows, err := l.database.Query(
		`SELECT show_tmdb_id, season_number, episode_number, title, COALESCE(air_date, ''), monitored
		FROM episodes
		WHERE show_tmdb_id = ?
		ORDER BY season_number, episode_number`,
		showTMDBID,
	)
	if err != nil {
		return nil, fmt.Errorf("querying episodes of show %d: %w", showTMDBID, err)
	}
	defer rows.Close()

	var episodes []Episode
	for rows.Next() {
		var episode Episode
		if err := rows.Scan(&episode.ShowTMDBID, &episode.SeasonNumber, &episode.EpisodeNumber, &episode.Title, &episode.AirDate, &episode.Monitored); err != nil {
			return nil, fmt.Errorf("scanning episode row: %w", err)
		}
		episodes = append(episodes, episode)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing episodes of show %d: %w", showTMDBID, err)
	}
	return episodes, nil
}

const createEpisodeFilesTable = `
CREATE TABLE IF NOT EXISTS episode_files (
show_tmdb_id INTEGER NOT NULL,
season_number INTEGER NOT NULL,
episode_number INTEGER NOT NULL,
path TEXT NOT NULL,
quality TEXT NOT NULL,
size_bytes INTEGER NOT NULL,
imported_at DATETIME NOT NULL,
PRIMARY KEY (show_tmdb_id, season_number, episode_number),
FOREIGN KEY (show_tmdb_id, season_number, episode_number) REFERENCES episodes(show_tmdb_id, season_number, episode_number) ON DELETE CASCADE
)
`
const createEpisodeDownloadsTable = `
CREATE TABLE IF NOT EXISTS episode_downloads (
id INTEGER PRIMARY KEY AUTOINCREMENT,
show_tmdb_id INTEGER NOT NULL,
season_number INTEGER NOT NULL,
episode_number INTEGER NOT NULL,
release_title TEXT NOT NULL,
guid TEXT NOT NULL,
quality TEXT NOT NULL,
size_bytes INTEGER NOT NULL,
status TEXT NOT NULL,
grabbed_at DATETIME NOT NULL,
FOREIGN KEY (show_tmdb_id, season_number, episode_number) REFERENCES episodes(show_tmdb_id, season_number, episode_number) ON DELETE CASCADE
)
`

const createEpisodeDownloadsActiveIndex = `
CREATE UNIQUE INDEX IF NOT EXISTS downloads_one_active_per_episode ON episode_downloads (show_tmdb_id, season_number, episode_number) WHERE status = 'downloading';`

type EpisodeFile struct {
	ShowTMDBID    int
	SeasonNumber  int
	EpisodeNumber int
	Path          string
	Quality       string
	SizeBytes     int64
	ImportedAt    time.Time
}

func (l *Library) SaveEpisodeFile(file EpisodeFile) error {
	if file.ImportedAt.IsZero() {
		file.ImportedAt = time.Now()
	}

	_, err := l.database.Exec(
		`INSERT INTO episode_files (show_tmdb_id, season_number, episode_number, path, quality, size_bytes, imported_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(show_tmdb_id, season_number, episode_number) DO UPDATE SET
			path = excluded.path,
			quality = excluded.quality,
			size_bytes = excluded.size_bytes,
			imported_at = excluded.imported_at`,
		file.ShowTMDBID, file.SeasonNumber, file.EpisodeNumber, file.Path, file.Quality, file.SizeBytes, file.ImportedAt)
	if err != nil {
		return fmt.Errorf("saving episode file for S%02dE%02d of show %d: %w", file.SeasonNumber, file.EpisodeNumber, file.ShowTMDBID, err)
	}
	return nil
}

type SeasonProgress struct {
	SeasonNumber int
	EpisodeCount int
	OnDisk       int
}

func (l *Library) EpisodeFileFor(showTMDBID, season, episode int) (EpisodeFile, bool, error) {
	file := EpisodeFile{ShowTMDBID: showTMDBID, SeasonNumber: season, EpisodeNumber: episode}
	err := l.database.QueryRow(
		`SELECT path, quality, size_bytes, imported_at
		FROM episode_files
		WHERE show_tmdb_id = ? AND season_number = ? AND episode_number = ?`,
		showTMDBID, season, episode,
	).Scan(&file.Path, &file.Quality, &file.SizeBytes, &file.ImportedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return EpisodeFile{}, false, nil
	}
	if err != nil {
		return EpisodeFile{}, false, fmt.Errorf("getting.file for S%02dE%02d of show %d: %w", season, episode, showTMDBID, err)
	}
	return file, true, nil
}
func (l *Library) SeasonProgressFor(showTMDBID int) ([]SeasonProgress, error) {
	rows, err := l.database.Query(`SELECT
	e.season_number,
	COUNT(*),
	COUNT(ef.path)
FROM episodes e
LEFT JOIN episode_files ef
	ON ef.show_tmdb_id = e.show_tmdb_id
	AND ef.season_number = e.season_number
	AND ef.episode_number = e.episode_number
WHERE e.show_tmdb_id = ?
GROUP BY e.season_number
ORDER BY e.season_number`, showTMDBID)
	if err != nil {
		return nil, fmt.Errorf("querying season progress for show %d: %w", showTMDBID, err)
	}
	defer rows.Close()

	var seasons []SeasonProgress
	for rows.Next() {
		var season SeasonProgress
		if err := rows.Scan(&season.SeasonNumber, &season.EpisodeCount, &season.OnDisk); err != nil {
			return nil, fmt.Errorf("scanning season progress: %w", err)
		}
		seasons = append(seasons, season)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating season progress for show %d: %w", showTMDBID, err)
	}
	return seasons, nil
}

func (s Show) EpisodeSearchQuery(season, episode int) string {
	return fmt.Sprintf("%s S%02dE%02d", searchTitle(s.Title), season, episode)
}

func (s Show) EpisodeSearchQueries(season, episode int) []string {
	queries := []string{s.EpisodeSearchQuery(season, episode)}
	for _, title := range s.SearchTitles {
		query := fmt.Sprintf("%s S%02dE%02d", searchTitle(title), season, episode)
		alreadyListed := slices.ContainsFunc(queries, func(existing string) bool {
			return strings.EqualFold(existing, query)
		})
		if !alreadyListed {
			queries = append(queries, query)
		}
	}
	return queries
}

func searchTitle(title string) string {
	title = strings.ReplaceAll(title, "&", " and ")
	cleaned := strings.Map(func(character rune) rune {
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			return character
		}
		if character == '\'' || character == '’' {
			return -1
		}
		return ' '
	}, title)
	return strings.Join(strings.Fields(cleaned), " ")
}

type EpisodeWithFile struct {
	Episode Episode
	File    *EpisodeFile
}

func (l *Library) EpisodesWithFilesFor(showTMDBID int) ([]EpisodeWithFile, error) {
	rows, err := l.database.Query(`SELECT
	e.show_tmdb_id,
	e.season_number,
	e.episode_number,
	e.title,
	COALESCE(e.air_date, ''),
	e.monitored,
	ef.path,
	ef.quality,
	ef.size_bytes,
	ef.imported_at
	FROM episodes e 
	LEFT JOIN episode_files ef 
	ON ef.show_tmdb_id = e.show_tmdb_id
	AND ef.season_number = e.season_number 
	AND ef.episode_number = e.episode_number
	WHERE e.show_tmdb_id = ?
	ORDER BY e.season_number,
	e.episode_number`, showTMDBID)
	if err != nil {
		return nil, fmt.Errorf("querying episodes with files for show %d: %w", showTMDBID, err)
	}
	defer rows.Close()

	var episodes []EpisodeWithFile
	for rows.Next() {
		var path sql.NullString
		var quality sql.NullString
		var sizeBytes sql.NullInt64
		var importedAt sql.NullTime
		var episode Episode
		if err := rows.Scan(&episode.ShowTMDBID, &episode.SeasonNumber, &episode.EpisodeNumber, &episode.Title, &episode.AirDate, &episode.Monitored, &path, &quality, &sizeBytes, &importedAt); err != nil {
			return nil, fmt.Errorf("scanning episode with file row: %w", err)
		}
		entry := EpisodeWithFile{Episode: episode}
		if path.Valid {
			entry.File = &EpisodeFile{
				ShowTMDBID:    episode.ShowTMDBID,
				SeasonNumber:  episode.SeasonNumber,
				EpisodeNumber: episode.EpisodeNumber,
				Path:          path.String,
				Quality:       quality.String,
				SizeBytes:     sizeBytes.Int64,
				ImportedAt:    importedAt.Time,
			}
		}
		episodes = append(episodes, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing episodes with files for show %d: %w", showTMDBID, err)
	}
	return episodes, nil
}

func (l *Library) showAlternateTitles(showTMDBID int) ([]string, error) {
	rows, err := l.database.Query("SELECT title FROM show_alternate_titles WHERE show_tmdb_id = ? ORDER BY title", showTMDBID)
	if err != nil {
		return nil, fmt.Errorf("querying alternate titles of show %d: %w", showTMDBID, err)
	}
	defer rows.Close()

	var titles []string
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, fmt.Errorf("scanning alternate title of show %d: %w", showTMDBID, err)
		}
		titles = append(titles, title)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating alternate titles of show %d: %w", showTMDBID, err)
	}
	return titles, nil
}
func (l *Library) SetShowAlternateTitles(showTMDBID int, titles []string) error {
	transaction, err := l.database.Begin()
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	defer transaction.Rollback()

	if _, err := transaction.Exec("DELETE FROM show_alternate_titles WHERE show_tmdb_id = ?", showTMDBID); err != nil {
		return fmt.Errorf("clearing alternate titles of show %d: %w", showTMDBID, err)
	}
	for _, title := range titles {
		_, err := transaction.Exec(
			"INSERT OR IGNORE INTO show_alternate_titles (show_tmdb_id, title) VALUES (?, ?)",
			showTMDBID, title,
		)
		if err != nil {
			return fmt.Errorf("adding alternate title %q of show %d: %w", title, showTMDBID, err)
		}
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("committing alternate titles of show %d: %w", showTMDBID, err)
	}
	return nil
}

func (l *Library) showSearchTitles(showTMDBID int) ([]string, error) {
	rows, err := l.database.Query("SELECT title FROM show_search_titles WHERE show_tmdb_id = ? ORDER BY title", showTMDBID)
	if err != nil {
		return nil, fmt.Errorf("querying search titles of show %d: %w", showTMDBID, err)
	}
	defer rows.Close()

	var titles []string
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, fmt.Errorf("scanning search title of show %d: %w", showTMDBID, err)
		}
		titles = append(titles, title)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating search titles of show %d: %w", showTMDBID, err)
	}
	return titles, nil
}

func (l *Library) SetShowSearchTitles(showTMDBID int, titles []string) error {
	transaction, err := l.database.Begin()
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	defer transaction.Rollback()

	if _, err := transaction.Exec("DELETE FROM show_search_titles WHERE show_tmdb_id = ?", showTMDBID); err != nil {
		return fmt.Errorf("clearing search titles of show %d: %w", showTMDBID, err)
	}
	for _, title := range titles {
		_, err := transaction.Exec(
			"INSERT OR IGNORE INTO show_search_titles (show_tmdb_id, title) VALUES (?, ?)",
			showTMDBID, title,
		)
		if err != nil {
			return fmt.Errorf("adding search title %q of show %d: %w", title, showTMDBID, err)
		}
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("committing search titles of show %d: %w", showTMDBID, err)
	}
	return nil
}
