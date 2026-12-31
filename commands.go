package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/dtyronestrand/mediahub/internal/api"
	"github.com/dtyronestrand/mediahub/internal/decision"
	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/identify"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/qbittorrent"
	"github.com/dtyronestrand/mediahub/internal/quality"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

type releaseSearcher interface {
	Search(query string) ([]indexer.SearchResult, error)
}

type torrentAdder interface {
	Login() error
	AddTorrent(downloadURL string, category string, tag string) error
}

type torrentLister interface {
	Login() error
	Torrents(category string) ([]qbittorrent.Torrent, error)
}

const downloadCategory = grab.Category

func movieTag(tmdbID int) string {
	return fmt.Sprintf("tmdb-%d", tmdbID)
}

func findTorrentByTag(torrents []qbittorrent.Torrent, tag string) (qbittorrent.Torrent, bool) {
	for _, torrent := range torrents {
		if hasTorrentTag(torrent, tag) {
			return torrent, true
		}
	}
	return qbittorrent.Torrent{}, false
}

func hasTorrentTag(torrent qbittorrent.Torrent, tag string) bool {
	for _, torrentTag := range strings.Split(torrent.Tags, ",") {
		if strings.TrimSpace(torrentTag) == tag {
			return true
		}
	}
	return false
}

func findCompletedTorrentByTag(torrents []qbittorrent.Torrent, tag string, grabbedAt time.Time) (qbittorrent.Torrent, bool) {
	cutoff := grabbedAt.Truncate(time.Second)
	var best qbittorrent.Torrent
	found := false
	for _, torrent := range torrents {
		if !hasTorrentTag(torrent, tag) || torrent.Progress < 1 {
			continue
		}
		if torrent.CompletionOn > 0 && time.Unix(torrent.CompletionOn, 0).Before(cutoff) {
			continue
		}
		if torrent.CompletionOn <= 0 && torrent.AddedOn > 0 && time.Unix(torrent.AddedOn, 0).Before(cutoff) {
			continue
		}
		if !found || torrent.CompletionOn > best.CompletionOn {
			best = torrent
			found = true
		}
	}
	return best, found
}

func cmdParse(out io.Writer, releaseName string) error {
	release := parser.ParseRelease(releaseName)
	fmt.Fprintf(out, "Parsed release: %s\n", releaseName)
	fmt.Fprintf(out, "Title:      %s\n", release.Title)
	if release.Year != 0 {
		fmt.Fprintf(out, "Year:       %d\n", release.Year)
	}
	fmt.Fprintf(out, "Resolution: %s\n", release.Resolution)
	fmt.Fprintf(out, "Source:     %s\n", release.Source)
	fmt.Fprintf(out, "Codec:      %s\n", release.Codec)
	fmt.Fprintf(out, "Group:      %s\n", release.Group)
	if release.Season > -1 && release.Episode > 0 {
		fmt.Fprintf(out, "Season:%02d Episode:%02d\n", release.Season, release.Episode)
	}
	return nil
}
func cmdGrab(out io.Writer, lib *library.Library, searcher releaseSearcher, downloader torrentAdder, tmdbID int) error {
	movie, err := lib.Get(tmdbID)
	if err != nil {
		if errors.Is(err, library.ErrMovieNotFound) {
			return fmt.Errorf("movie %d not in library", tmdbID)
		}
		return fmt.Errorf("getting movie from library: %w", err)
	}
	active, found, err := lib.ActiveDownload(movie.TMDBID)
	if err != nil {
		return fmt.Errorf("checking active downloads: %w", err)
	}
	if found {
		fmt.Fprintf(out, "%s (%d) is already downloading: %s\n", movie.Title, movie.Year, active.ReleaseTitle)
		return nil
	}
	results, err := searcher.Search(movie.SearchQuery())
	if err != nil {
		return fmt.Errorf("searching for releases: %w", err)
	}
	failedGUIDs, err := lib.FailedMovieGUIDs(movie.TMDBID)
	if err != nil {
		return fmt.Errorf("checking for failed downloads: %w", err)
	}
	candidates := decision.NewCandidates(results)
	profile := quality.DefaultProfile()
	rules := decision.MovieRules(movie, profile, decision.DefaultLimits())
	rules = append(rules, decision.NotPreviouslyFailed(failedGUIDs))
	decisions := decision.Evaluate(candidates, rules)
	best, ok := decision.Best(decisions)
	if !ok {
		fmt.Fprintf(out, "No acceptable release found for %s (%d)\n", movie.Title, movie.Year)

		return nil
	}
	err = grab.Send(downloader, best.Candidate.Result, movieTag(movie.TMDBID))
	if err != nil {
		return err
	}

	_, err = lib.AddDownload(library.Download{
		TMDBID:       movie.TMDBID,
		ReleaseTitle: best.Candidate.Result.Title,
		GUID:         best.Candidate.Result.GUID,
		Quality:      best.Candidate.Quality.String(),
		SizeBytes:    best.Candidate.Result.SizeBytes,
	})
	if err != nil {
		return fmt.Errorf("adding download to library: %w", err)
	}
	fmt.Fprintf(out, "sent to %s: %s\n", grab.ClientName(best.Candidate.Result), formatCandidate(best.Candidate))
	return nil
}

