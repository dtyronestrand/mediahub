package library

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func openLibraryWithBooks(t *testing.T, ids ...int) *Library {
	t.Helper()
	lib := openTestLibrary(t)
	for _, id := range ids {
		if err := lib.AddBook(Book{HardcoverID: id, Title: "Book", Slug: "book"}); err != nil {
			t.Fatalf("AddBook(%d) error = %v", id, err)
		}
	}
	return lib
}

func TestAddBookDownload(t *testing.T) {
	t.Run("records the download as downloading", func(t *testing.T) {
		lib := openLibraryWithBooks(t, 427578)

		saved, err := lib.AddBookDownload(BookDownload{BookHardcoverID: 427578, ReleaseTitle: "Project Hail Mary by Andy Weir EPUB", GUID: "guid-1", SizeBytes: 9000000})
		if err != nil {
			t.Fatalf("AddBookDownload() error = %v", err)
		}
		if saved.ID == 0 {
			t.Error("saved.ID = 0, want the new row's ID")
		}
		if saved.Status != DownloadStatusDownloading {
			t.Errorf("saved.Status = %q, want %q", saved.Status, DownloadStatusDownloading)
		}
		if saved.GrabbedAt.IsZero() {
			t.Error("saved.GrabbedAt is zero, want it filled in")
		}
	})

	t.Run("a second active download for the same book", func(t *testing.T) {
		lib := openLibraryWithBooks(t, 427578)
		download := BookDownload{BookHardcoverID: 427578, ReleaseTitle: "Project Hail Mary by Andy Weir EPUB", GUID: "guid-1"}
		if _, err := lib.AddBookDownload(download); err != nil {
			t.Fatalf("first AddBookDownload() error = %v", err)
		}

		_, err := lib.AddBookDownload(download)

		if !errors.Is(err, ErrBookAlreadyDownloading) {
			t.Errorf("second AddBookDownload() error = %v, want ErrBookAlreadyDownloading", err)
		}
	})

	t.Run("book not in the library", func(t *testing.T) {
		lib := openTestLibrary(t)

		_, err := lib.AddBookDownload(BookDownload{BookHardcoverID: 999, ReleaseTitle: "Nothing EPUB", GUID: "guid-x"})

		if err == nil {
			t.Error("AddBookDownload() error = nil, want a foreign key error")
		}
	})
}

func TestActiveBookDownload(t *testing.T) {
	t.Run("finds the active download", func(t *testing.T) {
		lib := openLibraryWithBooks(t, 427578)
		grabbedAt := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
		saved, err := lib.AddBookDownload(BookDownload{BookHardcoverID: 427578, ReleaseTitle: "Project Hail Mary by Andy Weir EPUB", GUID: "guid-1", SizeBytes: 9000000, GrabbedAt: grabbedAt})
		if err != nil {
			t.Fatalf("AddBookDownload() error = %v", err)
		}

		got, found, err := lib.ActiveBookDownload(427578)

		if err != nil {
			t.Fatalf("ActiveBookDownload() error = %v", err)
		}
		if !found {
			t.Fatal("ActiveBookDownload() found = false, want true")
		}
		if got.ID != saved.ID || got.ReleaseTitle != saved.ReleaseTitle || got.GUID != "guid-1" || got.SizeBytes != 9000000 {
			t.Errorf("ActiveBookDownload() = %+v, want %+v", got, saved)
		}
		if !got.GrabbedAt.Equal(grabbedAt) {
			t.Errorf("GrabbedAt = %v, want %v", got.GrabbedAt, grabbedAt)
		}
	})

	t.Run("nothing downloading", func(t *testing.T) {
		lib := openLibraryWithBooks(t, 427578)

		_, found, err := lib.ActiveBookDownload(427578)

		if err != nil {
			t.Fatalf("ActiveBookDownload() error = %v", err)
		}
		if found {
			t.Error("ActiveBookDownload() found = true, want false")
		}
	})
}

func TestActiveBookDownloads(t *testing.T) {
	lib := openLibraryWithBooks(t, 1, 2)
	later := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	earlier := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	if _, err := lib.AddBookDownload(BookDownload{BookHardcoverID: 1, ReleaseTitle: "Later EPUB", GUID: "guid-later", GrabbedAt: later}); err != nil {
		t.Fatalf("AddBookDownload(later) error = %v", err)
	}
	if _, err := lib.AddBookDownload(BookDownload{BookHardcoverID: 2, ReleaseTitle: "Earlier EPUB", GUID: "guid-earlier", GrabbedAt: earlier}); err != nil {
		t.Fatalf("AddBookDownload(earlier) error = %v", err)
	}

	got, err := lib.ActiveBookDownloads()

	if err != nil {
		t.Fatalf("ActiveBookDownloads() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("ActiveBookDownloads() returned %d downloads, want 2", len(got))
	}
	if got[0].ReleaseTitle != "Earlier EPUB" || got[1].ReleaseTitle != "Later EPUB" {
		t.Errorf("order = [%s, %s], want [Earlier EPUB, Later EPUB]", got[0].ReleaseTitle, got[1].ReleaseTitle)
	}
}

func TestFailedBookGUIDs(t *testing.T) {
	lib := openLibraryWithBooks(t, 427578, 12345)
	record := func(hardcoverID int, guid string, status DownloadStatus) {
		t.Helper()
		saved, err := lib.AddBookDownload(BookDownload{BookHardcoverID: hardcoverID, ReleaseTitle: "release-" + guid, GUID: guid, SizeBytes: 9000000})
		if err != nil {
			t.Fatalf("AddBookDownload(%q) error = %v", guid, err)
		}
		if status != DownloadStatusDownloading {
			if err := lib.UpdateBookDownloadStatus(saved.ID, status); err != nil {
				t.Fatalf("UpdateBookDownloadStatus(%q) error = %v", guid, err)
			}
		}
	}

	record(427578, "guid-failed-1", DownloadStatusFailed)
	record(427578, "guid-failed-2", DownloadStatusFailed)
	record(427578, "guid-completed", DownloadStatusCompleted)
	record(427578, "guid-downloading", DownloadStatusDownloading)
	record(12345, "guid-other-book", DownloadStatusFailed)

	t.Run("only that book's failed downloads", func(t *testing.T) {
		got, err := lib.FailedBookGUIDs(427578)
		if err != nil {
			t.Fatalf("FailedBookGUIDs() error = %v", err)
		}
		slices.Sort(got)
		want := []string{"guid-failed-1", "guid-failed-2"}
		if !slices.Equal(got, want) {
			t.Errorf("FailedBookGUIDs() = %v, want %v", got, want)
		}
	})

	t.Run("no failures", func(t *testing.T) {
		got, err := lib.FailedBookGUIDs(999)
		if err != nil || len(got) != 0 {
			t.Errorf("FailedBookGUIDs() = %v, %v; want none", got, err)
		}
	})
}
