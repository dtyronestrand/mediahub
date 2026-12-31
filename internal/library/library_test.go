package library

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func openTestLibrary(t *testing.T) *Library {
	t.Helper()
	library, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := library.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	return library
}

func TestAddAndList(t *testing.T) {
	library := openTestLibrary(t)

	want := Movie{
		TMDBID:    27205,
		Title:     "Inception",
		Year:      2010,
		AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
		Monitored: true,
	}

	if err := library.Add(want); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	movies, err := library.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(movies) != 1 {
		t.Fatalf("len(List()) = %d, want 1", len(movies))
	}

	got := movies[0]
	if got.TMDBID != want.TMDBID {
		t.Errorf("TMDBID = %d, want %d", got.TMDBID, want.TMDBID)
	}
	if got.Title != want.Title {
		t.Errorf("Title = %q, want %q", got.Title, want.Title)
	}
	if got.Year != want.Year {
		t.Errorf("Year = %d, want %d", got.Year, want.Year)
	}
	if !got.AddedOn.Equal(want.AddedOn) {
		t.Errorf("AddedOn = %v, want %v", got.AddedOn, want.AddedOn)
	}
	if got.Monitored != want.Monitored {
		t.Errorf("Monitored = %v, want %v", got.Monitored, want.Monitored)
	}
}

func TestListSortedByTitle(t *testing.T) {
	library := openTestLibrary(t)

	added := time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)
	first := Movie{
		TMDBID:    100,
		Title:     "The Matrix",
		Year:      1999,
		AddedOn:   added,
		Monitored: true,
	}
	second := Movie{
		TMDBID:    200,
		Title:     "Arrival",
		Year:      2016,
		AddedOn:   added,
		Monitored: false,
	}

	if err := library.Add(first); err != nil {
		t.Fatalf("Add(first) error = %v", err)
	}
	if err := library.Add(second); err != nil {
		t.Fatalf("Add(second) error = %v", err)
	}

	movies, err := library.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(movies) != 2 {
		t.Fatalf("len(List()) = %d, want 2", len(movies))
	}
	if movies[0].Title != "Arrival" || movies[1].Title != "The Matrix" {
		t.Errorf("List() titles = [%q, %q], want [%q, %q]", movies[0].Title, movies[1].Title, "Arrival", "The Matrix")
	}
}

func TestAddDuplicateTMDBID(t *testing.T) {
	library := openTestLibrary(t)

	movie := Movie{
		TMDBID:    27205,
		Title:     "Inception",
		Year:      2010,
		AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
		Monitored: true,
	}

	if err := library.Add(movie); err != nil {
		t.Fatalf("first Add() error = %v", err)
	}
	err := library.Add(movie)
	if !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("second Add() with duplicate TMDB ID error = %v, want %v", err, ErrAlreadyExists)
	}
}

func TestRemove(t *testing.T) {
	library := openTestLibrary(t)

	added := time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)
	movie1 := Movie{
		TMDBID:    27205,
		Title:     "Inception",
		Year:      2010,
		AddedOn:   added,
		Monitored: true,
	}
	movie2 := Movie{
		TMDBID:    603,
		Title:     "The Matrix",
		Year:      1999,
		AddedOn:   added,
		Monitored: true,
	}

	if err := library.Add(movie1); err != nil {
		t.Fatalf("Add(movie1) error = %v", err)
	}
	if err := library.Add(movie2); err != nil {
		t.Fatalf("Add(movie2) error = %v", err)
	}

	if err := library.Remove(movie1.TMDBID); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	movies, err := library.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(movies) != 1 {
		t.Fatalf("len(List()) = %d, want 1", len(movies))
	}
	if movies[0].TMDBID != movie2.TMDBID {
		t.Errorf("remaining movie TMDBID = %d, want %d", movies[0].TMDBID, movie2.TMDBID)
	}
}

func TestListEmpty(t *testing.T) {
	library := openTestLibrary(t)

	movies, err := library.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(movies) != 0 {
		t.Errorf("len(List()) = %d, want 0", len(movies))
	}
}

func TestRemoveNonexistent(t *testing.T) {
	library := openTestLibrary(t)

	movie := Movie{
		TMDBID:    27205,
		Title:     "Inception",
		Year:      2010,
		AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
		Monitored: true,
	}
	if err := library.Add(movie); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	err := library.Remove(99999)
	if !errors.Is(err, ErrMovieNotFound) {
		t.Fatalf("Remove(99999) error = %v, want %v", err, ErrMovieNotFound)
	}

	movies, err := library.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(movies) != 1 {
		t.Fatalf("len(List()) = %d, want 1", len(movies))
	}
	if movies[0].TMDBID != movie.TMDBID {
		t.Errorf("remaining movie TMDBID = %d, want %d", movies[0].TMDBID, movie.TMDBID)
	}
}

