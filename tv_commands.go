package main

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/dtyronestrand/mediahub/internal/decision"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/quality"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

const specialsSeason = 0

type episodeSearcher interface {
	SearchTV(query string) ([]indexer.SearchResult, error)
}
type showSearcher interface {
	SearchShows(searchTerm string) ([]tmdb.Show, error)
}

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

func cmdEpisodeReleases(out io.Writer, lib *library.Library, searcher episodeSearcher, showTMDBID, season, episode int) error {
	show, err := lib.GetShow(showTMDBID)
	if err != nil {
		if errors.Is(err, library.ErrShowNotFound) {
			return fmt.Errorf("show %d not in library", showTMDBID)
		}
		return fmt.Errorf("getting show from library: %w", err)
	}
	query := show.EpisodeSearchQuery(season, episode)
	results, err := searcher.SearchTV(query)
	if err != nil {
		return fmt.Errorf("searching for releases: %w", err)
	}
	if len(results) == 0 {
		fmt.Fprintf(out, "No releases found for %s.\n", query)
		return nil
	}
	candidate := decision.NewCandidates(results)
	profile := quality.DefaultProfile()
	rules := decision.EpisodeRules(show, season, episode, profile, decision.DefaultEpisodeLimits())

	decisions := decision.Evaluate(candidate, rules)
	printReleaseDecisions(out, query, profile, decisions)
	return nil
}

func episodeTag(showTMDBID, season, episode int) string {
	return fmt.Sprintf("tv-%d-s%02de%02d", showTMDBID, season, episode)
}

func cmdGrabEpisode(out io.Writer, lib *library.Library, searcher episodeSearcher, downloader torrentAdder, showTMDBID, season, episode int) error {
	show, err := lib.GetShow(showTMDBID)
	if err != nil {
		if errors.Is(err, library.ErrShowNotFound) {
			return fmt.Errorf("show %d not in library", showTMDBID)
		}
		return fmt.Errorf("getting show from library: %w", err)
	}
	query := show.EpisodeSearchQuery(season, episode)
	active, found, err := lib.ActiveEpisodeDownload(showTMDBID, season, episode)
	if err != nil {
		return fmt.Errorf("checking for active downloads: %w", err)
	}
	if found {
		fmt.Fprintf(out, "%s is already downloading: %s\n", query, active.ReleaseTitle)
		return nil
	}

	results, err := searcher.SearchTV(query)
	if err != nil {
		return fmt.Errorf("searching for releases: %w", err)
	}
	candidates := decision.NewCandidates(results)
	profile := quality.DefaultProfile()
	rules := decision.EpisodeRules(show, season, episode, profile, decision.DefaultEpisodeLimits())
	decisions := decision.Evaluate(candidates, rules)

	best, ok := decision.Best(decisions)
	if !ok {
		fmt.Fprintf(out, "No acceptable release found for %s\n", query)
		return nil
	}
	if err := downloader.Login(); err != nil {
		return fmt.Errorf("logging in to qbittorrent: %w", err)
	}
	err = downloader.AddTorrent(best.Candidate.Result.DownloadURL, downloadCategory, episodeTag(showTMDBID, season, episode))
	if err != nil {
		return fmt.Errorf("sending %q to qBittorrent: %w", best.Candidate.Result.Title, err)
	}

	_, err = lib.AddEpisodeDownload(library.EpisodeDownload{
		ShowTMDBID:    showTMDBID,
		SeasonNumber:  season,
		EpisodeNumber: episode,
		ReleaseTitle:  best.Candidate.Result.Title,
		GUID:          best.Candidate.Result.GUID,
		Quality:       best.Candidate.Quality.String(),
		SizeBytes:     best.Candidate.Result.SizeBytes,
	})
	if err != nil {
		return fmt.Errorf("recording episode download: %w", err)
	}
	fmt.Fprintf(out, "sent to qBittorrent: %s\n", formatCandidate(best.Candidate))
	return nil
}

func cmdSearchShow(out io.Writer, searcher showSearcher, query string) error {
	shows, err := searcher.SearchShows(query)
	if err != nil {
		return fmt.Errorf("searching for shows: %w", err)
	}
	if len(shows) == 0 {
		fmt.Fprintf(out, "No shows found for %q.\n", query)
		return nil
	}
	for _, show := range shows {
		year := show.Year()
		if year == 0 {
			fmt.Fprintf(out, "- %d %s\n", show.ID, show.Name)
		} else {
			fmt.Fprintf(out, "- %d %s (%d)\n", show.ID, show.Name, year)
		}
	}
	return nil
}
