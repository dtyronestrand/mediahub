package indexer

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestParseTorznabResponseFixture(t *testing.T) {
	f, err := os.Open("testdata/search.xml")
	if err != nil {
		t.Fatalf("os.Open() error = %v", err)
	}
	defer f.Close()

	results, err := ParseTorznabResponse(f)
	if err != nil {
		t.Fatalf("ParseTorznabResponse() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}

	got := results[0]
	wantPublishedAt := time.Date(2026, time.March, 14, 18, 22, 5, 0, time.UTC)

	if got.Title != "Dune.1984.1080p.BluRay.x264-GROUP" {
		t.Errorf("Title = %q, want %q", got.Title, "Dune.1984.1080p.BluRay.x264-GROUP")
	}
	if got.GUID != "https://indexer.example/details/1001" {
		t.Errorf("GUID = %q, want %q", got.GUID, "https://indexer.example/details/1001")
	}
	if got.DownloadURL != "https://indexer.example/download/1001.torrent" {
		t.Errorf("DownloadURL = %q, want %q", got.DownloadURL, "https://indexer.example/download/1001.torrent")
	}
	if got.SizeBytes != 10522669875 {
		t.Errorf("SizeBytes = %d, want %d", got.SizeBytes, int64(10522669875))
	}
	if !got.PublishedAt.Equal(wantPublishedAt) {
		t.Errorf("PublishedAt = %v, want %v", got.PublishedAt, wantPublishedAt)
	}
	if got.Seeders != 52 {
		t.Errorf("Seeders = %d, want 52", got.Seeders)
	}
	if got.Peers != 60 {
		t.Errorf("Peers = %d, want 60", got.Peers)
	}
}

func TestParseTorznabResponseMissingSeedersAndPeers(t *testing.T) {
	input := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed">
  <channel>
    <item>
      <title>Dune.1984.1080p.BluRay.x264-GROUP</title>
      <guid>https://indexer.example/details/1001</guid>
      <pubDate>Sat, 14 Mar 2026 18:22:05 +0000</pubDate>
      <enclosure url="https://indexer.example/download/1001.torrent" length="10522669875" type="application/x-bittorrent"/>
    </item>
  </channel>
</rss>`

	results, err := ParseTorznabResponse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseTorznabResponse() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	if results[0].Seeders != 0 {
		t.Errorf("Seeders = %d, want 0", results[0].Seeders)
	}
	if results[0].Peers != 0 {
		t.Errorf("Peers = %d, want 0", results[0].Peers)
	}
}

func TestParseTorznabResponseUnescapesHTMLTitle(t *testing.T) {
	input := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed">
  <channel>
    <item>
      <title>DUNE (1984) &amp;amp; Xtras BluRay 1080p</title>
      <guid>https://indexer.example/details/1002</guid>
      <pubDate>Sat, 14 Mar 2026 18:22:05 +0000</pubDate>
      <enclosure url="https://indexer.example/download/1002.torrent" length="1000" type="application/x-bittorrent"/>
    </item>
  </channel>
</rss>`

	results, err := ParseTorznabResponse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseTorznabResponse() error = %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	want := "DUNE (1984) & Xtras BluRay 1080p"
	if results[0].Title != want {
		t.Errorf("Title = %q, want %q", results[0].Title, want)
	}
}

func TestParseTorznabResponseEmptyChannel(t *testing.T) {
	input := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed">
  <channel>
    <title>My Indexer</title>
  </channel>
</rss>`

	results, err := ParseTorznabResponse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseTorznabResponse() error = %v", err)
	}
	if results == nil {
		t.Fatal("results = nil, want non-nil empty slice")
	}
	if len(results) != 0 {
		t.Fatalf("len(results) = %d, want 0", len(results))
	}
}

func TestParseTorznabResponseSkipsInvalidItems(t *testing.T) {
	goodItem := `    <item>
      <title>Dune.1984.1080p.BluRay.x264-GROUP</title>
      <guid>https://indexer.example/details/1001</guid>
      <pubDate>Sat, 14 Mar 2026 18:22:05 +0000</pubDate>
      <enclosure url="https://indexer.example/download/1001.torrent" length="10522669875" type="application/x-bittorrent"/>
      <torznab:attr name="seeders" value="52"/>
      <torznab:attr name="peers" value="60"/>
    </item>`

	want := SearchResult{
		Title:       "Dune.1984.1080p.BluRay.x264-GROUP",
		GUID:        "https://indexer.example/details/1001",
		DownloadURL: "https://indexer.example/download/1001.torrent",
		SizeBytes:   10522669875,
		PublishedAt: time.Date(2026, time.March, 14, 18, 22, 5, 0, time.UTC),
		Seeders:     52,
		Peers:       60,
	}

	tests := []struct {
		name    string
		badItem string
	}{
		{
			name: "bad pubDate",
			badItem: `    <item>
      <title>Bad.PubDate.Release</title>
      <guid>https://indexer.example/details/9001</guid>
      <pubDate>not a valid date</pubDate>
      <enclosure url="https://indexer.example/download/9001.torrent" length="1000" type="application/x-bittorrent"/>
    </item>`,
		},
		{
			name: "non-numeric seeders",
			badItem: `    <item>
      <title>Bad.Seeders.Release</title>
      <guid>https://indexer.example/details/9002</guid>
      <pubDate>Sat, 14 Mar 2026 18:22:05 +0000</pubDate>
      <enclosure url="https://indexer.example/download/9002.torrent" length="1000" type="application/x-bittorrent"/>
      <torznab:attr name="seeders" value="lots"/>
    </item>`,
		},
		{
			name: "non-numeric peers",
			badItem: `    <item>
      <title>Bad.Peers.Release</title>
      <guid>https://indexer.example/details/9003</guid>
      <pubDate>Sat, 14 Mar 2026 18:22:05 +0000</pubDate>
      <enclosure url="https://indexer.example/download/9003.torrent" length="1000" type="application/x-bittorrent"/>
      <torznab:attr name="peers" value="many"/>
    </item>`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed">
  <channel>
` + tc.badItem + "\n" + goodItem + `
  </channel>
</rss>`

			results, err := ParseTorznabResponse(strings.NewReader(input))
			if err != nil {
				t.Fatalf("ParseTorznabResponse() error = %v, want nil", err)
			}
			if len(results) != 1 {
				t.Fatalf("len(results) = %d, want 1 (results = %+v)", len(results), results)
			}

			got := results[0]
			if got.Title != want.Title {
				t.Errorf("Title = %q, want %q", got.Title, want.Title)
			}
			if got.GUID != want.GUID {
				t.Errorf("GUID = %q, want %q", got.GUID, want.GUID)
			}
			if got.DownloadURL != want.DownloadURL {
				t.Errorf("DownloadURL = %q, want %q", got.DownloadURL, want.DownloadURL)
			}
			if got.SizeBytes != want.SizeBytes {
				t.Errorf("SizeBytes = %d, want %d", got.SizeBytes, want.SizeBytes)
			}
			if !got.PublishedAt.Equal(want.PublishedAt) {
				t.Errorf("PublishedAt = %v, want %v", got.PublishedAt, want.PublishedAt)
			}
			if got.Seeders != want.Seeders {
				t.Errorf("Seeders = %d, want %d", got.Seeders, want.Seeders)
			}
			if got.Peers != want.Peers {
				t.Errorf("Peers = %d, want %d", got.Peers, want.Peers)
			}
		})
	}
}

