package library

import (
	"testing"
	"time"
)

func sampleMovieFile(tmdbID int) MovieFile {
	return MovieFile{
		TMDBID:     tmdbID,
		Path:       "/movies/Dune (1984)/Dune (1984) Bluray-1080p.mkv",
		Quality:    "Bluray-1080p",
		SizeBytes:  1_800_000_000,
		ImportedAt: time.Date(2026, 12, 15, 16, 10, 0, 0, time.UTC),
	}
}

func TestMovieFileForNone(t *testing.T) {
	lib := openTestLibrary(t)

	_, found, err := lib.MovieFileFor(841)
	if err != nil {
		t.Fatalf("MovieFileFor() error = %v", err)
	}
	if found {
		t.Errorf("found a movie file, want none")
	}
}

func TestSaveMovieFileThenMovieFileFor(t *testing.T) {
	lib := openTestLibrary(t)
	saved := sampleMovieFile(841)

	if err := lib.SaveMovieFile(saved); err != nil {
		t.Fatalf("SaveMovieFile() error = %v", err)
	}

	got, found, err := lib.MovieFileFor(841)
	if err != nil {
		t.Fatalf("MovieFileFor() error = %v", err)
	}
	if !found {
		t.Fatalf("MovieFileFor() found nothing, want the saved file")
	}
	if got != saved {
		t.Errorf("MovieFileFor() = %+v, want %+v", got, saved)
	}
}

func TestSaveMovieFileReplacesOldFile(t *testing.T) {
	lib := openTestLibrary(t)
	if err := lib.SaveMovieFile(sampleMovieFile(841)); err != nil {
		t.Fatalf("first SaveMovieFile() error = %v", err)
	}

	upgrade := sampleMovieFile(841)
	upgrade.Path = "/movies/Dune (1984)/Dune (1984) Bluray-2160p.mkv"
	upgrade.Quality = "Bluray-2160p"
	upgrade.SizeBytes = 40_000_000_000
	if err := lib.SaveMovieFile(upgrade); err != nil {
		t.Fatalf("second SaveMovieFile() error = %v", err)
	}

	got, found, err := lib.MovieFileFor(841)
	if err != nil {
		t.Fatalf("MovieFileFor() error = %v", err)
	}
	if !found {
		t.Fatalf("MovieFileFor() found nothing")
	}
	if got != upgrade {
		t.Errorf("MovieFileFor() = %+v, want the upgrade %+v", got, upgrade)
	}
}

func TestListWithFilesEmpty(t *testing.T) {
	lib := openTestLibrary(t)

	got, err := lib.ListWithFiles()
	if err != nil {
		t.Fatalf("ListWithFiles() error = %v", err)
	}
	if len(got) != 0 {
		t.Errorf("len(ListWithFiles()) = %d, want 0", len(got))
	}
}

func TestListWithFiles(t *testing.T) {
	lib := openTestLibrary(t)
	addedOn := time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)

	matrix := Movie{
		TMDBID:    603,
		Title:     "The Matrix",
		Year:      1999,
		AddedOn:   addedOn,
		Monitored: true,
	}
	dune := Movie{
		TMDBID:    841,
		Title:     "Dune",
		Year:      1984,
		AddedOn:   addedOn.Add(time.Hour),
		Monitored: false,
	}
	if err := lib.Add(matrix); err != nil {
		t.Fatalf("Add(matrix) error = %v", err)
	}
	if err := lib.Add(dune); err != nil {
		t.Fatalf("Add(dune) error = %v", err)
	}

	duneFile := sampleMovieFile(841)
	if err := lib.SaveMovieFile(duneFile); err != nil {
		t.Fatalf("SaveMovieFile(dune) error = %v", err)
	}
	// An orphan movie_files row should not appear because we LEFT JOIN from movies.
	if err := lib.SaveMovieFile(sampleMovieFile(99999)); err != nil {
		t.Fatalf("SaveMovieFile(orphan) error = %v", err)
	}

	got, err := lib.ListWithFiles()
	if err != nil {
		t.Fatalf("ListWithFiles() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(ListWithFiles()) = %d, want 2", len(got))
	}

	// Ordered by title: Dune, then The Matrix.
	if got[0].Movie.TMDBID != dune.TMDBID ||
		got[0].Movie.Title != dune.Title ||
		got[0].Movie.Year != dune.Year ||
		!got[0].Movie.AddedOn.Equal(dune.AddedOn) ||
		got[0].Movie.Monitored != dune.Monitored {
		t.Errorf("got[0].Movie = %+v, want %+v", got[0].Movie, dune)
	}
	if got[0].File == nil {
		t.Fatalf("got[0].File = nil, want %+v", duneFile)
	}
	if *got[0].File != duneFile {
		t.Errorf("got[0].File = %+v, want %+v", *got[0].File, duneFile)
	}

	if got[1].Movie.TMDBID != matrix.TMDBID ||
		got[1].Movie.Title != matrix.Title ||
		got[1].Movie.Year != matrix.Year ||
		!got[1].Movie.AddedOn.Equal(matrix.AddedOn) ||
		got[1].Movie.Monitored != matrix.Monitored {
		t.Errorf("got[1].Movie = %+v, want %+v", got[1].Movie, matrix)
	}
	if got[1].File != nil {
		t.Errorf("got[1].File = %+v, want nil", got[1].File)
	}
}
