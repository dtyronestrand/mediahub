package library

import (
	"time"

	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

const SpecialsSeason = 0

func ShowFromTMDB(tmdbShow tmdb.Show) Show {
	return Show{
		TMDBID:          tmdbShow.ID,
		Title:           tmdbShow.Name,
		Year:            tmdbShow.Year(),
		AddedOn:         time.Now(),
		Monitored:       true,
		AlternateTitles: tmdbShow.AlternateTitles(),
		SearchTitles:    tmdbShow.SearchTitles(),
	}
}

func EpisodesFromTMDB(tmdbEpisodes []tmdb.Episode) []Episode {
	episodes := make([]Episode, 0, len(tmdbEpisodes))
	for _, tmdbEpisode := range tmdbEpisodes {
		episodes = append(episodes, Episode{
			SeasonNumber:  tmdbEpisode.SeasonNumber,
			EpisodeNumber: tmdbEpisode.EpisodeNumber,
			Title:         tmdbEpisode.Name,
			AirDate:       tmdbEpisode.AirDate,
			Monitored:     tmdbEpisode.SeasonNumber != SpecialsSeason,
		})
	}
	return episodes
}
