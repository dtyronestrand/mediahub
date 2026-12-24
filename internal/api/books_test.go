package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/hardcover"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
)

func TestListBooks(t *testing.T) {
	t.Run("returns books by title with on-disk status", func(t *testing.T) {
		lib := openTestLibrary(t)
		addedOn := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
		books := []library.Book{
			{HardcoverID: 427578, Title: "Project Hail Mary", Authors: []string{"Andy Weir"}, Year: 2021, Slug: "project-hail-mary", AddedOn: addedOn, Monitored: true},
			{HardcoverID: 1, Title: "Anonymous Pamphlet", Slug: "anonymous-pamphlet", AddedOn: addedOn},
		}
		for _, book := range books {
			if err := lib.AddBook(book); err != nil {
				t.Fatalf("AddBook(%q) error = %v", book.Title, err)
			}
		}
		if err := lib.SaveBookFile(library.BookFile{BookHardcoverID: 427578, Path: "/home/kramer/Books/Andy Weir/Project Hail Mary (2021)/Project Hail Mary (2021).epub", Format: "epub", SizeBytes: 9000000}); err != nil {
			t.Fatalf("SaveBookFile() error = %v", err)
		}

		rec := httptest.NewRecorder()
		NewServer(lib, nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/books", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		var got []bookResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d books, want 2", len(got))
		}
		if got[0].Title != "Anonymous Pamphlet" || got[0].OnDisk || got[0].Format != "" || got[0].Authors == nil {
			t.Errorf("got[0] = %+v, want Anonymous Pamphlet, not on disk, empty authors list", got[0])
		}
		if got[1].Title != "Project Hail Mary" || !got[1].OnDisk || got[1].Format != "epub" || got[1].Authors[0] != "Andy Weir" {
			t.Errorf("got[1] = %+v, want Project Hail Mary on disk as epub", got[1])
		}
		if strings.Contains(rec.Body.String(), "/home/kramer") {
			t.Error("response contains the file path on the server")
		}
		if !strings.Contains(rec.Body.String(), `"authors":[]`) {
			t.Errorf("body = %s, want an empty authors list as [] rather than null", rec.Body.String())
		}
	})

	t.Run("empty library returns an empty list", func(t *testing.T) {
		rec := httptest.NewRecorder()
		NewServer(openTestLibrary(t), nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/books", nil))

		if strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("body = %q, want []", rec.Body.String())
		}
	})
}

type stubBookCatalog struct {
	results   []hardcover.Book
	books     map[int]hardcover.Book
	err       error
	lastQuery string
}

func (s *stubBookCatalog) SearchBooks(searchTerm string) ([]hardcover.Book, error) {
	s.lastQuery = searchTerm
	return s.results, s.err
}

func (s *stubBookCatalog) GetBook(bookID int) (hardcover.Book, error) {
	if s.err != nil {
		return hardcover.Book{}, s.err
	}
	book, ok := s.books[bookID]
	if !ok {
		return hardcover.Book{}, fmt.Errorf("book %d: %w", bookID, hardcover.ErrBookNotFound)
	}
	return book, nil
}

func TestSearchBooks(t *testing.T) {
	searchBooks := func(server *Server, query string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/books/search?q="+url.QueryEscape(query), nil))
		return rec
	}

	t.Run("returns results marked if already in the library", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddBook(library.Book{HardcoverID: 427578, Title: "Project Hail Mary", Slug: "project-hail-mary"}); err != nil {
			t.Fatalf("AddBook() error = %v", err)
		}
		catalog := &stubBookCatalog{results: []hardcover.Book{
			{ID: 427578, Title: "Project Hail Mary", Subtitle: "A Novel", AuthorNames: []string{"Andy Weir"}, ReleaseYear: 2021, HasEbook: true},
			{ID: 1, Title: "Project Hail Mary: A Summary"},
		}}
		server := NewServer(lib, nil, nil)
		server.EnableBookCatalog(catalog)

		rec := searchBooks(server, "project hail mary")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if catalog.lastQuery != "project hail mary" {
			t.Errorf("searched for %q, want %q", catalog.lastQuery, "project hail mary")
		}
		var got []bookSearchResultResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d results, want 2", len(got))
		}
		if !got[0].InLibrary || !got[0].HasEbook || got[0].Subtitle != "A Novel" || got[0].Authors[0] != "Andy Weir" {
			t.Errorf("got[0] = %+v, want Project Hail Mary in library with an ebook", got[0])
		}
		if got[1].InLibrary || got[1].Authors == nil {
			t.Errorf("got[1] = %+v, want not in library with an empty authors list", got[1])
		}
	})

	t.Run("missing query", func(t *testing.T) {
		server := NewServer(openTestLibrary(t), nil, nil)
		server.EnableBookCatalog(&stubBookCatalog{})

		if rec := searchBooks(server, "  "); rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("Hardcover fails", func(t *testing.T) {
		server := NewServer(openTestLibrary(t), nil, nil)
		server.EnableBookCatalog(&stubBookCatalog{err: errors.New("request failed with status: 401 Unauthorized")})

		rec := searchBooks(server, "anything")

		if rec.Code != http.StatusBadGateway {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadGateway)
		}
		if strings.Contains(rec.Body.String(), "401") {
			t.Errorf("body = %q, want the generic message only", rec.Body.String())
		}
	})

	t.Run("not configured", func(t *testing.T) {
		rec := searchBooks(NewServer(openTestLibrary(t), nil, nil), "anything")

		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
	})
}

