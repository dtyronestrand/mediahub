package main

import (
	"slices"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func TestTmdbToLibraryShow(t *testing.T) {
	got := tmdbToLibraryShow(tmdb.Show{ID: 1396, Name: "Breaking Bad", FirstAirDate: "2008-01-20"})
	if got.TMDBID != 1396 || got.Title != "Breaking Bad" || got.Year != 2008 || !got.Monitored {
		t.Errorf("tmdbToLibraryShow() = %+v", got)
	}
	if got.AddedOn.IsZero() {
		t.Errorf("AddedOn is zero, want the current time")
	}
}

func TestTmdbToLibraryEpisodes(t *testing.T) {
	got := tmdbToLibraryEpisodes([]tmdb.Episode{
		{SeasonNumber: 0, EpisodeNumber: 1, Name: "Good Cop Bad Cop", AirDate: "2009-02-17"},
		{SeasonNumber: 1, EpisodeNumber: 1, Name: "Pilot", AirDate: "2008-01-20"},
		{SeasonNumber: 5, EpisodeNumber: 16, Name: "Felina", AirDate: ""},
	})
	want := []library.Episode{
		{SeasonNumber: 0, EpisodeNumber: 1, Title: "Good Cop Bad Cop", AirDate: "2009-02-17", Monitored: false},
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true},
		{SeasonNumber: 5, EpisodeNumber: 16, Title: "Felina", AirDate: "", Monitored: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("tmdbToLibraryEpisodes() =\n%+v\nwant\n%+v", got, want)
	}
}
