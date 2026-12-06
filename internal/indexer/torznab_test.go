package indexer

import (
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

func TestParseTorznabResponseErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name: "bad pubDate",
			input: `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed">
  <channel>
    <item>
      <title>Dune.1984.1080p.BluRay.x264-GROUP</title>
      <guid>https://indexer.example/details/1001</guid>
      <pubDate>not a valid date</pubDate>
      <enclosure url="https://indexer.example/download/1001.torrent" length="10522669875" type="application/x-bittorrent"/>
    </item>
  </channel>
</rss>`,
		},
		{
			name: "non-numeric seeders",
			input: `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:torznab="http://torznab.com/schemas/2015/feed">
  <channel>
    <item>
      <title>Dune.1984.1080p.BluRay.x264-GROUP</title>
      <guid>https://indexer.example/details/1001</guid>
      <pubDate>Sat, 14 Mar 2026 18:22:05 +0000</pubDate>
      <enclosure url="https://indexer.example/download/1001.torrent" length="10522669875" type="application/x-bittorrent"/>
      <torznab:attr name="seeders" value="lots"/>
    </item>
  </channel>
</rss>`,
		},
		{
			name:  "broken XML",
			input: `<rss version="2.0"><channel><item><title>unclosed`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseTorznabResponse(strings.NewReader(tc.input))
			if err == nil {
				t.Fatalf("ParseTorznabResponse() error = nil, want non-nil error")
			}
		})
	}
}
