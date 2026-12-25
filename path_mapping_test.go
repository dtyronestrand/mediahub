package main

import (
	"testing"

	"github.com/dtyronestrand/mediahub/internal/sabnzbd"
)

func TestPathMappingTranslate(t *testing.T) {
	mapping, err := newPathMapping("/media/downloads/", "/mnt/sabnzbd/")
	if err != nil {
		t.Fatalf("newPathMapping() error = %v", err)
	}

	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "file inside the folder", path: "/media/downloads/tv-2734-s25e13/episode.mkv", want: "/mnt/sabnzbd/tv-2734-s25e13/episode.mkv"},
		{name: "the folder itself", path: "/media/downloads", want: "/mnt/sabnzbd"},
		{name: "a neighbouring folder with the same start", path: "/media/downloads2/movie.mkv", want: "/media/downloads2/movie.mkv"},
		{name: "a path outside the folder", path: "/srv/other/movie.mkv", want: "/srv/other/movie.mkv"},
		{name: "empty path", path: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mapping.translate(tt.path); got != tt.want {
				t.Errorf("translate(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}

	t.Run("no mapping leaves paths alone", func(t *testing.T) {
		path := "/media/downloads/tv-2734-s25e13/episode.mkv"
		if got := (pathMapping{}).translate(path); got != path {
			t.Errorf("translate(%q) = %q, want it unchanged", path, got)
		}
	})
}

func TestNewPathMapping(t *testing.T) {
	tests := []struct {
		name    string
		remote  string
		local   string
		want    pathMapping
		wantErr bool
	}{
		{name: "neither set", want: pathMapping{}},
		{name: "both set, trailing slashes trimmed", remote: "/media/downloads/", local: "/mnt/sabnzbd/", want: pathMapping{remote: "/media/downloads", local: "/mnt/sabnzbd"}},
		{name: "only remote set", remote: "/media/downloads", wantErr: true},
		{name: "only local set", local: "/mnt/sabnzbd", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newPathMapping(tt.remote, tt.local)
			if tt.wantErr {
				if err == nil {
					t.Errorf("newPathMapping(%q, %q) error = nil, want one", tt.remote, tt.local)
				}
				return
			}
			if err != nil {
				t.Fatalf("newPathMapping(%q, %q) error = %v", tt.remote, tt.local, err)
			}
			if got != tt.want {
				t.Errorf("newPathMapping(%q, %q) = %+v, want %+v", tt.remote, tt.local, got, tt.want)
			}
		})
	}
}

func TestCombinedListerMapsUsenetPaths(t *testing.T) {
	mapping, err := newPathMapping("/media/downloads", "/mnt/sabnzbd")
	if err != nil {
		t.Fatalf("newPathMapping() error = %v", err)
	}
	usenet := &stubUsenetHistory{jobs: []sabnzbd.Job{
		{Name: "tv-2734-s25e13", Category: "mediahub", Status: sabnzbd.StatusCompleted, Storage: "/media/downloads/tv-2734-s25e13/episode.mkv"},
	}}
	lister := combinedLister{torrents: &stubTorrentLister{}, usenet: usenet, paths: mapping}

	got, err := lister.Torrents(downloadCategory)
	if err != nil {
		t.Fatalf("Torrents() error = %v", err)
	}
	job, found := findTorrentByTag(got, "tv-2734-s25e13")
	if !found {
		t.Fatalf("Usenet job not listed: %+v", got)
	}
	want := "/mnt/sabnzbd/tv-2734-s25e13/episode.mkv"
	if job.ContentPath != want {
		t.Errorf("ContentPath = %q, want %q", job.ContentPath, want)
	}
}
