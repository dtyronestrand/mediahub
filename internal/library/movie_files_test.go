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
