package grab

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
)

func TestBookTag(t *testing.T) {
	if got := BookTag(427578); got != "book-427578" {
		t.Errorf("BookTag(427578) = %q, want %q", got, "book-427578")
	}
}

type stubBookSearcher struct {
	results   []indexer.SearchResult
	err       error
	calls     int
	lastQuery string
}

func (s *stubBookSearcher) SearchBooks(query string) ([]indexer.SearchResult, error) {
	s.calls++
	s.lastQuery = query
	return s.results, s.err
}

func openProjectHailMaryLibrary(t *testing.T) *library.Library {
	t.Helper()
	lib, err := library.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("library.Open() error = %v", err)
	}
	t.Cleanup(func() { lib.Close() })
	book := library.Book{HardcoverID: 427578, Title: "Project Hail Mary", Authors: []string{"Andy Weir"}, Year: 2021, Slug: "project-hail-mary"}
	if err := lib.AddBook(book); err != nil {
		t.Fatalf("AddBook() error = %v", err)
	}
	return lib
}

func TestBook(t *testing.T) {
	goodRelease := indexer.SearchResult{
		Title:       "Project Hail Mary by Andy Weir EPUB",
		GUID:        "guid-epub",
		DownloadURL: "http://prowlarr/download?apikey=SECRET",
		SizeBytes:   9 * 1024 * 1024,
		Seeders:     410,
	}

	t.Run("sends the best release and records it", func(t *testing.T) {
		lib := openProjectHailMaryLibrary(t)
		searcher := &stubBookSearcher{results: []indexer.SearchResult{goodRelease}}
		adder := &stubAdder{}

		result, err := Book(lib, searcher, adder, 427578)
		if err != nil {
			t.Fatalf("Book() error = %v", err)
		}

		if searcher.lastQuery != "Andy Weir Project Hail Mary" {
			t.Errorf("search query = %q, want %q", searcher.lastQuery, "Andy Weir Project Hail Mary")
		}
		if adder.lastURL != goodRelease.DownloadURL || adder.lastCategory != Category || adder.lastTag != "book-427578" {
			t.Errorf("AddTorrent(%q, %q, %q), want (%q, %q, %q)", adder.lastURL, adder.lastCategory, adder.lastTag, goodRelease.DownloadURL, Category, "book-427578")
		}
		if result.Download.ReleaseTitle != goodRelease.Title || result.Download.GUID != "guid-epub" {
			t.Errorf("result.Download = %+v, want the EPUB release", result.Download)
		}
		if _, found, _ := lib.ActiveBookDownload(427578); !found {
			t.Error("no active download recorded")
		}
	})

	t.Run("skips a release that failed before", func(t *testing.T) {
		lib := openProjectHailMaryLibrary(t)
		failed, err := lib.AddBookDownload(library.BookDownload{BookHardcoverID: 427578, ReleaseTitle: goodRelease.Title, GUID: goodRelease.GUID, SizeBytes: goodRelease.SizeBytes})
		if err != nil {
			t.Fatalf("AddBookDownload() error = %v", err)
		}
		if err := lib.UpdateBookDownloadStatus(failed.ID, library.DownloadStatusFailed); err != nil {
			t.Fatalf("UpdateBookDownloadStatus() error = %v", err)
		}
		otherRelease := indexer.SearchResult{
			Title:       "Andy Weir - Project Hail Mary (2021) EPUB",
			GUID:        "guid-other",
			DownloadURL: "http://prowlarr/download/other?apikey=SECRET",
			SizeBytes:   5 * 1024 * 1024,
			Seeders:     12,
		}
		searcher := &stubBookSearcher{results: []indexer.SearchResult{goodRelease, otherRelease}}
		adder := &stubAdder{}

		result, err := Book(lib, searcher, adder, 427578)
		if err != nil {
			t.Fatalf("Book() error = %v", err)
		}

		if adder.lastURL != otherRelease.DownloadURL {
			t.Errorf("sent %q, want the release that has not failed", adder.lastURL)
		}
		if result.Download.GUID != otherRelease.GUID {
			t.Errorf("recorded GUID %q, want %q", result.Download.GUID, otherRelease.GUID)
		}
	})
	t.Run("book not in library", func(t *testing.T) {
		lib := openProjectHailMaryLibrary(t)
		searcher := &stubBookSearcher{}

		_, err := Book(lib, searcher, &stubAdder{}, 999)

		if !errors.Is(err, library.ErrBookNotFound) {
			t.Errorf("Book() error = %v, want library.ErrBookNotFound", err)
		}
		if searcher.calls != 0 {
			t.Errorf("searched %d times, want 0", searcher.calls)
		}
	})

	t.Run("already downloading", func(t *testing.T) {
		lib := openProjectHailMaryLibrary(t)
		if _, err := lib.AddBookDownload(library.BookDownload{BookHardcoverID: 427578, ReleaseTitle: "Project Hail Mary by Andy Weir AZW3", GUID: "guid-azw3"}); err != nil {
			t.Fatalf("AddBookDownload() error = %v", err)
		}
		searcher := &stubBookSearcher{results: []indexer.SearchResult{goodRelease}}

		_, err := Book(lib, searcher, &stubAdder{}, 427578)

		var already *AlreadyDownloadingError
		if !errors.As(err, &already) {
			t.Fatalf("Book() error = %v, want *AlreadyDownloadingError", err)
		}
		if already.ReleaseTitle != "Project Hail Mary by Andy Weir AZW3" {
			t.Errorf("ReleaseTitle = %q, want the release already downloading", already.ReleaseTitle)
		}
		if searcher.calls != 0 {
			t.Errorf("searched %d times, want 0", searcher.calls)
		}
	})

	t.Run("no acceptable release", func(t *testing.T) {
		lib := openProjectHailMaryLibrary(t)
		pdf := goodRelease
		pdf.Title = "Project Hail Mary by Andy Weir PDF"
		adder := &stubAdder{}

		_, err := Book(lib, &stubBookSearcher{results: []indexer.SearchResult{pdf}}, adder, 427578)

		var noRelease *NoAcceptableReleaseError
		if !errors.As(err, &noRelease) {
			t.Fatalf("Book() error = %v, want *NoAcceptableReleaseError", err)
		}
		if adder.addCalls != 0 {
			t.Errorf("AddTorrent called %d times, want 0", adder.addCalls)
		}
	})

	t.Run("qBittorrent fails", func(t *testing.T) {
		lib := openProjectHailMaryLibrary(t)
		adder := &stubAdder{addErr: errors.New("qBittorrent refused the torrent")}

		_, err := Book(lib, &stubBookSearcher{results: []indexer.SearchResult{goodRelease}}, adder, 427578)

		if err == nil {
			t.Fatal("Book() error = nil, want an error")
		}
		if strings.Contains(err.Error(), "SECRET") {
			t.Errorf("error %q contains the indexer API key", err)
		}
		if _, found, _ := lib.ActiveBookDownload(427578); found {
			t.Error("a download was recorded even though qBittorrent failed")
		}
	})
}
