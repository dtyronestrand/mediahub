package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/hardcover"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
)

type fakeBookSearcher struct {
	books     []hardcover.Book
	err       error
	lastQuery string
}

type fakeBookFetcher struct {
	books map[int]hardcover.Book
	err   error
}

func (f *fakeBookFetcher) GetBook(bookID int) (hardcover.Book, error) {
	if f.err != nil {
		return hardcover.Book{}, f.err
	}
	book, ok := f.books[bookID]
	if !ok {
		return hardcover.Book{}, fmt.Errorf("book %d: %w", bookID, hardcover.ErrBookNotFound)
	}
	return book, nil
}

func (f *fakeBookSearcher) SearchBooks(searchTerm string) ([]hardcover.Book, error) {
	f.lastQuery = searchTerm
	return f.books, f.err
}

func TestFormatBookLine(t *testing.T) {
	tests := []struct {
		name string
		book hardcover.Book
		want string
	}{
		{
			name: "everything known",
			book: hardcover.Book{ID: 427578, Title: "Project Hail Mary", ReleaseYear: 2021, AuthorNames: []string{"Andy Weir"}, HasEbook: true},
			want: "- 427578 Project Hail Mary (2021) by Andy Weir",
		},
		{
			name: "several authors",
			book: hardcover.Book{ID: 1, Title: "Good Omens", ReleaseYear: 1990, AuthorNames: []string{"Neil Gaiman", "Terry Pratchett"}, HasEbook: true},
			want: "- 1 Good Omens (1990) by Neil Gaiman, Terry Pratchett",
		},
		{
			name: "no year, no authors, no ebook",
			book: hardcover.Book{ID: 2, Title: "Untitled Draft"},
			want: "- 2 Untitled Draft [no ebook]",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := formatBookLine(test.book)
			if got != test.want {
				t.Errorf("formatBookLine() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestCmdSearchBook(t *testing.T) {
	t.Run("prints one line per book", func(t *testing.T) {
		searcher := &fakeBookSearcher{
			books: []hardcover.Book{
				{ID: 427578, Title: "Project Hail Mary", ReleaseYear: 2021, AuthorNames: []string{"Andy Weir"}, HasEbook: true},
				{ID: 510288, Title: "Summary of Project Hail Mary", ReleaseYear: 2021, AuthorNames: []string{"Alexander Cooper"}},
			},
		}

		var out strings.Builder
		if err := cmdSearchBook(&out, searcher, "project hail mary"); err != nil {
			t.Fatalf("cmdSearchBook() error = %v", err)
		}
		if searcher.lastQuery != "project hail mary" {
			t.Errorf("query = %q, want %q", searcher.lastQuery, "project hail mary")
		}
		want := "- 427578 Project Hail Mary (2021) by Andy Weir\n" +
			"- 510288 Summary of Project Hail Mary (2021) by Alexander Cooper [no ebook]\n"
		if out.String() != want {
			t.Errorf("output =\n%s\nwant\n%s", out.String(), want)
		}
	})

	t.Run("no results", func(t *testing.T) {
		var out strings.Builder
		if err := cmdSearchBook(&out, &fakeBookSearcher{}, "nonexistent"); err != nil {
			t.Fatalf("cmdSearchBook() error = %v", err)
		}
		want := "No books found for \"nonexistent\".\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("search fails", func(t *testing.T) {
		searchErr := errors.New("API down")

		var out strings.Builder
		err := cmdSearchBook(&out, &fakeBookSearcher{err: searchErr}, "anything")
		if !errors.Is(err, searchErr) {
			t.Errorf("cmdSearchBook() error = %v, want %v", err, searchErr)
		}
		if out.String() != "" {
			t.Errorf("output = %q, want empty", out.String())
		}
	})
}

func TestCmdAddBook(t *testing.T) {
	projectHailMary := hardcover.Book{ID: 427578, Title: "Project Hail Mary", AuthorNames: []string{"Andy Weir"}, ReleaseYear: 2021, Slug: "project-hail-mary", HasEbook: true}
	pamphlet := hardcover.Book{ID: 1, Title: "Anonymous Pamphlet", Slug: "anonymous-pamphlet"}
	newFetcher := func() *fakeBookFetcher {
		return &fakeBookFetcher{books: map[int]hardcover.Book{427578: projectHailMary, 1: pamphlet}}
	}

	t.Run("adds the book and prints it", func(t *testing.T) {
		lib := openTestLibrary(t)

		var out strings.Builder
		if err := cmdAddBook(&out, lib, newFetcher(), 427578); err != nil {
			t.Fatalf("cmdAddBook() error = %v", err)
		}

		want := "Added book: Project Hail Mary (2021) by Andy Weir [Hardcover ID: 427578]\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
		saved, err := lib.GetBook(427578)
		if err != nil {
			t.Fatalf("lib.GetBook() error = %v", err)
		}
		if saved.Title != "Project Hail Mary" || !saved.Monitored {
			t.Errorf("saved book = %+v, want Project Hail Mary, monitored", saved)
		}
	})

	t.Run("notes when there is no ebook edition", func(t *testing.T) {
		lib := openTestLibrary(t)

		var out strings.Builder
		if err := cmdAddBook(&out, lib, newFetcher(), 1); err != nil {
			t.Fatalf("cmdAddBook() error = %v", err)
		}

		want := "Added book: Anonymous Pamphlet [Hardcover ID: 1]\n" +
			"Note: Hardcover lists no ebook edition for this book.\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("already in the library", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := cmdAddBook(&strings.Builder{}, lib, newFetcher(), 427578); err != nil {
			t.Fatalf("first cmdAddBook() error = %v", err)
		}

		err := cmdAddBook(&strings.Builder{}, lib, newFetcher(), 427578)

		if err == nil || err.Error() != "Project Hail Mary is already in your library" {
			t.Errorf("second cmdAddBook() error = %v, want %q", err, "Project Hail Mary is already in your library")
		}
	})

	t.Run("unknown Hardcover ID", func(t *testing.T) {
		lib := openTestLibrary(t)

		err := cmdAddBook(&strings.Builder{}, lib, newFetcher(), 999)

		if err == nil || err.Error() != "no book with Hardcover ID 999" {
			t.Errorf("cmdAddBook() error = %v, want %q", err, "no book with Hardcover ID 999")
		}
	})

	t.Run("Hardcover fails", func(t *testing.T) {
		lib := openTestLibrary(t)
		apiErr := errors.New("request failed with status: 401 Unauthorized")

		err := cmdAddBook(&strings.Builder{}, lib, &fakeBookFetcher{err: apiErr}, 427578)

		if !errors.Is(err, apiErr) {
			t.Errorf("cmdAddBook() error = %v, want it to wrap %v", err, apiErr)
		}
		if books, _ := lib.ListBooks(); len(books) != 0 {
			t.Errorf("library has %d books, want 0", len(books))
		}
	})
}

func TestCmdListBooks(t *testing.T) {
	t.Run("one line per book", func(t *testing.T) {
		lib := openTestLibrary(t)
		for _, book := range []library.Book{
			{HardcoverID: 427578, Title: "Project Hail Mary", Authors: []string{"Andy Weir"}, Year: 2021, Slug: "project-hail-mary"},
			{HardcoverID: 12345, Title: "Good Omens", Authors: []string{"Terry Pratchett", "Neil Gaiman"}, Year: 1990, Slug: "good-omens"},
		} {
			if err := lib.AddBook(book); err != nil {
				t.Fatalf("AddBook(%q) error = %v", book.Title, err)
			}
		}

		var out strings.Builder
		if err := cmdListBooks(&out, lib); err != nil {
			t.Fatalf("cmdListBooks() error = %v", err)
		}

		want := "Good Omens (1990) by Terry Pratchett, Neil Gaiman [Hardcover ID: 12345]\n" +
			"Project Hail Mary (2021) by Andy Weir [Hardcover ID: 427578]\n"
		if out.String() != want {
			t.Errorf("output =\n%s\nwant\n%s", out.String(), want)
		}
	})

	t.Run("empty library", func(t *testing.T) {
		var out strings.Builder
		if err := cmdListBooks(&out, openTestLibrary(t)); err != nil {
			t.Fatalf("cmdListBooks() error = %v", err)
		}
		if out.String() != "No books in the library.\n" {
			t.Errorf("output = %q, want %q", out.String(), "No books in the library.\n")
		}
	})
}

type fakeEbookSearcher struct {
	results   []indexer.SearchResult
	err       error
	lastQuery string
}

func (f *fakeEbookSearcher) SearchBooks(query string) ([]indexer.SearchResult, error) {
	f.lastQuery = query
	return f.results, f.err
}

func TestCmdBookReleases(t *testing.T) {
	projectHailMary := library.Book{HardcoverID: 427578, Title: "Project Hail Mary", Authors: []string{"Andy Weir"}, Year: 2021, Slug: "project-hail-mary"}
	libraryWithBook := func(t *testing.T) *library.Library {
		t.Helper()
		lib := openTestLibrary(t)
		if err := lib.AddBook(projectHailMary); err != nil {
			t.Fatalf("AddBook() error = %v", err)
		}
		return lib
	}

	t.Run("prints accepted, rejected with reasons, and best", func(t *testing.T) {
		lib := libraryWithBook(t)
		searcher := &fakeEbookSearcher{results: []indexer.SearchResult{
			{Title: "Project Hail Mary by Andy Weir EPUB", SizeBytes: 9 * 1024 * 1024, Seeders: 410, DownloadURL: "http://indexer/download?apikey=SECRET"},
			{Title: "Project Hail Mary by Andy Weir PDF", SizeBytes: 12 * 1024 * 1024, Seeders: 300, DownloadURL: "http://indexer/download?apikey=SECRET"},
		}}

		var out strings.Builder
		if err := cmdBookReleases(&out, lib, searcher, 427578); err != nil {
			t.Fatalf("cmdBookReleases() error = %v", err)
		}

		if searcher.lastQuery != "Andy Weir Project Hail Mary" {
			t.Errorf("search query = %q, want %q", searcher.lastQuery, "Andy Weir Project Hail Mary")
		}
		want := "Releases for Andy Weir Project Hail Mary: 2 found, 1 accepted, 1 rejected\n" +
			"\n" +
			"Accepted:\n" +
			"1. Project Hail Mary by Andy Weir EPUB | 9.0 MB | 410 seeders\n" +
			"\n" +
			"Rejected:\n" +
			"- Project Hail Mary by Andy Weir PDF | 12.0 MB | 300 seeders\n" +
			"  - no ebook format in release name (looked for epub, azw3, mobi)\n" +
			"\n" +
			"Best: Project Hail Mary by Andy Weir EPUB | 9.0 MB | 410 seeders\n"
		if out.String() != want {
			t.Errorf("output =\n%s\nwant:\n%s", out.String(), want)
		}
		if strings.Contains(out.String(), "SECRET") {
			t.Error("output contains the indexer API key")
		}
	})

	t.Run("book not in library", func(t *testing.T) {
		err := cmdBookReleases(&strings.Builder{}, openTestLibrary(t), &fakeEbookSearcher{}, 999)

		if err == nil || err.Error() != "book 999 not in library" {
			t.Errorf("cmdBookReleases() error = %v, want %q", err, "book 999 not in library")
		}
	})

	t.Run("no releases found", func(t *testing.T) {
		var out strings.Builder
		if err := cmdBookReleases(&out, libraryWithBook(t), &fakeEbookSearcher{}, 427578); err != nil {
			t.Fatalf("cmdBookReleases() error = %v", err)
		}

		if !strings.HasPrefix(out.String(), "No releases found for") {
			t.Errorf("output = %q, want it to start with %q", out.String(), "No releases found for")
		}
	})

	t.Run("indexer fails", func(t *testing.T) {
		indexerErr := errors.New("search request failed with status: 500 Internal Server Error")

		err := cmdBookReleases(&strings.Builder{}, libraryWithBook(t), &fakeEbookSearcher{err: indexerErr}, 427578)

		if !errors.Is(err, indexerErr) {
			t.Errorf("cmdBookReleases() error = %v, want it to wrap %v", err, indexerErr)
		}
	})
}

func TestCmdGrabBook(t *testing.T) {
	projectHailMary := library.Book{HardcoverID: 427578, Title: "Project Hail Mary", Authors: []string{"Andy Weir"}, Year: 2021, Slug: "project-hail-mary"}
	epub := indexer.SearchResult{
		Title:       "Project Hail Mary by Andy Weir EPUB",
		GUID:        "guid-epub",
		DownloadURL: "http://prowlarr/download?apikey=SECRET",
		SizeBytes:   9 * 1024 * 1024,
		Seeders:     147,
	}
	libraryWithBook := func(t *testing.T) *library.Library {
		t.Helper()
		lib := openTestLibrary(t)
		if err := lib.AddBook(projectHailMary); err != nil {
			t.Fatalf("AddBook() error = %v", err)
		}
		return lib
	}

	t.Run("sends the best release", func(t *testing.T) {
		lib := libraryWithBook(t)
		downloader := &stubTorrentAdder{}

		var out strings.Builder
		if err := cmdGrabBook(&out, lib, &fakeEbookSearcher{results: []indexer.SearchResult{epub}}, downloader, 427578); err != nil {
			t.Fatalf("cmdGrabBook() error = %v", err)
		}

		want := "Sent to qBittorrent: Project Hail Mary by Andy Weir EPUB | 9.0 MB | 147 seeders\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
		if downloader.lastTag != "book-427578" {
			t.Errorf("tag = %q, want %q", downloader.lastTag, "book-427578")
		}
		if strings.Contains(out.String(), "SECRET") {
			t.Error("output contains the indexer API key")
		}
	})

	t.Run("already downloading prints a message, not an error", func(t *testing.T) {
		lib := libraryWithBook(t)
		searcher := &fakeEbookSearcher{results: []indexer.SearchResult{epub}}
		if err := cmdGrabBook(&strings.Builder{}, lib, searcher, &stubTorrentAdder{}, 427578); err != nil {
			t.Fatalf("first cmdGrabBook() error = %v", err)
		}

		var out strings.Builder
		if err := cmdGrabBook(&out, lib, searcher, &stubTorrentAdder{}, 427578); err != nil {
			t.Fatalf("second cmdGrabBook() error = %v, want nil", err)
		}

		want := "Project Hail Mary is already downloading: Project Hail Mary by Andy Weir EPUB\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("no acceptable release prints a message, not an error", func(t *testing.T) {
		pdf := epub
		pdf.Title = "Project Hail Mary by Andy Weir PDF"

		var out strings.Builder
		if err := cmdGrabBook(&out, libraryWithBook(t), &fakeEbookSearcher{results: []indexer.SearchResult{pdf}}, &stubTorrentAdder{}, 427578); err != nil {
			t.Fatalf("cmdGrabBook() error = %v, want nil", err)
		}

		want := "No acceptable release found for Andy Weir Project Hail Mary\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("book not in library", func(t *testing.T) {
		err := cmdGrabBook(&strings.Builder{}, openTestLibrary(t), &fakeEbookSearcher{}, &stubTorrentAdder{}, 999)

		if err == nil || err.Error() != "book 999 not in library" {
			t.Errorf("cmdGrabBook() error = %v, want %q", err, "book 999 not in library")
		}
	})

	t.Run("qBittorrent not running", func(t *testing.T) {
		loginErr := errors.New("dial tcp 127.0.0.1:8090: connect: connection refused")

		err := cmdGrabBook(&strings.Builder{}, libraryWithBook(t), &fakeEbookSearcher{results: []indexer.SearchResult{epub}}, &stubTorrentAdder{loginErr: loginErr}, 427578)

		if !errors.Is(err, loginErr) {
			t.Errorf("cmdGrabBook() error = %v, want it to wrap %v", err, loginErr)
		}
	})
}