func TestParseTorznabResponseBrokenXML(t *testing.T) {
	input := `<rss version="2.0"><channel><item><title>unclosed`

	results, err := ParseTorznabResponse(strings.NewReader(input))
	if err == nil {
		t.Fatal("ParseTorznabResponse() error = nil, want non-nil error")
	}
	if results != nil {
		t.Errorf("ParseTorznabResponse() results = %+v, want nil", results)
	}
}

func TestParseTorznabResponseErrorDocument(t *testing.T) {
	input := `<?xml version="1.0" encoding="UTF-8"?>
<error code="100" description="Incorrect user credentials"/>`

	results, err := ParseTorznabResponse(strings.NewReader(input))
	if err == nil {
		t.Fatal("ParseTorznabResponse() error = nil, want *APIError")
	}
	if results != nil {
		t.Errorf("ParseTorznabResponse() results = %+v, want nil", results)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("ParseTorznabResponse() error = %T (%v), want *APIError", err, err)
	}
	if apiErr.Code != 100 {
		t.Errorf("Code = %d, want 100", apiErr.Code)
	}
	if apiErr.Message != "Incorrect user credentials" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "Incorrect user credentials")
	}
}

func TestParseTorznabResponseUnexpectedRoot(t *testing.T) {
	input := `<?xml version="1.0" encoding="UTF-8"?><html><body>not torznab</body></html>`

	results, err := ParseTorznabResponse(strings.NewReader(input))
	if err == nil {
		t.Fatal("ParseTorznabResponse() error = nil, want non-nil error")
	}
	if results != nil {
		t.Errorf("ParseTorznabResponse() results = %+v, want nil", results)
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		t.Errorf("ParseTorznabResponse() error matched *APIError (%+v), want unexpected root error", apiErr)
	}
	if !strings.Contains(err.Error(), "unexpected root element <html>") {
		t.Errorf("ParseTorznabResponse() error = %q, want unexpected root element message", err.Error())
	}
}

