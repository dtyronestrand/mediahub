package hardcover

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

const projectHailMaryResponse = `{
  "data": {
    "search": {
      "results": {
        "found": 1,
        "hits": [
          {
            "document": {
              "id": "427578",
              "title": "Project Hail Mary",
              "subtitle": "A Novel",
              "author_names": ["Andy Weir"],
              "release_year": 2021,
              "slug": "project-hail-mary",
              "has_ebook": true,
              "isbns": ["9780593135204"]
            }
          }
        ]
      }
    }
  }
}`

func TestSearchBooks(t *testing.T) {
	t.Run("sends an authorized GraphQL request and decodes the hits", func(t *testing.T) {
		var gotRequest graphQLRequest
		var gotAuth, gotContentType, gotMethod string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotMethod = r.Method
			gotAuth = r.Header.Get("Authorization")
			gotContentType = r.Header.Get("Content-Type")
			if err := json.NewDecoder(r.Body).Decode(&gotRequest); err != nil {
				t.Errorf("decoding request body: %v", err)
			}
			w.Write([]byte(projectHailMaryResponse))
		}))
		defer server.Close()

		client := NewClient("test-token")
		client.endpoint = server.URL

		books, err := client.SearchBooks("project hail mary")
		if err != nil {
			t.Fatalf("SearchBooks() error = %v", err)
		}

		if gotMethod != http.MethodPost {
			t.Errorf("method = %q, want POST", gotMethod)
		}
		if gotAuth != "Bearer test-token" {
			t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer test-token")
		}
		if gotContentType != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", gotContentType)
		}
		if gotRequest.Variables["query"] != "project hail mary" {
			t.Errorf("variables = %v, want query = %q", gotRequest.Variables, "project hail mary")
		}
		if !strings.Contains(gotRequest.Query, "search(") {
			t.Errorf("query = %q, want it to call search", gotRequest.Query)
		}

		want := []Book{{
			ID:          427578,
			Title:       "Project Hail Mary",
			Subtitle:    "A Novel",
			AuthorNames: []string{"Andy Weir"},
			ReleaseYear: 2021,
			Slug:        "project-hail-mary",
			HasEbook:    true,
		}}
		if !reflect.DeepEqual(books, want) {
			t.Errorf("books = %+v, want %+v", books, want)
		}
	})
	tests := []struct {
		name       string
		statusCode int
		body       string
	}{
		{name: "unauthorized", statusCode: http.StatusUnauthorized, body: `{"error": "invalid_token"}`},
		{name: "graphql error", statusCode: http.StatusOK, body: `{"errors": [{"message": "field 'serch' not found"}]}`},
		{name: "bad json", statusCode: http.StatusOK, body: `{"data": {"search": `},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.statusCode)
				w.Write([]byte(test.body))
			}))
			defer server.Close()

			client := NewClient("secret-token")
			client.endpoint = server.URL

			_, err := client.SearchBooks("anything")
			if err == nil {
				t.Fatal("SearchBooks() error = nil, want an error")
			}
			if strings.Contains(err.Error(), "secret-token") {
				t.Errorf("error leaks the token: %v", err)
			}
		})
	}
}

func TestGetBook(t *testing.T) {
	t.Run("decodes the book and its authors", func(t *testing.T) {
		var gotRequest graphQLRequest
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := json.NewDecoder(r.Body).Decode(&gotRequest); err != nil {
				t.Errorf("decoding request body: %v", err)
			}
			w.Write([]byte(`{"data": {"books": [{
				"id": 427578,
				"title": "Project Hail Mary",
				"subtitle": "A Novel",
				"release_year": 2021,
				"slug": "project-hail-mary",
				"contributions": [{"author": {"name": "Andy Weir"}}],
				"default_ebook_edition": {"id": 30405492}
			}]}}`))
		}))
		defer server.Close()

		client := NewClient("test-token")
		client.endpoint = server.URL

		book, err := client.GetBook(427578)
		if err != nil {
			t.Fatalf("GetBook() error = %v", err)
		}

		if gotRequest.Variables["id"] != float64(427578) {
			t.Errorf("variables = %v, want id = 427578", gotRequest.Variables)
		}
		want := Book{
			ID:          427578,
			Title:       "Project Hail Mary",
			Subtitle:    "A Novel",
			AuthorNames: []string{"Andy Weir"},
			ReleaseYear: 2021,
			Slug:        "project-hail-mary",
			HasEbook:    true,
		}
		if !reflect.DeepEqual(book, want) {
			t.Errorf("book = %+v, want %+v", book, want)
		}
	})

	t.Run("no ebook edition", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"data": {"books": [{
				"id": 510288,
				"title": "Summary of Project Hail Mary",
				"subtitle": null,
				"release_year": null,
				"slug": "summary-of-project-hail-mary",
				"contributions": [],
				"default_ebook_edition": null
			}]}}`))
		}))
		defer server.Close()

		client := NewClient("test-token")
		client.endpoint = server.URL

		book, err := client.GetBook(510288)
		if err != nil {
			t.Fatalf("GetBook() error = %v", err)
		}
		if book.HasEbook {
			t.Error("HasEbook = true, want false")
		}
		if book.Subtitle != "" || book.ReleaseYear != 0 || len(book.AuthorNames) != 0 {
			t.Errorf("book = %+v, want empty subtitle, year 0 and no authors", book)
		}
	})

	t.Run("unknown id", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"data": {"books": []}}`))
		}))
		defer server.Close()

		client := NewClient("test-token")
		client.endpoint = server.URL

		_, err := client.GetBook(999999999)
		if !errors.Is(err, ErrBookNotFound) {
			t.Errorf("GetBook() error = %v, want ErrBookNotFound", err)
		}
	})

	t.Run("request fails", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer server.Close()

		client := NewClient("test-token")
		client.endpoint = server.URL

		_, err := client.GetBook(427578)
		if err == nil {
			t.Fatal("GetBook() error = nil, want an error")
		}
		if errors.Is(err, ErrBookNotFound) {
			t.Errorf("GetBook() error = %v, should not be ErrBookNotFound", err)
		}
	})
}
