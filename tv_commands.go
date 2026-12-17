package main

import (
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

const specialsSeason = 0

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
