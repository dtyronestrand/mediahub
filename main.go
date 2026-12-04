package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/dtyronestrand/mediahub/internal/identify"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

type Movie struct {
	Title     string
	Year      int
	Path      string
	Monitored bool
}

type VideoFile struct {
	Name    string
	Size    int64
	Release parser.Release
}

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

	flag.StringVar(&dbPath, "db", "mediahub.db", "Path to the SQLite database file")
	flag.IntVar(&addMovie, "add", 0, "Add a movie to the library by TMDB ID")
	flag.BoolVar(&listMovies, "list", false, "List all movies in the library")
	flag.IntVar(&removeMovie, "remove", 0, "Remove a movie from the library by TMDB ID")
	flag.Int64Var(&minimumSize, "m", 0, "Minimum file size in bytes to consider as a video")
	flag.StringVar(&parseName, "parse", "", "Parse a release name and print its fields")
	flag.StringVar(&searchMovie, "search", "", "Search for a movie title using TMDB API")
	flag.StringVar(&identifyMovie, "identify", "", "Identify a movie from a release name using TMDB API")
	flag.Parse()

	if parseName != "" {
		printRelease(parser.ParseRelease(parseName))
		return nil
	}
	lib, err := library.Open(dbPath)
	if err != nil {
		return fmt.Errorf("opening library: %w", err)
	}
	defer lib.Close()

	if listMovies {
		movies, err := lib.List()
		if err != nil {
			return fmt.Errorf("listing library movies: %w", err)
		}
		for _, m := range movies {
			fmt.Printf("Movie: %s (%d), TMDB ID: %d, Added: %s, Monitored: %t\n", m.Title, m.Year, m.TMDBID, m.AddedOn.Format(time.RFC3339), m.Monitored)
		}
		return nil
	}
	if addMovie != 0 {
		token, err := getToken()
		if err != nil {
			return err
		}
		client := tmdb.NewClient(token)
		movie, err := client.GetMovie(addMovie)
		if err != nil {
			return fmt.Errorf("getting movie from TMDB: %w", err)
		}
		err = lib.Add(tmdbToLibraryMovie(movie))
		if err != nil {
			return fmt.Errorf("adding movie to library: %w", err)
		}
		fmt.Printf("Added movie: %s (%d) [TMDB ID: %d]\n", movie.Title, movie.Year(), movie.ID)
		return nil
	}
	if removeMovie != 0 {
		err := lib.Remove(removeMovie)
		if err != nil {
			return fmt.Errorf("removing movie from library: %w", err)
		}
		fmt.Printf("Removed movie with TMDB ID: %d\n", removeMovie)
		return nil
	}
	if searchMovie != "" {
		token, err := getToken()
		if err != nil {
			return err
		}
		client := tmdb.NewClient(token)
		movies, err := client.SearchMovies(searchMovie)
		if err != nil {
			return fmt.Errorf("searching for movies: %w", err)
		}
		for _, movie := range movies {
			fmt.Printf("- %d %s (%s)\n", movie.ID, movie.Title, movie.ReleaseDate)
		}
		return nil
	}
	if identifyMovie != "" {
		token, err := getToken()
		if err != nil {
			return err
		}
		client := tmdb.NewClient(token)
		release := parser.ParseRelease(identifyMovie)
		movies, err := client.SearchMovies(release.Title)
		if err != nil {
			return fmt.Errorf("searching for movies: %w", err)
		}
		bestMatch, ok := identify.BestMatch(release, movies)
		if !ok {
			return fmt.Errorf("no confident match for %q", identifyMovie)
		}
		fmt.Printf("Parsed: %s (%d)\n", release.Title, release.Year)
		fmt.Printf("Matched: %s (%s) [TMDB %d]\n", bestMatch.Title, bestMatch.ReleaseDate, bestMatch.ID)
		return nil
	}
	if flag.NArg() != 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s [-m <min_size>] <video_folder>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "       %s -parse <release_name>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "       %s -search <movie_title>\n", os.Args[0])
		flag.PrintDefaults()
		return errors.New("expected a single <video_folder> argument")
	}

	videoFolder := flag.Arg(0)
	files, err := scanVideoFolder(videoFolder, minimumSize)
	if err != nil {
		return fmt.Errorf("scanning video folder %q: %w", videoFolder, err)
	}

	fmt.Printf("Found %d video files in %q\nTotal size: %s\n", len(files), videoFolder, humanSize(totalSize(files)))
	for _, file := range files {
		fmt.Printf("\n- %s (%s)\n", file.Name, humanSize(file.Size))
		printRelease(file.Release)
	}

	err = lib.Add(library.Movie{
		TMDBID:    12345,
		Title:     "Inception",
		Year:      2010,
		AddedOn:   time.Now(),
		Monitored: true,
	})
	if err != nil {
		return fmt.Errorf("adding movie to library: %w", err)
	}

	movies, err := lib.List()
	if err != nil {
		return fmt.Errorf("listing library movies: %w", err)
	}
	for _, m := range movies {
		fmt.Printf("Movie: %s (%d), TMDB ID: %d, Added: %s, Monitored: %t\n", m.Title, m.Year, m.TMDBID, m.AddedOn.Format(time.RFC3339), m.Monitored)
	}

	return nil
}