func TestAddBook(t *testing.T) {
	projectHailMary := hardcover.Book{ID: 427578, Title: "Project Hail Mary", Subtitle: "A Novel", AuthorNames: []string{"Andy Weir"}, ReleaseYear: 2021, Slug: "project-hail-mary", HasEbook: true}
	newServer := func(t *testing.T, lib *library.Library, catalog bookCatalog) *Server {
		t.Helper()
		server := NewServer(lib, nil, nil)
		server.EnableBookCatalog(catalog)
		return server
	}
	addBook := func(server *Server, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/books", strings.NewReader(body)))
		return rec
	}
	catalog := &stubBookCatalog{books: map[int]hardcover.Book{427578: projectHailMary}}

	t.Run("adds the book", func(t *testing.T) {
		lib := openTestLibrary(t)

		rec := addBook(newServer(t, lib, catalog), `{"hardcoverId": 427578}`)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		var got bookResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if got.HardcoverID != 427578 || got.Title != "Project Hail Mary" || got.Year != 2021 || !got.Monitored || got.OnDisk {
			t.Errorf("response = %+v, want Project Hail Mary, monitored, not on disk", got)
		}
		saved, err := lib.GetBook(427578)
		if err != nil {
			t.Fatalf("lib.GetBook() error = %v", err)
		}
		if len(saved.Authors) != 1 || saved.Authors[0] != "Andy Weir" {
			t.Errorf("saved authors = %v, want [Andy Weir]", saved.Authors)
		}
	})

	t.Run("already in the library", func(t *testing.T) {
		lib := openTestLibrary(t)
		server := newServer(t, lib, catalog)
		addBook(server, `{"hardcoverId": 427578}`)

		if rec := addBook(server, `{"hardcoverId": 427578}`); rec.Code != http.StatusConflict {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusConflict)
		}
	})

	t.Run("not on Hardcover", func(t *testing.T) {
		if rec := addBook(newServer(t, openTestLibrary(t), catalog), `{"hardcoverId": 999}`); rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("Hardcover fails", func(t *testing.T) {
		failing := &stubBookCatalog{err: errors.New("request failed with status: 500 Internal Server Error")}

		if rec := addBook(newServer(t, openTestLibrary(t), failing), `{"hardcoverId": 427578}`); rec.Code != http.StatusBadGateway {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadGateway)
		}
	})

	t.Run("bad requests", func(t *testing.T) {
		server := newServer(t, openTestLibrary(t), catalog)
		for _, body := range []string{`not json`, `{"hardcoverId": 0}`, `{"hardcoverId": -5}`, `{}`} {
			if rec := addBook(server, body); rec.Code != http.StatusBadRequest {
				t.Errorf("body %s: status = %d, want %d", body, rec.Code, http.StatusBadRequest)
			}
		}
	})
}

func TestListBookDownloads(t *testing.T) {
	t.Run("lists active downloads with their book titles", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddBook(library.Book{HardcoverID: 427578, Title: "Project Hail Mary", Slug: "project-hail-mary"}); err != nil {
			t.Fatalf("AddBook() error = %v", err)
		}
		if _, err := lib.AddBookDownload(library.BookDownload{BookHardcoverID: 427578, ReleaseTitle: "Project Hail Mary by Andy Weir EPUB", GUID: "secret-guid", SizeBytes: 9000000}); err != nil {
			t.Fatalf("AddBookDownload() error = %v", err)
		}

		rec := httptest.NewRecorder()
		NewServer(lib, nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/book-downloads", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		var got []bookDownloadResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("got %d downloads, want 1", len(got))
		}
		if got[0].BookTitle != "Project Hail Mary" || got[0].ReleaseTitle != "Project Hail Mary by Andy Weir EPUB" || got[0].SizeBytes != 9000000 || got[0].ID == 0 {
			t.Errorf("got[0] = %+v, want the Project Hail Mary download", got[0])
		}
		if strings.Contains(rec.Body.String(), "secret-guid") {
			t.Error("response contains the download's GUID")
		}
	})

	t.Run("nothing downloading", func(t *testing.T) {
		rec := httptest.NewRecorder()
		NewServer(openTestLibrary(t), nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/book-downloads", nil))

		if strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("body = %q, want []", rec.Body.String())
		}
	})
}

