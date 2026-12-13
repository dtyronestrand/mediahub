package library

import (
	"errors"
	"testing"
	"time"
)

func sampleDownload(tmdbID int) Download {
	return Download{
		TMDBID:       tmdbID,
		ReleaseTitle: "Dune (1984) 1080p BrRip x264 - YIFY",
		GUID:         "guid-dune-yify",
		Quality:      "Bluray-1080p",
		SizeBytes:    1_800_000_000,
		GrabbedAt:    time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC),
	}
}

func TestActiveDownloadNone(t *testing.T) {
	lib := openTestLibrary(t)

	download, found, err := lib.ActiveDownload(841)
	if err != nil {
		t.Fatalf("ActiveDownload returned an error: %v", err)
	}
	if found {
		t.Fatalf("Expected no active download, but found one: %+v", download)
	}
	if download != (Download{}) {
		t.Fatalf("Expected empty download, but got: %+v", download)
	}
}

func TestAddDownloadThenActiveDownload(t *testing.T) {
	library := openTestLibrary(t)

	added, err := library.AddDownload(sampleDownload(841))
	if err != nil {
		t.Fatalf("AddDownload returned an error: %v", err)
	}

	if added.ID == 0 {
		t.Errorf("LastInsertId was not set, got ID = %d", added.ID)
	}
	if added.Status != DownloadStatusDownloading {
		t.Errorf("Expected status to be %q, got %q", DownloadStatusDownloading, added.Status)
	}

	got, found, err := library.ActiveDownload(841)
	if err != nil {
		t.Fatalf("ActiveDownload returned an error: %v", err)
	}
	if !found {
		t.Fatalf("Expected to find an active download, but did not")
	}
	if got != added {
		t.Errorf("ActiveDownload returned %+v, want %+v", got, added)
	}

	_, found, err = library.ActiveDownload(603)
	if err != nil {
		t.Fatalf("ActiveDownload returned an error: %v", err)
	}
	if found {
		t.Fatalf("Expected no active download, but found one: %+v", got)
	}
}

func TestAddDownloadTwiceRejected(t *testing.T) {
	library := openTestLibrary(t)

	if _, err := library.AddDownload(sampleDownload(841)); err != nil {
		t.Fatalf("AddDownload returned an error: %v", err)
	}

	_, err := library.AddDownload(sampleDownload(841))
	if !errors.Is(err, ErrAlreadyDownloading) {
		t.Errorf("second AddDownload() error = %v, want %v", err, ErrAlreadyDownloading)
	}

	if _, err := library.AddDownload(sampleDownload(603)); err != nil {
		t.Errorf("AddDownload for a different TMDB ID returned an error: %v", err)
	}
}

func TestActiveDownloads(t *testing.T) {
	library := openTestLibrary(t)

	downloads, err := library.ActiveDownloads()
	if err != nil {
		t.Fatalf("ActiveDownloads returned an error: %v", err)
	}

	if len(downloads) != 0 {
		t.Errorf("Expected 0 active downloads, got %d", len(downloads))
	}

	later := sampleDownload(604)
	later.GrabbedAt = time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	if _, err := library.AddDownload(later); err != nil {
		t.Fatalf("AddDownload returned an error: %v", err)
	}

	earlier := sampleDownload(841)
	earlier.GrabbedAt = time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	if _, err := library.AddDownload(earlier); err != nil {
		t.Fatalf("AddDownload returned an error: %v", err)
	}

	downloads, err = library.ActiveDownloads()
	if err != nil {
		t.Fatalf("ActiveDownloads returned an error: %v", err)
	}

	if len(downloads) != 2 {
		t.Fatalf("Expected 2 active downloads, got %d", len(downloads))
	}

	if downloads[0].TMDBID != 841 || downloads[1].TMDBID != 604 {
		t.Errorf("ActiveDownloads returned downloads in unexpected order: %+v", downloads)
	}
}

func TestUpdateDownloadStatusCompletedAllowsNewGrab(t *testing.T) {
	lib := openTestLibrary(t)

	first, err := lib.AddDownload(sampleDownload(841))
	if err != nil {
		t.Fatalf("AddDownload returned an error: %v", err)
	}

	err = lib.UpdateDownloadStatus(first.ID, DownloadStatusCompleted)
	if err != nil {
		t.Fatalf("UpdateDownloadStatus returned an error: %v", err)
	}

	_, found, err := lib.ActiveDownload(841)
	if err != nil {
		t.Fatalf("ActiveDownload returned an error: %v", err)
	}
	if found {
		t.Fatalf("Expected no active download after marking as completed, but found one")
	}

	second, err := lib.AddDownload(sampleDownload(841))
	if err != nil {
		t.Fatalf("AddDownload returned an error: %v", err)
	}

	if second.ID == first.ID {
		t.Errorf("Expected a new download record with a different ID, but got the same ID %d", second.ID)
	}
}

func TestUpdateDownloadStatusUnknownID(t *testing.T) {
	lib := openTestLibrary(t)

	err := lib.UpdateDownloadStatus(999, DownloadStatusCompleted)
	if !errors.Is(err, ErrDownloadNotFound) {
		t.Fatalf("expected ErrDownloadNotFound, got %v", err)
	}
}
