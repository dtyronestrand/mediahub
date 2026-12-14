package main

import (
	"context"
	"errors"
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

func TestCheckDownloads(t *testing.T) {
	t.Run("marks finished torrents completed and leaves unfinished ones", func(t *testing.T) {
		lib := openTestLibrary(t)
		addTestDownload(t, lib, 841, "Dune (1984) 1080p BrRip x264 - YIFY")
		addTestDownload(t, lib, 603, "The.Matrix.1999.1080p.BluRay.x264-SPARKS")

		lister := &stubTorrentLister{
			torrents: []qbittorrent.Torrent{
				{Name: "Dune", Progress: 1, State: "uploading", Tags: "tmdb-841"},
				{Name: "The Matrix", Progress: 0.5, State: "downloading", Tags: "tmdb-603"},
			},
		}

		completed, err := checkDownloads(lib, lister)
		if err != nil {
			t.Fatalf("checkDownloads() error = %v", err)
		}
		if len(completed) != 1 {
			t.Fatalf("completed %d downloads, want 1: %+v", len(completed), completed)
		}
		if completed[0].TMDBID != 841 {
			t.Errorf("completed TMDBID = %d, want 841", completed[0].TMDBID)
		}
		if completed[0].Status != library.DownloadStatusCompleted {
			t.Errorf("completed Status = %q, want %q", completed[0].Status, library.DownloadStatusCompleted)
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

	t.Run("no active downloads does not log in", func(t *testing.T) {
		lib := openTestLibrary(t)
		lister := &stubTorrentLister{}

		completed, err := checkDownloads(lib, lister)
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

		_, err := checkDownloads(lib, lister)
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