type stubBookReleaseSearcher struct {
	results []indexer.SearchResult
	err     error
}

func (s *stubBookReleaseSearcher) SearchBooks(query string) ([]indexer.SearchResult, error) {
	return s.results, s.err
}

func TestGrabBook(t *testing.T) {
	epub := indexer.SearchResult{
		Title:       "Project Hail Mary by Andy Weir EPUB",
		GUID:        "guid-epub",
		DownloadURL: "http://prowlarr/download?apikey=SECRET",
		SizeBytes:   9000000,
		Seeders:     147,
	}
	libraryWithBook := func(t *testing.T) *library.Library {
		t.Helper()
		lib := openTestLibrary(t)
		if err := lib.AddBook(library.Book{HardcoverID: 427578, Title: "Project Hail Mary", Authors: []string{"Andy Weir"}, Year: 2021, Slug: "project-hail-mary"}); err != nil {
			t.Fatalf("AddBook() error = %v", err)
		}
		return lib
	}
	grabBook := func(server *Server, id string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/books/"+id+"/grab", nil))
		return rec
	}
	newServer := func(lib *library.Library, searcher grab.BookSearcher, downloader grab.Adder) *Server {
		server := NewServer(lib, nil, nil)
		server.EnableBookGrabbing(searcher, downloader)
		return server
	}

	t.Run("sends the best release and returns the download", func(t *testing.T) {
		downloader := &stubDownloader{}
		server := newServer(libraryWithBook(t), &stubBookReleaseSearcher{results: []indexer.SearchResult{epub}}, downloader)

		rec := grabBook(server, "427578")

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		var got bookDownloadResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if got.BookTitle != "Project Hail Mary" || got.ReleaseTitle != epub.Title || got.ID == 0 {
			t.Errorf("response = %+v, want the Project Hail Mary download", got)
		}
		if downloader.addCalls != 1 {
			t.Errorf("AddTorrent called %d times, want 1", downloader.addCalls)
		}
		if strings.Contains(rec.Body.String(), "SECRET") || strings.Contains(rec.Body.String(), "guid-epub") {
			t.Errorf("body = %s, want no download URL or GUID", rec.Body.String())
		}
	})

	t.Run("already downloading", func(t *testing.T) {
		server := newServer(libraryWithBook(t), &stubBookReleaseSearcher{results: []indexer.SearchResult{epub}}, &stubDownloader{})
		grabBook(server, "427578")

		if rec := grabBook(server, "427578"); rec.Code != http.StatusConflict {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusConflict)
		}
	})

	t.Run("no acceptable release", func(t *testing.T) {
		pdf := epub
		pdf.Title = "Project Hail Mary by Andy Weir PDF"
		server := newServer(libraryWithBook(t), &stubBookReleaseSearcher{results: []indexer.SearchResult{pdf}}, &stubDownloader{})

		if rec := grabBook(server, "427578"); rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("book not in library", func(t *testing.T) {
		server := newServer(openTestLibrary(t), &stubBookReleaseSearcher{}, &stubDownloader{})

		if rec := grabBook(server, "999"); rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("qBittorrent fails without leaking the API key", func(t *testing.T) {
		downloader := &stubDownloader{addErr: errors.New("qBittorrent refused the torrent")}
		server := newServer(libraryWithBook(t), &stubBookReleaseSearcher{results: []indexer.SearchResult{epub}}, downloader)

		rec := grabBook(server, "427578")

		if rec.Code != http.StatusBadGateway {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadGateway)
		}
		if strings.Contains(rec.Body.String(), "SECRET") {
			t.Errorf("body = %q contains the API key", rec.Body.String())
		}
	})

	t.Run("invalid ID", func(t *testing.T) {
		server := newServer(libraryWithBook(t), &stubBookReleaseSearcher{}, &stubDownloader{})

		if rec := grabBook(server, "abc"); rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("not configured", func(t *testing.T) {
		if rec := grabBook(NewServer(libraryWithBook(t), nil, nil), "427578"); rec.Code != http.StatusServiceUnavailable {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
	})
}
