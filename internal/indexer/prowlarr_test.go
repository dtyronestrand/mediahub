package indexer

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const prowlarrSearchJSON = `[
  {
    "guid": "https://tracker.example/torrent/1",
    "title": "Law.and.Order.SVU.S25E13.1080p.WEB.h264-EDITH",
    "size": 2147483648,
    "publishDate": "2024-04-12T03:15:00Z",
    "downloadUrl": "http://prowlarr:9696/1/download?apikey=SECRET&link=abc",
    "seeders": 42,
    "leechers": 3,
    "protocol": "torrent"
  },
  {
    "guid": "https://nzbgeek.example/details/2",
    "title": "Law.and.Order.SVU.S25E13.720p.BluRay.x264-CARVED",
    "size": 2040109465,
    "publishDate": "2024-09-20T10:00:00Z",
    "downloadUrl": "http://prowlarr:9696/2/download?apikey=SECRET&link=def",
    "grabs": 3180,
    "protocol": "usenet"
  },
  {
    "guid": "https://tracker.example/torrent/3",
    "title": "Law.and.Order.SVU.S25E13.480p.x264-mSD",
    "size": 300000000,
    "publishDate": "not a date",
    "magnetUrl": "magnet:?xt=urn:btih:abc",
    "seeders": 5,
    "protocol": "torrent"
  }
]`

func TestProwlarrSearchTV(t *testing.T) {
	var gotPath, gotQuery, gotCategories, gotType, gotKey, gotRawQuery string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotRawQuery = r.URL.RawQuery
		gotQuery = r.URL.Query().Get("query")
		gotCategories = r.URL.Query().Get("categories")
		gotType = r.URL.Query().Get("type")
		gotKey = r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(prowlarrSearchJSON))
	}))
	defer server.Close()

	client := NewProwlarrClient(server.URL+"/", "SECRET")
	results, err := client.SearchTV("Law and Order SVU S25E13")
	if err != nil {
		t.Fatalf("SearchTV() error = %v", err)
	}

	if gotPath != "/api/v1/search" {
		t.Errorf("path = %q, want /api/v1/search", gotPath)
	}
	if gotQuery != "Law and Order SVU S25E13" || gotCategories != "5000" || gotType != "search" {
		t.Errorf("query = %q, categories = %q, type = %q", gotQuery, gotCategories, gotType)
	}
	if gotKey != "SECRET" {
		t.Errorf("X-Api-Key header = %q, want the API key", gotKey)
	}
	if strings.Contains(gotRawQuery, "SECRET") {
		t.Errorf("API key was sent in the URL: %q", gotRawQuery)
	}

	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	torrent := results[0]
	wantPublished := time.Date(2024, 4, 12, 3, 15, 0, 0, time.UTC)
	if torrent.Title != "Law.and.Order.SVU.S25E13.1080p.WEB.h264-EDITH" || torrent.SizeBytes != 2147483648 ||
		torrent.Seeders != 42 || torrent.Peers != 45 || torrent.Protocol != ProtocolTorrent || !torrent.PublishedAt.Equal(wantPublished) {
		t.Errorf("results[0] = %+v", torrent)
	}
	if results[1].Protocol != ProtocolUsenet || results[1].Seeders != 0 {
		t.Errorf("results[1] = %+v, want a usenet result with no seeders", results[1])
	}
	if results[2].DownloadURL != "magnet:?xt=urn:btih:abc" {
		t.Errorf("results[2].DownloadURL = %q, want the magnet link", results[2].DownloadURL)
	}
	if !results[2].PublishedAt.IsZero() {
		t.Errorf("results[2].PublishedAt = %v, want zero for a bad date", results[2].PublishedAt)
	}
}

func TestProwlarrSearchCategories(t *testing.T) {
	var gotCategories []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCategories = append(gotCategories, r.URL.Query().Get("categories"))
		w.Write([]byte(`[]`))
	}))
	defer server.Close()
	client := NewProwlarrClient(server.URL, "key")

	if _, err := client.Search("The Matrix 1999"); err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	results, err := client.SearchBooks("Andy Weir Project Hail Mary")
	if err != nil {
		t.Fatalf("SearchBooks() error = %v", err)
	}
	if results == nil || len(results) != 0 {
		t.Errorf("results = %v, want an empty list", results)
	}
	if len(gotCategories) != 2 || gotCategories[0] != "2000" || gotCategories[1] != "7020" {
		t.Errorf("categories = %v, want [2000 7020]", gotCategories)
	}
}

func TestProwlarrSearchErrors(t *testing.T) {
	t.Run("bad status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		}))
		defer server.Close()

		_, err := NewProwlarrClient(server.URL, "SECRET").SearchTV("anything")
		if err == nil || !strings.Contains(err.Error(), "401") {
			t.Fatalf("error = %v, want one mentioning 401", err)
		}
		if strings.Contains(err.Error(), "SECRET") {
			t.Errorf("error %q contains the API key", err)
		}
	})

	t.Run("not JSON", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`<html>login page</html>`))
		}))
		defer server.Close()

		if _, err := NewProwlarrClient(server.URL, "key").SearchTV("anything"); err == nil {
			t.Fatal("SearchTV() error = nil, want a decoding error")
		}
	})
}
