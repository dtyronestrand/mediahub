package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/qbittorrent"
)

func openBooksLibrary(t *testing.T) *library.Library {
	t.Helper()
	lib := openTestLibrary(t)
	books := []library.Book{
		{HardcoverID: 427578, Title: "Project Hail Mary", Authors: []string{"Andy Weir"}, Year: 2021, Slug: "project-hail-mary"},
		{HardcoverID: 12345, Title: "Good Omens", Authors: []string{"Terry Pratchett", "Neil Gaiman"}, Year: 1990, Slug: "good-omens"},
	}
	for _, book := range books {
		if err := lib.AddBook(book); err != nil {
			t.Fatalf("AddBook(%q) error = %v", book.Title, err)
		}
	}
	return lib
}

func addTestBookDownload(t *testing.T, lib *library.Library, hardcoverID int, releaseTitle string) {
	t.Helper()
	if _, err := lib.AddBookDownload(library.BookDownload{BookHardcoverID: hardcoverID, ReleaseTitle: releaseTitle, GUID: releaseTitle}); err != nil {
		t.Fatalf("AddBookDownload(%d) error = %v", hardcoverID, err)
	}
}

func TestCheckBookDownloads(t *testing.T) {
	t.Run("imports finished books, marks them completed, leaves unfinished ones", func(t *testing.T) {
		lib := openBooksLibrary(t)
		addTestBookDownload(t, lib, 427578, "Project Hail Mary by Andy Weir EPUB")
		addTestBookDownload(t, lib, 12345, "Good Omens by Terry Pratchett EPUB")

		downloadFolder := filepath.Join(t.TempDir(), "Project Hail Mary by Andy Weir EPUB")
		writeDownloadedFile(t, filepath.Join(downloadFolder, "Project Hail Mary.epub"), 500)
		writeDownloadedFile(t, filepath.Join(downloadFolder, "cover.jpg"), 50)
		booksPath := t.TempDir()

		lister := &stubTorrentLister{
			torrents: []qbittorrent.Torrent{
				{Name: "Project Hail Mary", Progress: 1, State: "uploading", Tags: "book-427578", ContentPath: downloadFolder},
				{Name: "Good Omens", Progress: 0.4, State: "downloading", Tags: "book-12345"},
			},
		}

		completed, err := checkBookDownloads(lib, lister, booksPath)
		if err != nil {
			t.Fatalf("checkBookDownloads() error = %v", err)
		}
		if len(completed) != 1 || completed[0].BookHardcoverID != 427578 {
			t.Fatalf("completed = %+v, want only Project Hail Mary", completed)
		}

		importedFile := filepath.Join(booksPath, "Andy Weir", "Project Hail Mary (2021)", "Project Hail Mary (2021).epub")
		if _, err := os.Stat(importedFile); err != nil {
			t.Errorf("expected imported file at %s: %v", importedFile, err)
		}
		if _, found, _ := lib.ActiveBookDownload(427578); found {
			t.Error("Project Hail Mary is still downloading in the library, want completed")
		}
		if _, found, _ := lib.ActiveBookDownload(12345); !found {
			t.Error("Good Omens is no longer downloading, want it left alone")
		}
	})

	t.Run("download with no ebook stays active to retry", func(t *testing.T) {
		lib := openBooksLibrary(t)
		addTestBookDownload(t, lib, 427578, "Project Hail Mary by Andy Weir PDF")
		downloadFolder := t.TempDir()
		writeDownloadedFile(t, filepath.Join(downloadFolder, "Project Hail Mary.pdf"), 500)
		lister := &stubTorrentLister{
			torrents: []qbittorrent.Torrent{
				{Name: "Project Hail Mary", Progress: 1, Tags: "book-427578", ContentPath: downloadFolder},
			},
		}

		completed, err := checkBookDownloads(lib, lister, t.TempDir())

		if err != nil {
			t.Fatalf("checkBookDownloads() error = %v", err)
		}
		if len(completed) != 0 {
			t.Errorf("completed = %+v, want none", completed)
		}
		if _, found, _ := lib.ActiveBookDownload(427578); !found {
			t.Error("download no longer active, want it left for a retry")
		}
	})

	t.Run("nothing downloading skips qBittorrent", func(t *testing.T) {
		lister := &stubTorrentLister{}

		completed, err := checkBookDownloads(openBooksLibrary(t), lister, t.TempDir())

		if err != nil || len(completed) != 0 {
			t.Errorf("checkBookDownloads() = %+v, %v, want nothing", completed, err)
		}
		if lister.loginCalls != 0 {
			t.Errorf("logged in %d times, want 0", lister.loginCalls)
		}
	})
}
