package library

import (
	"errors"
	"testing"
	"time"
)

func readBookFile(t *testing.T, lib *Library, hardcoverID int) (path, format string, size int64) {
	t.Helper()
	err := lib.database.QueryRow("SELECT path, format, size_bytes FROM book_files WHERE book_hardcover_id = ?", hardcoverID).Scan(&path, &format, &size)
	if err != nil {
		t.Fatalf("reading book_files row: %v", err)
	}
	return path, format, size
}

func TestSaveBookFile(t *testing.T) {
	t.Run("saves the file", func(t *testing.T) {
		lib := openLibraryWithBooks(t, 427578)

		err := lib.SaveBookFile(BookFile{BookHardcoverID: 427578, Path: "/books/Andy Weir/Project Hail Mary (2021)/Project Hail Mary (2021).epub", Format: "epub", SizeBytes: 9000000})
		if err != nil {
			t.Fatalf("SaveBookFile() error = %v", err)
		}

		path, format, size := readBookFile(t, lib, 427578)
		if path != "/books/Andy Weir/Project Hail Mary (2021)/Project Hail Mary (2021).epub" || format != "epub" || size != 9000000 {
			t.Errorf("book_files row = (%q, %q, %d), want the saved values", path, format, size)
		}
	})

	t.Run("saving again replaces the file", func(t *testing.T) {
		lib := openLibraryWithBooks(t, 427578)
		if err := lib.SaveBookFile(BookFile{BookHardcoverID: 427578, Path: "/books/old.mobi", Format: "mobi", SizeBytes: 5}); err != nil {
			t.Fatalf("first SaveBookFile() error = %v", err)
		}

		if err := lib.SaveBookFile(BookFile{BookHardcoverID: 427578, Path: "/books/new.epub", Format: "epub", SizeBytes: 9, ImportedAt: time.Now()}); err != nil {
			t.Fatalf("second SaveBookFile() error = %v", err)
		}

		path, format, _ := readBookFile(t, lib, 427578)
		if path != "/books/new.epub" || format != "epub" {
			t.Errorf("book_files row = (%q, %q), want the new file", path, format)
		}
	})

	t.Run("book not in the library", func(t *testing.T) {
		lib := openTestLibrary(t)

		err := lib.SaveBookFile(BookFile{BookHardcoverID: 999, Path: "/books/x.epub", Format: "epub"})

		if err == nil {
			t.Error("SaveBookFile() error = nil, want a foreign key error")
		}
	})
}

func TestUpdateBookDownloadStatus(t *testing.T) {
	t.Run("completed download is no longer active", func(t *testing.T) {
		lib := openLibraryWithBooks(t, 427578)
		saved, err := lib.AddBookDownload(BookDownload{BookHardcoverID: 427578, ReleaseTitle: "Project Hail Mary by Andy Weir EPUB", GUID: "guid-1"})
		if err != nil {
			t.Fatalf("AddBookDownload() error = %v", err)
		}

		if err := lib.UpdateBookDownloadStatus(saved.ID, DownloadStatusCompleted); err != nil {
			t.Fatalf("UpdateBookDownloadStatus() error = %v", err)
		}

		if _, found, _ := lib.ActiveBookDownload(427578); found {
			t.Error("download still active after being marked completed")
		}
		if _, err := lib.AddBookDownload(BookDownload{BookHardcoverID: 427578, ReleaseTitle: "Retry EPUB", GUID: "guid-2"}); err != nil {
			t.Errorf("AddBookDownload() after completion error = %v, want nil", err)
		}
	})

	t.Run("unknown download", func(t *testing.T) {
		lib := openTestLibrary(t)

		err := lib.UpdateBookDownloadStatus(999, DownloadStatusCompleted)

		if !errors.Is(err, ErrDownloadNotFound) {
			t.Errorf("UpdateBookDownloadStatus() error = %v, want ErrDownloadNotFound", err)
		}
	})
}
