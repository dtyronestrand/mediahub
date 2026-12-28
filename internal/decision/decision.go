package decision

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/quality"
)

type Candidate struct {
	Result  indexer.SearchResult
	Release parser.Release
	Quality quality.Quality
}

type Decision struct {
	Candidate  Candidate
	Rejections []string
}

type Rule func(candidate Candidate) string

type Limits struct {
	MinimumSizeBytes int64
	MaximumSizeBytes int64
	MinimumSeeders   int
}

func DefaultLimits() Limits {
	return Limits{
		MinimumSizeBytes: 500 * 1024 * 1024,
		MaximumSizeBytes: 20 * 1024 * 1024 * 1024,
		MinimumSeeders:   3,
	}
}

func DefaultEpisodeLimits() Limits {
	return Limits{
		MinimumSizeBytes: 100 * 1024 * 1024,
		MaximumSizeBytes: 5 * 1024 * 1024 * 1024,
		MinimumSeeders:   3,
	}
}

func MovieRules(movie library.Movie, profile quality.Profile, limits Limits) []Rule {
	return []Rule{
		MatchesTitle(movie.Title),
		MatchesYear(movie.Year),
		QualityAllowed(profile),
		MinimumSeeders(limits.MinimumSeeders),
		SizeWithin(limits.MinimumSizeBytes, limits.MaximumSizeBytes),
	}
}

func EpisodeRules(show library.Show, season, episode int, profile quality.Profile, limits Limits) []Rule {
	return []Rule{
		MatchesTitle(show.Title, show.AlternateTitles...),
		MatchesEpisode(season, episode),
		QualityAllowed(profile),
		MinimumSeeders(limits.MinimumSeeders),
		SizeWithin(limits.MinimumSizeBytes, limits.MaximumSizeBytes),
	}
}

func NewCandidates(results []indexer.SearchResult) []Candidate {
	candidates := make([]Candidate, 0, len(results))
	for _, result := range results {
		candidates = append(candidates, NewCandidate(result))
	}
	return candidates
}

func (decision Decision) Accepted() bool {
	return len(decision.Rejections) == 0
}

func Evaluate(candidates []Candidate, rules []Rule) []Decision {
	var decisions []Decision = make([]Decision, 0, len(candidates))
	for _, candidate := range candidates {
		var decision Decision = Decision{Candidate: candidate}
		for _, rule := range rules {
			var reason string = rule(candidate)
			if reason != "" {
				decision.Rejections = append(decision.Rejections, reason)
			}
		}
		decisions = append(decisions, decision)
	}
	return decisions
}

func NewCandidate(result indexer.SearchResult) Candidate {
	rel := parser.ParseRelease(result.Title)
	q := quality.FromRelease(rel)
	return Candidate{
		Result:  result,
		Release: rel,
		Quality: q,
	}
}

func MatchesTitle(title string, alternates ...string) Rule {
	var normalized []string
	for _, name := range append([]string{title}, alternates...) {
		normalized = append(normalized, normalize(name))
	}
	return func(candidate Candidate) string {
		if !slices.Contains(normalized, normalize(candidate.Release.Title)) {
			return fmt.Sprintf("title mismatch: %s != %s", candidate.Release.Title, title)
		}
		return ""
	}
}

func MatchesYear(year int) Rule {
	return func(candidate Candidate) string {
		if candidate.Release.Year == 0 {
			return "release name has no year"
		}
		if candidate.Release.Year != year {
			return fmt.Sprintf("year mismatch: %d != %d", candidate.Release.Year, year)
		}
		return ""
	}
}

func QualityAllowed(profile quality.Profile) Rule {
	return func(candidate Candidate) string {
		if !profile.Allows(candidate.Quality) {
			return fmt.Sprintf("quality %s is not allowed by profile %s", candidate.Quality, profile.Name)
		}
		return ""
	}
}

func MinimumSeeders(min int) Rule {
	return func(candidate Candidate) string {
		if candidate.Result.Protocol == indexer.ProtocolUsenet {
			return ""
		}
		if candidate.Result.Seeders < min {
			return fmt.Sprintf("seeders %d below minimum %d", candidate.Result.Seeders, min)
		}
		return ""
	}
}

func SizeWithin(minimumBytes, maximumBytes int64) Rule {
	return func(candidate Candidate) string {
		size := candidate.Result.SizeBytes
		if size < minimumBytes {
			return fmt.Sprintf("size %s below minimum %s", humanSize(size), humanSize(minimumBytes))
		}
		if size > maximumBytes {
			return fmt.Sprintf("size %s above maximum %s", humanSize(size), humanSize(maximumBytes))
		}
		return ""
	}
}

func humanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func normalize(title string) string {
	title = strings.ReplaceAll(title, "&", " and ")
	return strings.Map(func(character rune) rune {
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			return unicode.ToLower(character)
		}
		return -1
	}, title)
}

func compareDecisions(first Decision, second Decision) int {
	if result := cmp.Compare(second.Candidate.Quality, first.Candidate.Quality); result != 0 {
		return result
	}
	if result := cmp.Compare(second.Candidate.Result.Seeders, first.Candidate.Result.Seeders); result != 0 {
		return result
	}
	return cmp.Compare(second.Candidate.Result.SizeBytes, first.Candidate.Result.SizeBytes)

}

func Rank(decisions []Decision) []Decision {
	var accepted []Decision = make([]Decision, 0, len(decisions))
	for _, decision := range decisions {
		if decision.Accepted() {
			accepted = append(accepted, decision)
		}
	}

	slices.SortStableFunc(accepted, compareDecisions)
	return accepted
}

func Best(decisions []Decision) (Decision, bool) {
	var ranked []Decision = Rank(decisions)
	if len(ranked) == 0 {
		return Decision{}, false
	}
	return ranked[0], true
}

func MatchesEpisode(season, episode int) Rule {
	return func(candidate Candidate) string {
		release := candidate.Release
		if !release.IsTV {
			return "release name has no season or episode"
		}
		if release.Season != season {
			return fmt.Sprintf("season mismatch: %d != %d", release.Season, season)
		}
		if release.Episode == 0 {
			return "season pack, not a single episode"
		}
		if release.Episode != episode {
			return fmt.Sprintf("episode mismatch: %d != %d", release.Episode, episode)
		}
		return ""
	}
}

func NotPreviouslyFailed(failedGUIDs []string) Rule {
	return func(candidate Candidate) string {
		if candidate.Result.GUID == "" {
			return ""
		}
		if slices.Contains(failedGUIDs, candidate.Result.GUID) {
			return "previously failed"
		}
		return ""
	}
}

func UpgradesFrom(profile quality.Profile, current quality.Quality) Rule {
	return func(candidate Candidate) string {
		if profile.MeetsCutoff(current) {
			return fmt.Sprintf("%s on disk already meets cutoff %s", current, profile.Cutoff)
		}
		if candidate.Quality <= current {
			return fmt.Sprintf("not an upgrade over %s on disk", current)
		}
		return ""
	}
}
