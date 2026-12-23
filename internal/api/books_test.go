package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