func printRelease(rel parser.Release) {
	year := ""
	if rel.Year != 0 {
		year = strconv.Itoa(rel.Year)
	}
	fmt.Printf("Title:      %s\n", rel.Title)
	fmt.Printf("Year:       %s\n", year)
	fmt.Printf("Resolution: %s\n", rel.Resolution)
	fmt.Printf("Source:     %s\n", rel.Source)
	fmt.Printf("Codec:      %s\n", rel.Codec)
	fmt.Printf("Group:      %s\n", rel.Group)
}
func totalSize(files []VideoFile) int64 {
	var total int64
	for _, file := range files {
		total += file.Size
	}
	return total
}

func (m *Movie) Describe() string {
	return fmt.Sprintf("%s (%d)", m.Title, m.Year)
}

func (m *Movie) Monitor() {
	m.Monitored = true

}

func (m *Movie) Unmonitor() {
	m.Monitored = false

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
func NewMovie(title, yearStr, path string) (*Movie, error) {
	if title == "" {
		return nil, errors.New("title cannot be empty")
	}
	year, err := parseYear(yearStr)
	if err != nil {
		return nil, fmt.Errorf("invalid year: %w", err)
	}
	if !parser.IsVideo(filepath.Ext(path)) {
		return nil, fmt.Errorf("file %q is not a recognized video format", path)
	}
	return &Movie{
		Title: title,
		Year:  year,
		Path:  path,
	}, nil
}

func parseYear(s string) (int, error) {
	year, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid year format: %w", err)
	}
	if year < 1888 {
		return 0, fmt.Errorf("year %d is before the first known film", year)
	}
	return year, nil
}

func monitored(movies []*Movie) []*Movie {
	var result []*Movie
	for _, m := range movies {
		if m != nil && m.Monitored {
			result = append(result, m)
		}
	}
	return result
}

func scanVideoFolder(folder string, minimumSize int64) ([]VideoFile, error) {
	var files []VideoFile
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == folder {
				return err
			}
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {

			return nil
		}
		if info.Size() < minimumSize {
			return nil
		}
		if !parser.IsVideo(filepath.Ext(d.Name())) {
			return nil
		}
		relPath, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		files = append(files, VideoFile{
			Name:    relPath,
			Size:    info.Size(),
			Release: parser.ParseRelease(d.Name()),
		})
		return nil
	})

	return files, err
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

func getToken() (string, error) {
	token := os.Getenv("TMDB_TOKEN")
	if token == "" {
		return "", errors.New("TMDB_TOKEN environment variable is not set")
	}
	return token, nil
}
