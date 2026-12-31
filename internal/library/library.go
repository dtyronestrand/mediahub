package library

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var (
	ErrMovieNotFound             = errors.New("movie not found")
	ErrAlreadyExists             = errors.New("movie already exists")
	ErrAlreadyDownloading        = errors.New("movie is already downloading")
	ErrDownloadNotFound          = errors.New("download not found")
	ErrShowAlreadyExists         = errors.New("show already exists")
	ErrShowNotFound              = errors.New("show not found")
	ErrEpisodeAlreadyDownloading = errors.New("episode is already downloading")
	ErrBookAlreadyExists         = errors.New("book already exists")
	ErrBookNotFound              = errors.New("book not found")
	ErrBookAlreadyDownloading    = errors.New("book is already downloading")
)

type Library struct {
	database *sql.DB
}
type Movie struct {
	TMDBID    int
	Title     string
	Year      int
	AddedOn   time.Time
	Monitored bool
}

const createMoviesTable = `
CREATE TABLE IF NOT EXISTS movies (
	tmdb_id INTEGER PRIMARY KEY,
	title TEXT NOT NULL,
	year INTEGER NOT NULL,
	added_at DATETIME NOT NULL,
	monitored BOOLEAN NOT NULL
)
`

func Open(filePath string) (*Library, error) {
	var database *sql.DB
	var err error

	database, err = sql.Open("sqlite", filePath+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("opening database %q: %w", filePath, err)
	}

	if err = database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("connecting to database %q: %w", filePath, err)
	}

	if _, err = database.Exec(createMoviesTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating movies table: %w", err)
	}

	if _, err = database.Exec(createDownloadsTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating downloads table: %w", err)
	}

	if _, err = database.Exec(createDownloadsActiveIndex); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating downloads active index: %w", err)
	}

	if _, err = database.Exec(CreateMovieFilesTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating movie_files table: %w", err)
	}

	if _, err = database.Exec(createShowsTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating shows table: %w", err)
	}
	if _, err = database.Exec(createShowAlternateTitlesTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating show_alternate_titles table: %w", err)
	}
	if _, err = database.Exec(createShowSearchTitlesTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating show_search_titles_table: %w", err)
	}
	if _, err = database.Exec(createEpisodesTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating episodes table: %w", err)
	}
	if _, err = database.Exec(createEpisodeDownloadsTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating episode_downloads table: %w", err)
	}
	if _, err = database.Exec(createEpisodeDownloadsActiveIndex); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating episode_downloads active index: %w", err)
	}
	if _, err = database.Exec(createEpisodeFilesTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating episode_files table: %w", err)
	}
	if _, err = database.Exec(createBooksTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating books table: %w", err)
	}
	if _, err = database.Exec(createBookAuthorsTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating book_authors table: %w", err)
	}
	if _, err = database.Exec(createBookDownloadsTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating book_downloads table: %w", err)
	}
	if _, err = database.Exec(createBookDownloadsActiveIndex); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating book_downloads active index: %w", err)
	}
	if _, err = database.Exec(createBookFilesTable); err != nil {
		database.Close()
		return nil, fmt.Errorf("creating book_files table: %w", err)
	}
	return &Library{database: database}, nil
}
func (l *Library) Get(tmdbID int) (Movie, error) {
	var movie Movie
	err := l.database.QueryRow(
		"SELECT tmdb_id, title, year, added_at, monitored FROM movies WHERE tmdb_id = ?",
		tmdbID,
	).Scan(&movie.TMDBID, &movie.Title, &movie.Year, &movie.AddedOn, &movie.Monitored)
	if errors.Is(err, sql.ErrNoRows) {
		return Movie{}, fmt.Errorf("movie %d: %w", tmdbID, ErrMovieNotFound)
	}
	if err != nil {
		return Movie{}, fmt.Errorf("getting movie %d: %w", tmdbID, err)
	}
	return movie, nil
}
func (l *Library) Add(movie Movie) error {
	if movie.AddedOn.IsZero() {
		movie.AddedOn = time.Now()
	}
	_, err := l.database.Exec(
		"INSERT INTO movies (tmdb_id, title, year, added_at, monitored) VALUES (?, ?, ?, ?, ?)",
		movie.TMDBID, movie.Title, movie.Year, movie.AddedOn, movie.Monitored,
	)
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && (sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY || sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE) {
			return fmt.Errorf("adding movie with TMDB ID %d: %w", movie.TMDBID, ErrAlreadyExists)
		}
		return fmt.Errorf("adding movie: %w", err)
	}
	return nil
}

func (l *Library) List() ([]Movie, error) {
	var rows *sql.Rows
	var err error

	rows, err = l.database.Query("SELECT tmdb_id, title, year, added_at, monitored FROM movies ORDER BY title")
	if err != nil {
		return nil, fmt.Errorf("querying movies: %w", err)
	}
	defer rows.Close()

	var movies []Movie
	for rows.Next() {
		var movie Movie
		if err := rows.Scan(&movie.TMDBID, &movie.Title, &movie.Year, &movie.AddedOn, &movie.Monitored); err != nil {
			return nil, fmt.Errorf("scanning movie row: %w", err)
		}
		movies = append(movies, movie)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing movies: %w", err)
	}
	return movies, nil
}
func (l *Library) Remove(tmdbID int) error {
	transaction, err := l.database.Begin()
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	defer transaction.Rollback()

	result, err := transaction.Exec("DELETE FROM movies WHERE tmdb_id = ?", tmdbID)
	if err != nil {
		return fmt.Errorf("removing movie with TMDB ID %d: %w", tmdbID, err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking affected rows for TMDB ID %d: %w", tmdbID, err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("removing movie with TMDB ID %d: %w", tmdbID, ErrMovieNotFound)
	}
	if _, err := transaction.Exec("DELETE FROM movie_files WHERE tmdb_id = ?", tmdbID); err != nil {
		return fmt.Errorf("removing movie file for TMDB ID %d: %w", tmdbID, err)
	}
	if _, err := transaction.Exec("DELETE FROM downloads WHERE tmdb_id = ?", tmdbID); err != nil {
		return fmt.Errorf("removing downloads for TMDB ID %d: %w", tmdbID, err)
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("committing removal of TMDB ID %d: %w", tmdbID, err)
	}
	return nil
}
func (l *Library) Close() error {
	return l.database.Close()
}

func (m Movie) SearchQuery() string {
	if m.Year != 0 {
		return fmt.Sprintf("%s %d", m.Title, m.Year)
	}
	return m.Title
}

func (l *Library) GetShow(tmdbID int) (Show, error) {
	var show Show
	err := l.database.QueryRow(
		"SELECT tmdb_id, title, year, added_at, monitored FROM shows WHERE tmdb_id = ?", tmdbID).Scan(
		&show.TMDBID, &show.Title, &show.Year, &show.AddedOn, &show.Monitored)
	if errors.Is(err, sql.ErrNoRows) {
		return Show{}, fmt.Errorf("show %d: %w", tmdbID, ErrShowNotFound)
	}
	if err != nil {
		return Show{}, fmt.Errorf("getting show %d: %w", tmdbID, err)
	}
	show.AlternateTitles, err = l.showAlternateTitles(tmdbID)
	if err != nil {
		return Show{}, err
	}
	show.SearchTitles, err = l.showSearchTitles(tmdbID)
	if err != nil {
		return Show{}, err
	}
	return show, nil
}
