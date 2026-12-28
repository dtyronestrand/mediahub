package grab

import (
	"errors"
	"fmt"

	"github.com/dtyronestrand/mediahub/internal/decision"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/quality"
)

const Category = "mediahub"

func EpisodeTag(showTMDBID, season, episode int) string {
	return fmt.Sprintf("tv-%d-s%02de%02d", showTMDBID, season, episode)
}

type Searcher interface {
	SearchTV(query string) ([]indexer.SearchResult, error)
}

type Adder interface {
	Login() error
	AddTorrent(downloadURL string, category string, tag string) error
}

type UsenetAdder interface {
	AddURL(downloadURL, category, jobName string) error
}

var ErrNoUsenetClient = errors.New("this is a Usenet release, but no Usenet download client is set up")

func ClientName(release indexer.SearchResult) string {
	if release.Protocol == indexer.ProtocolUsenet {
		return "SABnzbd"
	}
	return "qBittorrent"
}
func Send(adder Adder, release indexer.SearchResult, tag string) error {
	if release.Protocol == indexer.ProtocolUsenet {
		usenet, ok := adder.(UsenetAdder)
		if !ok {
			return ErrNoUsenetClient
		}
		if err := usenet.AddURL(release.DownloadURL, Category, tag); err != nil {
			return fmt.Errorf("sending %q to SABnzbd: %w", release.Title, err)
		}
		return nil
	}
	if err := adder.Login(); err != nil {
		return fmt.Errorf("logging in to qBittorrent: %w", err)
	}
	if err := adder.AddTorrent(release.DownloadURL, Category, tag); err != nil {
		return fmt.Errorf("sending %q to qBittorrent: %w", release.Title, err)
	}
	return nil
}

type Downloaders struct {
	Torrents Adder
	Usenet   UsenetAdder
}

func (d Downloaders) Login() error {
	return d.Torrents.Login()
}

func (d Downloaders) AddTorrent(downloadURL string, category string, tag string) error {
	return d.Torrents.AddTorrent(downloadURL, category, tag)
}

func (d Downloaders) AddURL(downloadURL, category, jobName string) error {
	if d.Usenet == nil {
		return ErrNoUsenetClient
	}
	return d.Usenet.AddURL(downloadURL, category, jobName)
}

type AlreadyDownloadingError struct {
	Query        string
	ReleaseTitle string
}

func (e *AlreadyDownloadingError) Error() string {
	return fmt.Sprintf("%s is already downloading: %s", e.Query, e.ReleaseTitle)
}

type NoAcceptableReleaseError struct {
	Query string
}

func (e *NoAcceptableReleaseError) Error() string {
	return fmt.Sprintf("no acceptable release found for %s", e.Query)
}

type Result struct {
	Download  library.EpisodeDownload
	Candidate decision.Candidate
}

func SearchAll(searcher Searcher, queries []string) ([]indexer.SearchResult, error) {
	var results []indexer.SearchResult
	seenGUIDs := make(map[string]bool)
	for _, query := range queries {
		found, err := searcher.SearchTV(query)
		if err != nil {
			return nil, fmt.Errorf("searching for %q: %w", query, err)
		}
		for _, result := range found {
			if result.GUID != "" && seenGUIDs[result.GUID] {
				continue
			}
			seenGUIDs[result.GUID] = true
			results = append(results, result)
		}
	}
	return results, nil
}

func Episode(lib *library.Library, searcher Searcher, adder Adder, profile quality.Profile, showTMDBID, season, episode int) (Result, error) {
	show, err := lib.GetShow(showTMDBID)
	if err != nil {
		return Result{}, fmt.Errorf("getting show from library: %w", err)
	}
	query := show.EpisodeSearchQuery(season, episode)

	active, found, err := lib.ActiveEpisodeDownload(showTMDBID, season, episode)
	if err != nil {
		return Result{}, fmt.Errorf("checking for active downloads: %w", err)
	}
	if found {
		return Result{}, &AlreadyDownloadingError{Query: query, ReleaseTitle: active.ReleaseTitle}
	}

	results, err := SearchAll(searcher, show.EpisodeSearchQueries(season, episode))
	if err != nil {
		return Result{}, fmt.Errorf("searching for releases: %w", err)
	}
	candidates := decision.NewCandidates(results)
	failedGUIDs, err := lib.FailedEpisodeGUIDs(showTMDBID, season, episode)
	if err != nil {
		return Result{}, fmt.Errorf("checking for failed downloads: %w", err)
	}
	rules := decision.EpisodeRules(show, season, episode, profile, decision.DefaultEpisodeLimits())
	rules = append(rules, decision.NotPreviouslyFailed(failedGUIDs))
	file, hasFile, err := lib.EpisodeFileFor(showTMDBID, season, episode)
	if err != nil {
		return Result{}, fmt.Errorf("checking for an existing file: %w", err)
	}
	if hasFile {
		current, _ := quality.Parse(file.Quality)
		rules = append(rules, decision.UpgradesFrom(profile, current))
	}
	best, ok := decision.Best(decision.Evaluate(candidates, rules))
	if !ok {
		return Result{}, &NoAcceptableReleaseError{Query: query}
	}

	if err := adder.Login(); err != nil {
		return Result{}, fmt.Errorf("logging in to qBittorrent: %w", err)
	}
	release := best.Candidate.Result
	if err := Send(adder, release, EpisodeTag(showTMDBID, season, episode)); err != nil {
		return Result{}, err
	}

	saved, err := lib.AddEpisodeDownload(library.EpisodeDownload{
		ShowTMDBID:    showTMDBID,
		SeasonNumber:  season,
		EpisodeNumber: episode,
		ReleaseTitle:  release.Title,
		GUID:          release.GUID,
		Quality:       best.Candidate.Quality.String(),
		SizeBytes:     release.SizeBytes,
	})
	if err != nil {
		return Result{}, fmt.Errorf("recording episode download: %w", err)
	}
	return Result{Download: saved, Candidate: best.Candidate}, nil
}