func TestGet(t *testing.T) {
	library := openTestLibrary(t)

	want := Movie{
		TMDBID:    27205,
		Title:     "Inception",
		Year:      2010,
		AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
		Monitored: true,
	}

	if err := library.Add(want); err != nil {
		t.Fatalf("Add() error = %v", err)
	}

	got, err := library.Get(want.TMDBID)
	if err != nil {
		t.Fatalf("Get(%d) error = %v", want.TMDBID, err)
	}
	if got.TMDBID != want.TMDBID {
		t.Errorf("TMDBID = %d, want %d", got.TMDBID, want.TMDBID)
	}
	if got.Title != want.Title {
		t.Errorf("Title = %q, want %q", got.Title, want.Title)
	}
	if got.Year != want.Year {
		t.Errorf("Year = %d, want %d", got.Year, want.Year)
	}
	if !got.AddedOn.Equal(want.AddedOn) {
		t.Errorf("AddedOn = %v, want %v", got.AddedOn, want.AddedOn)
	}
	if got.Monitored != want.Monitored {
		t.Errorf("Monitored = %v, want %v", got.Monitored, want.Monitored)
	}
}

func TestGetNonexistent(t *testing.T) {
	library := openTestLibrary(t)

	_, err := library.Get(99999)
	if !errors.Is(err, ErrMovieNotFound) {
		t.Fatalf("Get(99999) error = %v, want %v", err, ErrMovieNotFound)
	}
}

func TestSearchQuery(t *testing.T) {
	tests := []struct {
		name  string
		movie Movie
		want  string
	}{
		{
			name:  "with year",
			movie: Movie{Title: "Dune", Year: 1984},
			want:  "Dune 1984",
		},
		{
			name:  "without year",
			movie: Movie{Title: "Dune", Year: 0},
			want:  "Dune",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.movie.SearchQuery(); got != tt.want {
				t.Errorf("SearchQuery() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestForeignKeysEnabled(t *testing.T) {
	lib := openTestLibrary(t)
	var enabled int
	err := lib.database.QueryRow("PRAGMA foreign_keys").Scan(&enabled)
	if err != nil {
		t.Fatalf("reading PRAGMA foreign_keys: %v", err)
	}
	if enabled != 1 {
		t.Errorf("PRAGMA foreign_keys = %d, want 1", enabled)
	}

	var journalMode string
	if err := lib.database.QueryRow("PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatalf("reading PRAGMA journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Errorf("PRAGMA journal_mode = %q, want %q", journalMode, "wal")
	}

	var busyTimeout int
	if err := lib.database.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
		t.Fatalf("reading PRAGMA busy_timeout: %v", err)
	}
	if busyTimeout != 5000 {
		t.Errorf("PRAGMA busy_timeout = %d, want 5000", busyTimeout)
	}
}

func TestRemoveCleansUpMovieFilesAndDownloads(t *testing.T) {
	lib := openTestLibrary(t)
	movie := Movie{
		TMDBID:    841,
		Title:     "Dune",
		Year:      1984,
		AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
		Monitored: true,
	}
	if err := lib.Add(movie); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if err := lib.SaveMovieFile(sampleMovieFile(841)); err != nil {
		t.Fatalf("SaveMovieFile() error = %v", err)
	}
	if _, err := lib.AddDownload(sampleDownload(841)); err != nil {
		t.Fatalf("AddDownload() error = %v", err)
	}

	if err := lib.Remove(841); err != nil {
		t.Fatalf("Remove(841) error = %v", err)
	}

	if _, found, err := lib.MovieFileFor(841); err != nil || found {
		t.Errorf("MovieFileFor(841) = found:%v, err:%v; want not found", found, err)
	}
	if _, found, err := lib.ActiveDownload(841); err != nil || found {
		t.Errorf("ActiveDownload(841) = found:%v, err:%v; want not found", found, err)
	}
}

func TestGetShow(t *testing.T) {
	lib := openTestLibrary(t)
	addedOn := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	want := Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, AddedOn: addedOn, Monitored: true}
	if err := lib.AddShow(want, nil); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}

	t.Run("show in library", func(t *testing.T) {
		got, err := lib.GetShow(1396)
		if err != nil {
			t.Fatalf("GetShow(1396) error = %v", err)
		}
		if got.TMDBID != want.TMDBID || got.Title != want.Title || got.Year != want.Year ||
			!got.AddedOn.Equal(want.AddedOn) || got.Monitored != want.Monitored {
			t.Errorf("GetShow(1396) = %+v, want %+v", got, want)
		}
	})

	t.Run("show not in library", func(t *testing.T) {
		_, err := lib.GetShow(99999)
		if !errors.Is(err, ErrShowNotFound) {
			t.Fatalf("GetShow(99999) error = %v, want %v", err, ErrShowNotFound)
		}
	})
}
