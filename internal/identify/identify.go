package identify

import (
	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func BestMatch(release parser.Release, candidates []tmdb.Movie) (tmdb.Movie, bool) {
	if len(candidates) == 0 {
		return tmdb.Movie{}, false
	}

	if release.Year == 0 {
		return candidates[0], true
	}

	for _, candidate := range candidates {
		if candidate.Year() == release.Year || candidate.Year() == release.Year-1 || candidate.Year() == release.Year+1 {
			return candidate, true
		}
	}

	return tmdb.Movie{}, false
}
