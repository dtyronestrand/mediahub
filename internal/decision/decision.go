package decision

import (
	"fmt"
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

func MatchesMovie(movie library.Movie) Rule {
	var title = normalize(movie.Title)
	return func(candidate Candidate) string {
		var reasons []string
		if candidate.Release.Year == 0 || candidate.Release.Year != movie.Year {
			reasons = append(reasons, fmt.Sprintf("year mismatch: %d != %d", candidate.Release.Year, movie.Year))
		}
		if normalize(candidate.Release.Title) != title {
			reasons = append(reasons, fmt.Sprintf("title mismatch: %s != %s", candidate.Release.Title, movie.Title))
		}
		return strings.Join(reasons, "; ")
	}
}
func QualityAllowed(profile quality.Profile) Rule {
	return func(candidate Candidate) string {
		if !profile.Allows(candidate.Quality) {
			return fmt.Sprintf("quality %s not allowed by profile", candidate.Quality)
		}
		return ""
	}
}

func MinimumSeeders(min int) Rule {
	return func(candidate Candidate) string {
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
	return strings.Map(func(character rune) rune {
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			return unicode.ToLower(character)
		}
		return -1
	}, title)
}
