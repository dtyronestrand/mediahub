package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/dtyronestrand/mediahub/internal/decision"
	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/quality"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

type episodeSearcher interface {
	SearchTV(query string) ([]indexer.SearchResult, error)
}
type showSearcher interface {
	SearchShows(searchTerm string) ([]tmdb.Show, error)
}

type showFetcher interface {
	GetShowWithEpisodes(showID int) (tmdb.Show, []tmdb.Episode, error)
}

func cmdAddShow(out io.Writer, lib *library.Library, fetcher showFetcher, tmdbID int) error {
	tmdbShow, tmdbEpisodes, err := fetcher.GetShowWithEpisodes(tmdbID)
	if err != nil {
		return fmt.Errorf("getting show from TMDB: %w", err)
	}

	show := library.ShowFromTMDB(tmdbShow)
	episodes := library.EpisodesFromTMDB(tmdbEpisodes)

	if err := lib.AddShow(show, episodes); err != nil {
		if errors.Is(err, library.ErrShowAlreadyExists) {
			return fmt.Errorf("%s (%d) is already in your library", show.Title, show.Year)
		}
		return fmt.Errorf("adding show to library: %w", err)
	}
	fmt.Fprintf(out, "Added show: %s (%d) [TMDB ID: %d] with %d episodes\n", show.Title, show.Year, show.TMDBID, len(episodes))
	return nil
}

type showDetailsFetcher interface {
	GetShow(showID int) (tmdb.Show, error)
}

func cmdRefreshTitles(out io.Writer, lib *library.Library, fetcher showDetailsFetcher, tmdbID int) error {
	show, err := lib.GetShow(tmdbID)
	if err != nil {
		if errors.Is(err, library.ErrShowNotFound) {
			return fmt.Errorf("show %d not in library", tmdbID)
		}
		return fmt.Errorf("getting show from library: %w", err)
	}
	tmdbShow, err := fetcher.GetShow(tmdbID)
	if err != nil {
		return fmt.Errorf("getting show from TMDB: %w", err)
	}

	titles := tmdbShow.AlternateTitles()
	if err := lib.SetShowAlternateTitles(tmdbID, titles); err != nil {
		return fmt.Errorf("saving alternate titles: %w", err)
	}
	searchTitles := tmdbShow.SearchTitles()
	if err := lib.SetShowSearchTitles(tmdbID, searchTitles); err != nil {
		return fmt.Errorf("saving search titles: %w", err)
	}
	if len(titles) == 0 {
		fmt.Fprintf(out, "%s (%d) has no alternate titles on TMDB\n", show.Title, show.Year)
		return nil
	}
	fmt.Fprintf(out, "Saved %d alternate titles for %s (%d):\n", len(titles), show.Title, show.Year)
	for _, title := range titles {
		fmt.Fprintf(out, "  %s\n", title)
	}
	if len(searchTitles) == 0 {
		fmt.Fprintln(out, "none are from an English-speaking country, so searches use the main title only")
		return nil
	}
	fmt.Fprintf(out, "Searches will also use %d of them:\n", len(searchTitles))
	for _, title := range searchTitles {
		fmt.Fprintf(out, "  %s\n", title)
	}
	return nil
}
func seasonLabel(seasonNumber int) string {
	if seasonNumber == library.SpecialsSeason {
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
	results, err := grab.SearchAll(searcher, show.EpisodeSearchQueries(season, episode))
	if err != nil {
		return fmt.Errorf("searching for releases: %w", err)
	}
	if len(results) == 0 {
		fmt.Fprintf(out, "No releases found for %s.\n", query)
		return nil
	}
	candidate := decision.NewCandidates(results)
	profile := quality.DefaultProfile()
	failedGUIDs, err := lib.FailedEpisodeGUIDs(showTMDBID, season, episode)
	if err != nil {
		return fmt.Errorf("checking for failed downloads: %w", err)
	}
	rules := decision.EpisodeRules(show, season, episode, profile, decision.DefaultEpisodeLimits())
	rules = append(rules, decision.NotPreviouslyFailed(failedGUIDs))
	file, hasFile, err := lib.EpisodeFileFor(showTMDBID, season, episode)
	if err != nil {
		return fmt.Errorf("checking for an existing file: %w", err)
	}
	if hasFile {
		current, _ := quality.Parse(file.Quality)
		rules = append(rules, decision.UpgradesFrom(profile, current))
	}
	decisions := decision.Evaluate(candidate, rules)
	heading := fmt.Sprintf("%s [profile: %s]", query, profile.Name)
	printReleaseDecisions(out, heading, decisions, formatCandidate)
	return nil
}

func cmdGrabEpisode(out io.Writer, lib *library.Library, searcher episodeSearcher, downloader torrentAdder, showTMDBID, season, episode int) error {
	result, err := grab.Episode(lib, searcher, downloader, quality.DefaultProfile(), showTMDBID, season, episode)

	var already *grab.AlreadyDownloadingError
	var noRelease *grab.NoAcceptableReleaseError
	switch {
	case errors.Is(err, library.ErrShowNotFound):
		return fmt.Errorf("show %d not in library", showTMDBID)
	case errors.As(err, &already):
		fmt.Fprintf(out, "%s is already downloading: %s\n", already.Query, already.ReleaseTitle)
		return nil
	case errors.As(err, &noRelease):
		fmt.Fprintf(out, "No acceptable release found for %s\n", noRelease.Query)
		return nil
	case err != nil:
		return err
	}

	fmt.Fprintf(out, "sent to %s: %s\n", grab.ClientName(result.Candidate.Result), formatCandidate(result.Candidate))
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
