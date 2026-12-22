package hardcover

import (
	"encoding/json"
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
