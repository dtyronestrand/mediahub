package library

import (
	"slices"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func TestShowFromTMDB(t *testing.T) {
	got := ShowFromTMDB(tmdb.Show{ID: 1396, Name: "Breaking Bad", FirstAirDate: "2008-01-20"})
	if got.TMDBID != 1396 || got.Title != "Breaking Bad" || got.Year != 2008 || !got.Monitored {
		t.Errorf("ShowFromTMDB() = %+v", got)
	}
	if got.AddedOn.IsZero() {
		t.Errorf("AddedOn is zero, want the current time")
	}

	t.Run("keeps TMDB's alternate titles", func(t *testing.T) {
		got := ShowFromTMDB(tmdb.Show{
			ID:   2734,
			Name: "Law & Order: Special Victims Unit",
			Alternatives: tmdb.AlternativeTitles{Results: []tmdb.AlternativeTitle{
				{Country: "US", Title: "Law & Order: SVU"},
				{Country: "US", Title: "Law & Order: Special Victims Unit"},
			}},
		})
		want := []string{"Law & Order: SVU"}
		if !slices.Equal(got.AlternateTitles, want) {
			t.Errorf("AlternateTitles = %q, want %q", got.AlternateTitles, want)
		}
	})
}

func TestEpisodesFromTMDB(t *testing.T) {
	got := EpisodesFromTMDB([]tmdb.Episode{
		{SeasonNumber: 0, EpisodeNumber: 1, Name: "Good Cop Bad Cop", AirDate: "2009-02-17"},
		{SeasonNumber: 1, EpisodeNumber: 1, Name: "Pilot", AirDate: "2008-01-20"},
		{SeasonNumber: 5, EpisodeNumber: 16, Name: "Felina", AirDate: ""},
	})
	want := []Episode{
		{SeasonNumber: 0, EpisodeNumber: 1, Title: "Good Cop Bad Cop", AirDate: "2009-02-17", Monitored: false},
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true},
		{SeasonNumber: 5, EpisodeNumber: 16, Title: "Felina", AirDate: "", Monitored: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("EpisodesFromTMDB() =\n%+v\nwant\n%+v", got, want)
	}
}
