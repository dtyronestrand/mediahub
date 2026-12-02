package identify

import (
	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func BestMatch(release parser.Release, candidates []tmdb.Movie) (tmdb.Movie, bool) {

	if len(candidates) == 0 {
		return tmdb.Movie{}, false
	}
	//tmdb sorts by relevance, so the first candidate is a good choice may not work for remakes
	if release.Year == 0 {
		return candidates[0], true
	}

	for _, candidate := range candidates {
		if candidate.Year() == release.Year {
			return candidate, true
		}
	}

	for _, candidate := range candidates {
		candidateYear := candidate.Year()
		if candidateYear != 0 && abs(candidateYear-release.Year) <= 1 {
			return candidate, true
		}
	}

	return tmdb.Movie{}, false
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