func cmdDownloads(out io.Writer, lib *library.Library, lister torrentLister) error {
	downloads, err := lib.ActiveDownloads()
	if err != nil {
		return fmt.Errorf("getting active downloads from library: %w", err)
	}
	episodeDownloads, err := lib.ActiveEpisodeDownloads()
	if err != nil {
		return fmt.Errorf("getting active episode downloads from library: %w", err)
	}
	if len(downloads) == 0 && len(episodeDownloads) == 0 {
		fmt.Fprintln(out, "No active downloads in library.")
		return nil
	}
	if err := lister.Login(); err != nil {
		return fmt.Errorf("logging into qBittorrent: %w", err)
	}
	torrents, err := lister.Torrents(downloadCategory)
	if err != nil {
		return fmt.Errorf("getting torrents from qBittorrent: %w", err)
	}
	for _, download := range downloads {
		torrent, found := findTorrentByTag(torrents, movieTag(download.TMDBID))
		printDownloadLine(out, download.ReleaseTitle, download.Quality, torrent, found)
	}
	for _, download := range episodeDownloads {
		tag := grab.EpisodeTag(download.ShowTMDBID, download.SeasonNumber, download.EpisodeNumber)
		torrent, found := findTorrentByTag(torrents, tag)
		printDownloadLine(out, download.ReleaseTitle, download.Quality, torrent, found)
	}
	return nil
}

func printDownloadLine(out io.Writer, releaseTitle string, quality string, torrent qbittorrent.Torrent, found bool) {
	if !found {
		fmt.Fprintf(out, "%s | %s | not found in qBittorrent\n", releaseTitle, quality)
		return
	}
	fmt.Fprintf(out, "%s | %s | %.0f%% | %s\n", releaseTitle, quality, torrent.Progress*100, torrent.State)
}

// Consider a helper function to share get, search, and evaluate logic between cmdGrab and cmdReleases to reduce code duplication.
func cmdReleases(out io.Writer, lib *library.Library, searcher releaseSearcher, tmdbID int) error {
	movie, err := lib.Get(tmdbID)
	if err != nil {
		if errors.Is(err, library.ErrMovieNotFound) {
			return fmt.Errorf("movie %d not in library", tmdbID)
		}
		return fmt.Errorf("getting movie from library: %w", err)
	}

	results, err := searcher.Search(movie.SearchQuery())
	if err != nil {
		return fmt.Errorf("searching for releases: %w", err)
	}
	if len(results) == 0 {
		fmt.Fprintf(out, "No releases found for %s (%d).\n", movie.Title, movie.Year)
		return nil
	}
	failedMovieGUIDs, err := lib.FailedMovieGUIDs(movie.TMDBID)
	if err != nil {
		return fmt.Errorf("checking for failed downloads: %w", err)
	}
	candidates := decision.NewCandidates(results)
	profile := quality.DefaultProfile()
	rules := decision.MovieRules(movie, profile, decision.DefaultLimits())
	rules = append(rules, decision.NotPreviouslyFailed(failedMovieGUIDs))
	decisions := decision.Evaluate(candidates, rules)
	heading := fmt.Sprintf("%s (%d) [profile: %s]", movie.Title, movie.Year, profile.Name)
	printReleaseDecisions(out, heading, decisions, formatCandidate)
	return nil
}

func printReleaseDecisions(out io.Writer, heading string, decisions []decision.Decision, format func(decision.Candidate) string) {
	accepted := decision.Rank(decisions)
	var rejected []decision.Decision
	for _, d := range decisions {
		if !d.Accepted() {
			rejected = append(rejected, d)
		}
	}

	fmt.Fprintf(out, "Releases for %s: %d found, %d accepted, %d rejected\n", heading, len(decisions), len(accepted), len(rejected))

	if len(accepted) > 0 {
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Accepted:")
		for i, d := range accepted {
			fmt.Fprintf(out, "%d. %s\n", i+1, format(d.Candidate))
		}
	}

	if len(rejected) > 0 {
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Rejected:")
		for _, d := range rejected {
			fmt.Fprintf(out, "- %s\n", format(d.Candidate))
			for _, reason := range d.Rejections {
				fmt.Fprintf(out, "  - %s\n", reason)
			}
		}
	}

	fmt.Fprintln(out)
	if len(accepted) == 0 {
		fmt.Fprintln(out, "No acceptable release found.")
		return
	}
	fmt.Fprintf(out, "Best: %s\n", format(accepted[0].Candidate))
}

