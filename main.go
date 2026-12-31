package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/dtyronestrand/mediahub/internal/library"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	var minimumSize int64
	var parseName string
	var searchMovie string
	var identifyMovie string
	var addMovie int
	var dbPath string
	var listMovies bool
	var removeMovie int
	var serve bool
	var addr string
	var releases int
	var checkDownloader bool
	var grab int
	var showDownloads bool
	var addShow int
	var listShows bool
	var episodeReleases int
	var season int
	var episode int
	var grabEpisode int
	var searchShow string
	var searchBook string
	var addBook int
	var listBooks bool
	var bookReleases int
	var grabBook int
	var refreshTitles int
	flag.IntVar(&releases, "releases", 0, "TMDB ID of a movie to fetch releases for")
	flag.StringVar(&addr, "addr", "localhost:8080", "Address to listen on for the API server")
	flag.BoolVar(&serve, "serve", false, "Start the API server")
	flag.StringVar(&dbPath, "db", "mediahub.db", "Path to the SQLite database file")
	flag.IntVar(&addMovie, "add", 0, "Add a movie to the library by TMDB ID")
	flag.BoolVar(&listMovies, "list", false, "List all movies in the library")
	flag.IntVar(&removeMovie, "remove", 0, "Remove a movie from the library by TMDB ID")
	flag.Int64Var(&minimumSize, "m", 0, "Minimum file size in bytes to consider as a video")
	flag.StringVar(&parseName, "parse", "", "Parse a release name and print its fields")
	flag.StringVar(&searchMovie, "search", "", "Search for a movie title using TMDB API")
	flag.StringVar(&identifyMovie, "identify", "", "Identify a movie from a release name using TMDB API")
	flag.BoolVar(&checkDownloader, "check-downloader", false, "Check if the downloader is running and authenticated")
	flag.IntVar(&grab, "grab", 0, "Grab a release for a movie by TMDB ID")
	flag.BoolVar(&showDownloads, "downloads", false, "Show in-progress downloads and their progress in qbittorrent")
	flag.IntVar(&addShow, "add-show", 0, "Add a show to the library by TMDB ID")
	flag.BoolVar(&listShows, "list-shows", false, "List all shows in the library")
	flag.IntVar(&episodeReleases, "episode-releases", 0, "TMDB ID of a show to fetch episode releases for")
	flag.IntVar(&season, "season", -1, "Season number (0 for specials)")
	flag.IntVar(&episode, "episode", 0, "Episode number")
	flag.IntVar(&grabEpisode, "grab-episode", 0, "TMDB ID of a show to grab an episode for (use with -season and -episode)")
	flag.StringVar(&searchShow, "search-show", "", "Search for a show title using TMDB API")
	flag.StringVar(&searchBook, "search-book", "", "Search for a book title using the Hardcover API")
	flag.IntVar(&addBook, "add-book", 0, "Add a book to the library by Hardcover ID")
	flag.BoolVar(&listBooks, "list-books", false, "List all books in the library")
	flag.IntVar(&bookReleases, "book-releases", 0, "Hardcover ID of a book to fetch releases for")
	flag.IntVar(&grabBook, "grab-book", 0, "Hardcover ID of a book to grab a release for")
	flag.IntVar(&refreshTitles, "refresh-titles", 0, "Fetch and save a show's alternate titles from TMDB by TMDB ID")
	flag.Parse()

	if parseName != "" {
		return cmdParse(os.Stdout, parseName)
	}
	lib, err := library.Open(dbPath)
	if err != nil {
		return fmt.Errorf("opening library: %w", err)
	}
	defer lib.Close()
	switch {
	case listMovies:
		return cmdList(os.Stdout, lib)
	case addMovie != 0:
		return cmdAdd(os.Stdout, lib, addMovie)
	case listShows:
		return cmdListShows(os.Stdout, lib)
	case addShow != 0:
		client, err := newTMDBClient()
		if err != nil {
			return err
		}
		return cmdAddShow(os.Stdout, lib, client, addShow)
	case removeMovie != 0:
		return cmdRemove(os.Stdout, lib, removeMovie)
	case refreshTitles != 0:
		client, err := newTMDBClient()
		if err != nil {
			return err
		}
		return cmdRefreshTitles(os.Stdout, lib, client, refreshTitles)
	case serve:
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return cmdServe(ctx, lib, addr)
	case searchShow != "":
		client, err := newTMDBClient()
		if err != nil {
			return err
		}
		return cmdSearchShow(os.Stdout, client, searchShow)
	case listBooks:
		return cmdListBooks(os.Stdout, lib)
	case addBook != 0:
		client, err := newHardcoverClient()
		if err != nil {
			return err
		}
		return cmdAddBook(os.Stdout, lib, client, addBook)
	case grabBook != 0:
		searcher, err := newIndexerClient()
		if err != nil {
			return fmt.Errorf("creating indexer client: %w", err)
		}
		downloader, err := newDownloadClient()
		if err != nil {
			return fmt.Errorf("creating download client: %w", err)
		}
		return cmdGrabBook(os.Stdout, lib, searcher, withUsenet(downloader), grabBook)
	case bookReleases != 0:
		searcher, err := newIndexerClient()
		if err != nil {
			return fmt.Errorf("creating indexer client: %w", err)
		}
		return cmdBookReleases(os.Stdout, lib, searcher, bookReleases)
	case searchBook != "":
		client, err := newHardcoverClient()
		if err != nil {
			return err
		}
		return cmdSearchBook(os.Stdout, client, searchBook)
	case searchMovie != "":
		return cmdSearch(os.Stdout, searchMovie)
	case identifyMovie != "":
		return cmdIdentify(os.Stdout, identifyMovie)
	case grab != 0:
		searcher, err := newIndexerClient()
		if err != nil {
			return fmt.Errorf("creating indexer client: %w", err)
		}
		downloader, err := newDownloadClient()
		if err != nil {
			return fmt.Errorf("creating download client: %w", err)
		}
		return cmdGrab(os.Stdout, lib, searcher, withUsenet(downloader), grab)
	case grabEpisode != 0:
		if season < 0 || episode < 1 {
			return errors.New("-grab-episode needs -season (0 or more) and -episode (1 or more)")
		}
		searcher, err := newIndexerClient()
		if err != nil {
			return fmt.Errorf("creating indexer client: %w", err)
		}
		downloader, err := newDownloadClient()
		if err != nil {
			return fmt.Errorf("creating download client: %w", err)
		}
		return cmdGrabEpisode(os.Stdout, lib, searcher, withUsenet(downloader), grabEpisode, season, episode)
	case episodeReleases != 0:
		if season < 0 || episode < 1 {
			return errors.New("-episode-releases needs -season (0 or more) and -episode (1 or more)")
		}
		searcher, err := newIndexerClient()
		if err != nil {
			return fmt.Errorf("creating indexer client: %w", err)
		}
		return cmdEpisodeReleases(os.Stdout, lib, searcher, episodeReleases, season, episode)
	case releases != 0:
		searcher, err := newIndexerClient()
		if err != nil {
			return fmt.Errorf("creating indexer client: %w", err)
		}
		return cmdReleases(os.Stdout, lib, searcher, releases)
	case showDownloads:
		client, err := newDownloadClient()
		if err != nil {
			return fmt.Errorf("creating download client: %w", err)
		}
		return cmdDownloads(os.Stdout, lib, client)
	case checkDownloader:
		client, err := newDownloadClient()
		if err != nil {
			return fmt.Errorf("creating download client: %w", err)
		}
		return cmdCheckDownloader(os.Stdout, client)
	case flag.NArg() == 1:
		return cmdScan(os.Stdout, flag.Arg(0), minimumSize)

	default:
		fmt.Fprintf(os.Stderr, "Usage: %s [-m <min_size>] <video_folder>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "       %s -parse <release_name>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "       %s -search <movie_title>\n", os.Args[0])
		flag.PrintDefaults()
		return errors.New("expected a single <video_folder> argument")
	}

}