func TestClientSearchSuccess(t *testing.T) {
	body, err := os.ReadFile("testdata/search.xml")
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key")

	results, err := client.Search("Dune")
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
}

func TestClientSearchSendsCorrectRequest(t *testing.T) {
	var gotMethod, gotPath, gotT, gotQ, gotCat, gotAPIKey, gotAccept string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		query := r.URL.Query()
		gotT = query.Get("t")
		gotQ = query.Get("q")
		gotCat = query.Get("cat")
		gotAPIKey = query.Get("apikey")
		gotAccept = r.Header.Get("Accept")

		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel></channel></rss>`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key")

	_, err := client.Search("Dune 1984")
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("Method = %q, want %q", gotMethod, http.MethodGet)
	}
	if gotPath != "/api" {
		t.Errorf("Path = %q, want %q", gotPath, "/api")
	}
	if gotT != "search" {
		t.Errorf("query param t = %q, want %q", gotT, "search")
	}
	if gotQ != "Dune 1984" {
		t.Errorf("query param q = %q, want %q", gotQ, "Dune 1984")
	}
	if gotCat != "2000" {
		t.Errorf("query param cat = %q, want %q", gotCat, "2000")
	}
	if gotAPIKey != "test-api-key" {
		t.Errorf("query param apikey = %q, want %q", gotAPIKey, "test-api-key")
	}
	if gotAccept != "application/xml" {
		t.Errorf("Accept header = %q, want %q", gotAccept, "application/xml")
	}
}

func TestClientSearchNon200Status(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key")

	results, err := client.Search("Dune")
	if err == nil {
		t.Fatalf("Search() error = nil, want non-nil error")
	}
	if results != nil {
		t.Errorf("Search() results = %+v, want nil", results)
	}
}

func TestClientSearchErrorDoesNotLeakAPIKey(t *testing.T) {
	apiKey := "super-secret-api-key"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	serverURL := server.URL
	server.Close()

	client := NewClient(serverURL, apiKey)

	_, err := client.Search("Dune")
	if err == nil {
		t.Fatalf("Search() error = nil, want non-nil error")
	}
	if strings.Contains(err.Error(), apiKey) {
		t.Errorf("Search() error %q contains API key %q", err.Error(), apiKey)
	}
}

func TestClientSearchHTTP200APIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><error code="100" description="Incorrect user credentials"/>`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "bad-api-key")

	results, err := client.Search("Dune")
	if err == nil {
		t.Fatal("Search() error = nil, want *APIError")
	}
	if results != nil {
		t.Errorf("Search() results = %+v, want nil", results)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Search() error = %T (%v), want *APIError", err, err)
	}
	if apiErr.Code != 100 {
		t.Errorf("Code = %d, want 100", apiErr.Code)
	}
	if apiErr.Message != "Incorrect user credentials" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "Incorrect user credentials")
	}
}

func TestClientSearchTVUsesTVCategory(t *testing.T) {
	var gotCat string
	var gotQ string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCat = r.URL.Query().Get("cat")
		gotQ = r.URL.Query().Get("q")
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel></channel></rss>`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key")

	if _, err := client.SearchTV("Breaking Bad S01E02"); err != nil {
		t.Fatalf("SearchTV() error = %v", err)
	}
	if gotCat != "5000" {
		t.Errorf("query param cat = %q, want %q", gotCat, "5000")
	}
	if gotQ != "Breaking Bad S01E02" {
		t.Errorf("query param q = %q, want %q", gotQ, "Breaking Bad S01E02")
	}
}
func TestClientSearchBooksUsesEbookCategory(t *testing.T) {
	var gotCat string
	var gotQ string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCat = r.URL.Query().Get("cat")
		gotQ = r.URL.Query().Get("q")
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel></channel></rss>`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-api-key")

	if _, err := client.SearchBooks("Andy Weir Project Hail Mary"); err != nil {
		t.Fatalf("SearchBooks() error = %v", err)
	}
	if gotCat != "7020" {
		t.Errorf("query param cat = %q, want %q", gotCat, "7020")
	}
	if gotQ != "Andy Weir Project Hail Mary" {
		t.Errorf("query param q = %q, want %q", gotQ, "Andy Weir Project Hail Mary")
	}
}
