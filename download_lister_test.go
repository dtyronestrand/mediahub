package main

import (
	"errors"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/qbittorrent"
	"github.com/dtyronestrand/mediahub/internal/sabnzbd"
)

type stubUsenetHistory struct {
	jobs         []sabnzbd.Job
	err          error
	lastCategory string
}

func (s *stubUsenetHistory) History(category string) ([]sabnzbd.Job, error) {
	s.lastCategory = category
	return s.jobs, s.err
}

func TestCombinedLister(t *testing.T) {
	torrent := qbittorrent.Torrent{Name: "The.Matrix.1999.1080p", Tags: "tmdb-603", Progress: 0.5, ContentPath: "/downloads/The.Matrix.1999.1080p"}
	completed := sabnzbd.Job{Name: "tv-2734-s25e13", Category: "mediahub", Status: sabnzbd.StatusCompleted, Storage: "/sab/complete/mediahub/tv-2734-s25e13", Completed: 1700000000}
	failed := sabnzbd.Job{Name: "book-427578", Category: "mediahub", Status: sabnzbd.StatusFailed, FailMessage: "Repair failed"}

	t.Run("adds completed Usenet jobs after the torrents", func(t *testing.T) {
		usenet := &stubUsenetHistory{jobs: []sabnzbd.Job{completed, failed}}
		lister := combinedLister{torrents: &stubTorrentLister{torrents: []qbittorrent.Torrent{torrent}}, usenet: usenet}

		got, err := lister.Torrents(downloadCategory)
		if err != nil {
			t.Fatalf("Torrents() error = %v", err)
		}
		if usenet.lastCategory != downloadCategory {
			t.Errorf("History category = %q, want %q", usenet.lastCategory, downloadCategory)
		}
		if len(got) != 2 {
			t.Fatalf("got %d entries, want the torrent and the completed job: %+v", len(got), got)
		}
		if got[0] != torrent {
			t.Errorf("got[0] = %+v, want the torrent unchanged", got[0])
		}
		found, ok := findTorrentByTag(got, "tv-2734-s25e13")
		if !ok || found.Progress != 1 || found.ContentPath != completed.Storage {
			t.Errorf("Usenet job = %+v (found %v), want progress 1 and content path %q", found, ok, completed.Storage)
		}
		if _, ok := findTorrentByTag(got, "book-427578"); ok {
			t.Error("failed Usenet job was listed, want it left out")
		}
	})

	t.Run("no Usenet client", func(t *testing.T) {
		lister := combinedLister{torrents: &stubTorrentLister{torrents: []qbittorrent.Torrent{torrent}}}

		got, err := lister.Torrents(downloadCategory)
		if err != nil || len(got) != 1 {
			t.Errorf("Torrents() = %+v, %v; want just the torrent", got, err)
		}
	})

	t.Run("SABnzbd failing does not stop torrent imports", func(t *testing.T) {
		usenet := &stubUsenetHistory{err: errors.New("connection refused")}
		lister := combinedLister{torrents: &stubTorrentLister{torrents: []qbittorrent.Torrent{torrent}}, usenet: usenet}

		got, err := lister.Torrents(downloadCategory)
		if err != nil || len(got) != 1 {
			t.Errorf("Torrents() = %+v, %v; want the torrent and no error", got, err)
		}
	})

	t.Run("qBittorrent failing is still an error", func(t *testing.T) {
		lister := combinedLister{
			torrents: &stubTorrentLister{torrentsErr: errors.New("qBittorrent down")},
			usenet:   &stubUsenetHistory{jobs: []sabnzbd.Job{completed}},
		}

		if _, err := lister.Torrents(downloadCategory); err == nil {
			t.Error("Torrents() error = nil, want qBittorrent's error")
		}
	})
}
