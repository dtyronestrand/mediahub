package grab

import (
	"errors"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/indexer"
)

type stubBothAdder struct {
	stubAdder
	urlCalls   int
	lastNZB    string
	lastJob    string
	lastNZBCat string
	urlErr     error
}

func (s *stubBothAdder) AddURL(downloadURL, category, jobName string) error {
	s.urlCalls++
	s.lastNZB = downloadURL
	s.lastNZBCat = category
	s.lastJob = jobName
	return s.urlErr
}

func TestSend(t *testing.T) {
	torrent := indexer.SearchResult{Title: "Show.S01E01.1080p.WEB-GRP", DownloadURL: "https://tracker/download/1", Protocol: indexer.ProtocolTorrent}
	nzb := indexer.SearchResult{Title: "Show.S01E01.1080p.WEB-GRP", DownloadURL: "https://prowlarr/download/2", Protocol: indexer.ProtocolUsenet}

	t.Run("torrents go to qBittorrent", func(t *testing.T) {
		adder := &stubBothAdder{}
		if err := Send(adder, torrent, "tv-1-s01e01"); err != nil {
			t.Fatalf("Send() error = %v", err)
		}
		if adder.addCalls != 1 || adder.lastURL != torrent.DownloadURL || adder.lastTag != "tv-1-s01e01" || adder.urlCalls != 0 {
			t.Errorf("AddTorrent calls = %d (url %q, tag %q), AddURL calls = %d; want only AddTorrent", adder.addCalls, adder.lastURL, adder.lastTag, adder.urlCalls)
		}
	})

	t.Run("a release with no protocol is treated as a torrent", func(t *testing.T) {
		adder := &stubAdder{}
		release := torrent
		release.Protocol = ""
		if err := Send(adder, release, "movie-603"); err != nil {
			t.Fatalf("Send() error = %v", err)
		}
		if adder.addCalls != 1 {
			t.Errorf("AddTorrent calls = %d, want 1", adder.addCalls)
		}
	})

	t.Run("Usenet releases go to SABnzbd", func(t *testing.T) {
		adder := &stubBothAdder{}
		if err := Send(adder, nzb, "tv-1-s01e01"); err != nil {
			t.Fatalf("Send() error = %v", err)
		}
		if adder.urlCalls != 1 || adder.lastNZB != nzb.DownloadURL || adder.lastNZBCat != Category || adder.lastJob != "tv-1-s01e01" {
			t.Errorf("AddURL calls = %d, got (%q, %q, %q)", adder.urlCalls, adder.lastNZB, adder.lastNZBCat, adder.lastJob)
		}
		if adder.addCalls != 0 {
			t.Errorf("AddTorrent calls = %d, want 0", adder.addCalls)
		}
	})

	t.Run("Usenet release without a Usenet client", func(t *testing.T) {
		adder := &stubAdder{}
		err := Send(adder, nzb, "tv-1-s01e01")
		if !errors.Is(err, ErrNoUsenetClient) {
			t.Fatalf("Send() error = %v, want ErrNoUsenetClient", err)
		}
		if adder.addCalls != 0 {
			t.Errorf("AddTorrent calls = %d, want 0", adder.addCalls)
		}
	})

	t.Run("SABnzbd fails", func(t *testing.T) {
		adder := &stubBothAdder{urlErr: errors.New("API Key Incorrect")}
		if err := Send(adder, nzb, "tv-1-s01e01"); err == nil {
			t.Fatal("Send() error = nil, want SABnzbd's error")
		}
	})
}
