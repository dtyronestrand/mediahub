package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/qbittorrent"
)

func addTestDownload(t *testing.T, lib *library.Library, tmdbID int, releaseTitle string) library.Download {
	t.Helper()
	added, err := lib.AddDownload(library.Download{
		TMDBID:       tmdbID,
		ReleaseTitle: releaseTitle,
		GUID:         "guid-" + releaseTitle,
		Quality:      "Bluray-1080p",
		SizeBytes:    1_800_000_000,
		GrabbedAt:    time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("AddDownload() error = %v", err)
	}
	return added
}

func writeDownloadedFile(t *testing.T, path string, sizeBytes int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating folder for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(strings.Repeat("x", sizeBytes)), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func addTestMovie(t *testing.T, lib *library.Library, tmdbID int, title string, year int) {
	t.Helper()
	err := lib.Add(library.Movie{
		TMDBID:    tmdbID,
		Title:     title,
		Year:      year,
		AddedOn:   time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
		Monitored: true,
	})
	if err != nil {
		t.Fatalf("lib.Add() error = %v", err)
	}
}

func TestImportDownload(t *testing.T) {
	t.Run("imports the movie with a clean name", func(t *testing.T) {
		lib := openTestLibrary(t)
		addTestMovie(t, lib, 841, "Dune", 1984)
		download := addTestDownload(t, lib, 841, "Dune.1984.1080p.BluRay.x264")

		releaseFolder := filepath.Join(t.TempDir(), "Dune.1984.1080p.BluRay.x264")
		writeDownloadedFile(t, filepath.Join(releaseFolder, "dune.1984.1080p.bluray.x264.mkv"), 500)
		writeDownloadedFile(t, filepath.Join(releaseFolder, "Sample", "sample.mkv"), 50)
		moviesPath := t.TempDir()

		got, err := importDownload(lib, download, releaseFolder, moviesPath)
		if err != nil {
			t.Fatalf("importDownload() error = %v", err)
		}

		want := filepath.Join(moviesPath, "Dune (1984)", "Dune (1984) Bluray-1080p.mkv")
		if got != want {
			t.Errorf("importDownload() = %q, want %q", got, want)
		}
		info, err := os.Stat(want)
		if err != nil {
			t.Fatalf("imported file is missing: %v", err)
		}
		if info.Size() != 500 {
			t.Errorf("imported file is %d bytes, want 500 (the movie, not the sample)", info.Size())
		}

		movieFile, found, err := lib.MovieFileFor(841)
		if err != nil {
			t.Fatalf("MovieFileFor() error = %v", err)
		}
		if !found {
			t.Fatalf("no movie file recorded for 841")
		}
		if movieFile.Path != want {
			t.Errorf("recorded Path = %q, want %q", movieFile.Path, want)
		}
		if movieFile.Quality != "Bluray-1080p" {
			t.Errorf("recorded Quality = %q, want %q", movieFile.Quality, "Bluray-1080p")
		}
		if movieFile.SizeBytes != 500 {
			t.Errorf("recorded SizeBytes = %d, want 500", movieFile.SizeBytes)
		}
	})

	t.Run("movie not in library", func(t *testing.T) {
		lib := openTestLibrary(t)
		download := addTestDownload(t, lib, 841, "Dune.1984.1080p.BluRay.x264")

		_, err := importDownload(lib, download, t.TempDir(), t.TempDir())
		if !errors.Is(err, library.ErrMovieNotFound) {
			t.Fatalf("importDownload() error = %v, want ErrMovieNotFound", err)
		}
	})
}

func TestCheckDownloads(t *testing.T) {
	t.Run("imports finished torrents, marks them completed, leaves unfinished ones", func(t *testing.T) {
		lib := openTestLibrary(t)
		addTestMovie(t, lib, 841, "Dune", 1984)
		addTestDownload(t, lib, 841, "Dune (1984) 1080p BrRip x264 - YIFY")
		addTestDownload(t, lib, 603, "The.Matrix.1999.1080p.BluRay.x264-SPARKS")

		duneFile := filepath.Join(t.TempDir(), "Dune (1984) 1080p BrRip x264 - YIFY.mp4")
		writeDownloadedFile(t, duneFile, 500)
		moviesPath := t.TempDir()

		lister := &stubTorrentLister{
			torrents: []qbittorrent.Torrent{
				{Name: "Dune", Progress: 1, State: "uploading", Tags: "tmdb-841", ContentPath: duneFile},
				{Name: "The Matrix", Progress: 0.5, State: "downloading", Tags: "tmdb-603"},
			},
		}

		completed, err := checkDownloads(lib, lister, moviesPath)
		if err != nil {
			t.Fatalf("checkDownloads() error = %v", err)
		}
		if len(completed) != 1 {
			t.Fatalf("completed %d downloads, want 1: %+v", len(completed), completed)
		}
		if completed[0].TMDBID != 841 {
			t.Errorf("completed TMDBID = %d, want 841", completed[0].TMDBID)
		}

		importedFile := filepath.Join(moviesPath, "Dune (1984)", "Dune (1984) Bluray-1080p.mp4")
		if _, err := os.Stat(importedFile); err != nil {
			t.Errorf("expected imported file at %s: %v", importedFile, err)
		}

		_, duneStillActive, err := lib.ActiveDownload(841)
		if err != nil {
			t.Fatalf("ActiveDownload(841) error = %v", err)
		}
		if duneStillActive {
			t.Errorf("Dune is still downloading in the library, want completed")
		}

		_, matrixStillActive, err := lib.ActiveDownload(603)
		if err != nil {
			t.Fatalf("ActiveDownload(603) error = %v", err)
		}
		if !matrixStillActive {
			t.Errorf("The Matrix is no longer downloading in the library, want it unchanged")
		}
	})

	t.Run("failed import leaves the download active to retry", func(t *testing.T) {
		lib := openTestLibrary(t)
		addTestMovie(t, lib, 841, "Dune", 1984)
		addTestDownload(t, lib, 841, "Dune (1984) 1080p BrRip x264 - YIFY")

		emptyDownloadFolder := t.TempDir()
		lister := &stubTorrentLister{
			torrents: []qbittorrent.Torrent{
				{Name: "Dune", Progress: 1, State: "uploading", Tags: "tmdb-841", ContentPath: emptyDownloadFolder},
			},
		}

		completed, err := checkDownloads(lib, lister, t.TempDir())
		if err != nil {
			t.Fatalf("checkDownloads() error = %v", err)
		}
		if len(completed) != 0 {
			t.Errorf("completed %d downloads, want 0", len(completed))
		}

		_, stillActive, err := lib.ActiveDownload(841)
		if err != nil {
			t.Fatalf("ActiveDownload(841) error = %v", err)
		}
		if !stillActive {
			t.Errorf("Dune was marked completed even though the import failed")
		}
	})

	t.Run("no active downloads does not log in", func(t *testing.T) {
		lib := openTestLibrary(t)
		lister := &stubTorrentLister{}

		completed, err := checkDownloads(lib, lister, t.TempDir())
		if err != nil {
			t.Fatalf("checkDownloads() error = %v", err)
		}
		if len(completed) != 0 {
			t.Errorf("completed %d downloads, want 0", len(completed))
		}
		if lister.loginCalls != 0 {
			t.Errorf("Login calls = %d, want 0", lister.loginCalls)
		}
	})

	t.Run("listing fails", func(t *testing.T) {
		lib := openTestLibrary(t)
		addTestDownload(t, lib, 841, "Dune (1984) 1080p BrRip x264 - YIFY")
		lister := &stubTorrentLister{torrentsErr: qbittorrent.ErrNotLoggedIn}

		_, err := checkDownloads(lib, lister, t.TempDir())
		if !errors.Is(err, qbittorrent.ErrNotLoggedIn) {
			t.Fatalf("checkDownloads() error = %v, want ErrNotLoggedIn", err)
		}

		_, stillActive, err := lib.ActiveDownload(841)
		if err != nil {
			t.Fatalf("ActiveDownload(841) error = %v", err)
		}
		if !stillActive {
			t.Errorf("Dune was changed even though listing failed")
		}
	})
}

func TestMonitorDownloadsTicksUntilCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ticks := make(chan struct{})
	finished := make(chan struct{})

	go func() {
		monitorDownloads(ctx, 5*time.Millisecond, func() {
			select {
			case ticks <- struct{}{}:
			default:
			}
		})
		close(finished)
	}()

	for tickNumber := 1; tickNumber <= 3; tickNumber++ {
		select {
		case <-ticks:
		case <-time.After(time.Second):
			t.Fatalf("tick %d never arrived", tickNumber)
		}
	}
	cancel()

	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatalf("monitorDownloads did not stop after cancellation")
	}
}