func formatCandidate(candidate decision.Candidate) string {
	return fmt.Sprintf("%s | %s | %s | %d seeders",
		candidate.Result.Title,
		candidate.Quality,
		humanSize(candidate.Result.SizeBytes),
		candidate.Result.Seeders,
	)
}

const webFolder = "web/dist"

func cmdServe(ctx context.Context, lib *library.Library, address string) error {
	client, err := newTMDBClient()
	if err != nil {
		return err
	}
	var server *api.Server
	indexerClient, indexerErr := newIndexerClient()
	if indexerErr != nil {
		log.Printf("release search disabled: %v", indexerErr)
		server = api.NewServer(lib, client, nil)
	} else {
		server = api.NewServer(lib, client, indexerClient)
	}
	downloader, downloaderErr := newDownloadClient()
	libraryFolder, libraryFolderErr := moviesPath()
	var monitorDone chan struct{}
	switch {
	case downloaderErr != nil:
		log.Printf("download monitoring disabled: %v", downloaderErr)
	case libraryFolderErr != nil:
		log.Printf("download monitoring disabled: %v", libraryFolderErr)
	default:
		showsFolder, showsFolderErr := tvPath()
		if showsFolderErr != nil {
			log.Printf("episode importing disabled: %v", showsFolderErr)
		}
		booksFolder, booksFolderErr := booksPath()
		if booksFolderErr != nil {
			log.Printf("book importing disabled: %v", booksFolderErr)
		}
		lister := combinedLister{torrents: downloader}
		if usenet, err := newUsenetClient(); err == nil {
			lister.usenet = usenet
		}
		if paths, err := usenetPathMapping(); err != nil {
			log.Printf("SABnzbd path mapping disabled: %v", err)
		} else {
			lister.paths = paths
		}
		monitorDone = make(chan struct{})
		go func() {
			defer close(monitorDone)
			monitorDownloads(ctx, downloadCheckInterval, func() {
				if lister.usenet != nil {
					logUsenetFailures(lib, lister.usenet)
				}
				logDownloadCheck(lib, lister, libraryFolder)
				if showsFolderErr == nil {
					logEpisodeDownloadCheck(lib, lister, showsFolder)
				}
				if booksFolderErr == nil {
					logBookDownloadCheck(lib, lister, booksFolder)
				}
			})
		}()
		log.Printf("checking downloads every %s, importing to %s", downloadCheckInterval, libraryFolder)

		if showsFolderErr == nil {
			log.Printf("importing episodes to %s", showsFolder)
		}
		if booksFolderErr == nil {
			log.Printf("importing books to %s", booksFolder)
		}
	}
	switch {
	case indexerErr != nil:
		log.Printf("episode grabbing disabled: %v", indexerErr)
	case downloaderErr != nil:
		log.Printf("episode grabbing disabled: %v", downloaderErr)
	default:
		downloaders := withUsenet(downloader)
		server.EnableEpisodeGrabbing(indexerClient, downloaders)
		server.EnableBookGrabbing(indexerClient, downloaders)
	}

	bookClient, bookClientErr := newHardcoverClient()
	if bookClientErr != nil {
		log.Printf("book search disabled: %v", bookClientErr)
	} else {
		server.EnableBookCatalog(bookClient)
	}
	routes := http.NewServeMux()
	routes.Handle("/api/", server)
	routes.Handle("/", spaHandler(webFolder))
	httpServer := &http.Server{
		Addr:              address,
		Handler:           routes,
		ReadHeaderTimeout: 10 * time.Second,
	}

	shutdownFinished := make(chan struct{})
	go func() {
		defer close(shutdownFinished)
		<-ctx.Done()
		log.Println("shutting down...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutting down server: %v", err)
		}
	}()

	fmt.Printf("Listening on http://%s\n", address)
	err = httpServer.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-shutdownFinished
	if monitorDone != nil {
		<-monitorDone
	}
	return nil
}

