package main

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

const specialsSeason = 0

type showFetcher interface {
	GetShowWithEpisodes(showID int) (tmdb.Show, []tmdb.Episode, error)
}

func tmdbToLibraryShow(tmdbShow tmdb.Show) library.Show {
	return library.Show{
		TMDBID:    tmdbShow.ID,
		Title:     tmdbShow.Name,
		Year:      tmdbShow.Year(),
		AddedOn:   time.Now(),
		Monitored: true,
	}
}

func tmdbToLibraryEpisodes(tmdbEpisodes []tmdb.Episode) []library.Episode {
	episodes := make([]library.Episode, 0, len(tmdbEpisodes))
	for _, tmdbEpisode := range tmdbEpisodes {
		episodes = append(episodes, library.Episode{
			SeasonNumber:  tmdbEpisode.SeasonNumber,
			EpisodeNumber: tmdbEpisode.EpisodeNumber,
			Title:         tmdbEpisode.Name,
			AirDate:       tmdbEpisode.AirDate,
			Monitored:     tmdbEpisode.SeasonNumber != specialsSeason,
		})
	}
	return episodes
}

func cmdAddShow(out io.Writer, lib *library.Library, fetcher showFetcher, tmdbID int) error {
	tmdbShow, tmdbEpisodes, err := fetcher.GetShowWithEpisodes(tmdbID)
	if err != nil {
		return fmt.Errorf("getting show from TMDB: %w", err)
	}

	show := tmdbToLibraryShow(tmdbShow)
	episodes := tmdbToLibraryEpisodes(tmdbEpisodes)

	if err := lib.AddShow(show, episodes); err != nil {
		if errors.Is(err, library.ErrShowAlreadyExists) {
			return fmt.Errorf("%s (%d) is already in your library", show.Title, show.Year)
		}
		return fmt.Errorf("adding show to library: %w", err)
	}
	fmt.Fprintf(out, "Added show: %s (%d) [TMDB ID: %d] with %d episodes\n", show.Title, show.Year, show.TMDBID, len(episodes))
	return nil
}

func seasonLabel(seasonNumber int) string {
	if seasonNumber == specialsSeason {
		return "Specials"
	}
	return fmt.Sprintf("Season %d", seasonNumber)
}

func cmdListShows(out io.Writer, lib *library.Library) error {
	shows, err := lib.ListShows()
	if err != nil {
		return fmt.Errorf("listing shows: %w", err)
	}
	if len(shows) == 0 {
		fmt.Fprintln(out, "No shows in the library.")
		return nil
	}
	for _, show := range shows {
		seasons, err := lib.SeasonProgressFor(show.TMDBID)
		if err != nil {
			return fmt.Errorf("getting season progress for %s: %w", show.Title, err)
		}
		fmt.Fprintf(out, "%s (%d) [TMDB ID: %d]\n", show.Title, show.Year, show.TMDBID)
		for _, season := range seasons {
			fmt.Fprintf(out, "  %s: %d/%d on disk\n", seasonLabel(season.SeasonNumber), season.OnDisk, season.EpisodeCount)
		}
	}
	return nil
}
