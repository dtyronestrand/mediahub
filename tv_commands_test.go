package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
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

type fakeShowFetcher struct {
	show     tmdb.Show
	episodes []tmdb.Episode
	err      error
}

func (f *fakeShowFetcher) GetShowWithEpisodes(showID int) (tmdb.Show, []tmdb.Episode, error) {
	return f.show, f.episodes, f.err
}

func TestCmdAddShow(t *testing.T) {
	breakingBad := fakeShowFetcher{
		show: tmdb.Show{ID: 1396, Name: "Breaking Bad", FirstAirDate: "2008-01-20"},
		episodes: []tmdb.Episode{
			{SeasonNumber: 0, EpisodeNumber: 1, Name: "Good Cop Bad Cop", AirDate: "2009-02-17"},
			{SeasonNumber: 1, EpisodeNumber: 1, Name: "Pilot", AirDate: "2008-01-20"},
			{SeasonNumber: 1, EpisodeNumber: 2, Name: "Cat's in the Bag...", AirDate: "2008-01-27"},
		},
	}

	t.Run("adds the show and its episodes", func(t *testing.T) {
		lib := openTestLibrary(t)
		var out strings.Builder
		if err := cmdAddShow(&out, lib, &breakingBad, 1396); err != nil {
			t.Fatalf("cmdAddShow() error = %v", err)
		}
		wantOutput := "Added show: Breaking Bad (2008) [TMDB ID: 1396] with 3 episodes\n"
		if out.String() != wantOutput {
			t.Errorf("output = %q, want %q", out.String(), wantOutput)
		}
		episodes, err := lib.EpisodesFor(1396)
		if err != nil {
			t.Fatalf("EpisodesFor() error = %v", err)
		}
		if len(episodes) != 3 || episodes[0].Monitored || !episodes[1].Monitored {
			t.Errorf("episodes = %+v, want 3 with the special unmonitored", episodes)
		}
	})

	t.Run("already in the library", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := cmdAddShow(io.Discard, lib, &breakingBad, 1396); err != nil {
			t.Fatalf("first cmdAddShow() error = %v", err)
		}
		err := cmdAddShow(io.Discard, lib, &breakingBad, 1396)
		if err == nil || !strings.Contains(err.Error(), "already in your library") {
			t.Errorf("second cmdAddShow() error = %v, want an 'already in your library' error", err)
		}
	})

	t.Run("TMDB fails", func(t *testing.T) {
		lib := openTestLibrary(t)
		failing := fakeShowFetcher{err: fmt.Errorf("show 9999: %w", tmdb.ErrShowNotFound)}
		err := cmdAddShow(io.Discard, lib, &failing, 9999)
		if !errors.Is(err, tmdb.ErrShowNotFound) {
			t.Errorf("cmdAddShow() error = %v, want ErrShowNotFound", err)
		}
		shows, err := lib.ListShows()
		if err != nil {
			t.Fatalf("ListShows() error = %v", err)
		}
		if len(shows) != 0 {
			t.Errorf("shows = %+v, want none", shows)
		}
	})
}