func cmdList(out io.Writer, lib *library.Library) error {
	movies, err := lib.List()
	if err != nil {
		return fmt.Errorf("listing library movies: %w", err)
	}
	if len(movies) == 0 {
		fmt.Fprintln(out, "No movies in the library.")
		return nil
	}
	for _, m := range movies {
		fmt.Fprintf(out, "Movie: %s (%d), TMDB ID: %d, Added: %s, Monitored: %t\n", m.Title, m.Year, m.TMDBID, m.AddedOn.Format(time.RFC3339), m.Monitored)
	}
	return nil
}

func cmdAdd(out io.Writer, lib *library.Library, tmdbID int) error {
	client, err := newTMDBClient()
	if err != nil {
		return err
	}
	movie, err := client.GetMovie(tmdbID)
	if err != nil {
		return fmt.Errorf("getting movie from TMDB: %w", err)
	}
	if err := addMovieToLibrary(lib, movie); err != nil {
		return err
	}
	fmt.Fprintf(out, "Added movie: %s (%d) [TMDB ID: %d]\n", movie.Title, movie.Year(), movie.ID)
	return nil
}

func cmdRemove(out io.Writer, lib *library.Library, tmdbID int) error {
	err := lib.Remove(tmdbID)
	if err != nil {
		if errors.Is(err, library.ErrMovieNotFound) {
			return fmt.Errorf("movie %d not found in library", tmdbID)
		}
		return fmt.Errorf("removing movie from library: %w", err)
	}
	fmt.Fprintf(out, "Removed movie with TMDB ID: %d\n", tmdbID)
	return nil
}

func cmdSearch(out io.Writer, query string) error {
	client, err := newTMDBClient()
	if err != nil {
		return err
	}
	movies, err := client.SearchMovies(query)
	if err != nil {
		return fmt.Errorf("searching for movies: %w", err)
	}
	if len(movies) == 0 {
		fmt.Fprintf(out, "No movies found for query: %q\n", query)
		return nil
	}
	for _, movie := range movies {
		fmt.Fprintf(out, "- %d %s (%s)\n", movie.ID, movie.Title, movie.ReleaseDate)
	}
	return nil
}

func cmdIdentify(out io.Writer, releaseName string) error {
	client, err := newTMDBClient()
	if err != nil {
		return err
	}
	release := parser.ParseRelease(releaseName)
	movies, err := client.SearchMovies(release.Title)
	if err != nil {
		return fmt.Errorf("searching for movies: %w", err)
	}
	bestMatch, ok := identify.BestMatch(release, movies)
	if !ok {
		fmt.Fprintf(out, "No confident match for release: %q\n", releaseName)
		return nil
	}
	fmt.Fprintf(out, "Parsed: %s (%d)\n", release.Title, release.Year)
	fmt.Fprintf(out, "Matched: %s (%s) [TMDB ID: %d]\n", bestMatch.Title, bestMatch.ReleaseDate, bestMatch.ID)
	return nil
}

func cmdScan(out io.Writer, folder string, minimumSize int64) error {
	files, err := scanVideoFolder(folder, minimumSize)
	if err != nil {
		return fmt.Errorf("scanning video folder: %w", err)
	}
	if len(files) == 0 {
		fmt.Fprintf(out, "No video files found in %s\n", folder)
		return nil
	}
	fmt.Fprintf(out, "Found %d video files in %s (total size: %s):\n", len(files), folder, humanSize(totalSize(files)))
	for _, file := range files {
		fmt.Fprintf(out, "- %s (%s)\n", file.Name, humanSize(file.Size))
		printRelease(out, file.Release)
		fmt.Fprintln(out)
	}
	return nil
}
func addMovieToLibrary(lib *library.Library, movie tmdb.Movie) error {
	if err := lib.Add(tmdbToLibraryMovie(movie)); err != nil {
		if errors.Is(err, library.ErrAlreadyExists) {
			return fmt.Errorf("%s (%d) is already in your library", movie.Title, movie.Year())
		}
		return fmt.Errorf("adding movie to library: %w", err)
	}
	return nil
}

func tmdbToLibraryMovie(tmdbMovie tmdb.Movie) library.Movie {
	return library.Movie{
		TMDBID:    tmdbMovie.ID,
		Title:     tmdbMovie.Title,
		Year:      tmdbMovie.Year(),
		AddedOn:   time.Now(),
		Monitored: true,
	}
}

func cmdCheckDownloader(out io.Writer, client *qbittorrent.Client) error {
	err := client.Login()
	if err != nil {
		return fmt.Errorf("logging into qBittorrent: %w", err)
	}

	version, err := client.Version()
	if err != nil {
		return fmt.Errorf("getting qBittorrent version: %w", err)
	}

	fmt.Fprintf(out, "Connected to qBittorrent %s\n", version)
	return nil
}
