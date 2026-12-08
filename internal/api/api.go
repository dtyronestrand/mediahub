package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

type movieFetcher interface {
	GetMovie(movieID int) (tmdb.Movie, error)
	SearchMovies(searchTerm string) ([]tmdb.Movie, error)
}

type releaseSearcher interface {
	Search(query string) ([]indexer.SearchResult, error)
}

type movieResponse struct {
	TMDBID    int       `json:"tmdbId"`
	Title     string    `json:"title"`
	Year      int       `json:"year"`
	AddedOn   time.Time `json:"addedOn"`
	Monitored bool      `json:"monitored"`
}
type searchResultResponse struct {
	TMDBID    int    `json:"tmdbId"`
	Title     string `json:"title"`
	Year      int    `json:"year"`
	InLibrary bool   `json:"inLibrary"`
}

type releaseResponse struct {
	Title       string    `json:"title"`
	GUID        string    `json:"guid"`
	SizeBytes   int64     `json:"sizeBytes"`
	PublishedAt time.Time `json:"publishedAt"`
	Seeders     int       `json:"seeders"`
	Peers       int       `json:"peers"`
	Resolution  string    `json:"resolution"`
	Source      string    `json:"source"`
	Codecs      string    `json:"codecs"`
	Group       string    `json:"group"`
}
type Server struct {
	releaseSearcher releaseSearcher
	movieLibrary    *library.Library
	fetcher         movieFetcher
	mux             *http.ServeMux
}

type addMovieRequest struct {
	TMDBID int `json:"tmdbId"`
}

func NewServer(movieLibrary *library.Library, fetcher movieFetcher, searcher releaseSearcher) *Server {
	s := &Server{
		movieLibrary:    movieLibrary,
		fetcher:         fetcher,
		releaseSearcher: searcher,
		mux:             http.NewServeMux(),
	}
	s.mux.HandleFunc("GET /api/movies", s.handleListMovies)
	s.mux.HandleFunc("DELETE /api/movies/{tmdbId}", s.handleDeleteMovie)
	s.mux.HandleFunc("POST /api/movies", s.handleAddMovie)
	s.mux.HandleFunc("GET /api/search", s.handleSearchMovies)
	s.mux.HandleFunc("GET /api/movies/{tmdbId}/releases", s.handleSearchReleases)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
func (s *Server) handleDeleteMovie(w http.ResponseWriter, r *http.Request) {
	// Extract the TMDB ID from the URL path
	tmdbIDStr := r.PathValue("tmdbId")
	tmdbID, err := strconv.Atoi(tmdbIDStr)
	if err != nil {
		http.Error(w, "Invalid TMDB ID", http.StatusBadRequest)
		return
	}

	// Attempt to remove the movie from the library
	err = s.movieLibrary.Remove(tmdbID)
	if errors.Is(err, library.ErrMovieNotFound) {
		http.Error(w, "Movie not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("removing movie: %v", err)
		http.Error(w, "Failed to remove movie", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent) // 204 No Content
}

func (s *Server) handleListMovies(w http.ResponseWriter, r *http.Request) {
	movies, err := s.movieLibrary.List()
	if err != nil {
		log.Printf("listing movies: %v", err)
		http.Error(w, "Failed to list movies", http.StatusInternalServerError)
		return
	}

	response := make([]movieResponse, 0, len(movies))
	for _, movie := range movies {
		response = append(response, toMovieResponse(movie))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}

func (s *Server) handleAddMovie(w http.ResponseWriter, r *http.Request) {
	var body addMovieRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `request body must be JSON like {"tmdbId": 12345}`, http.StatusBadRequest)
		return
	}
	if body.TMDBID <= 0 {
		http.Error(w, "TMDB ID must be a positive number", http.StatusBadRequest)
		return
	}

	var tmdbMovie tmdb.Movie
	var err error
	tmdbMovie, err = s.fetcher.GetMovie(body.TMDBID)
	if errors.Is(err, tmdb.ErrMovieNotFound) {
		http.Error(w, "Movie not found in TMDB", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("fetching movie %d: %v", body.TMDBID, err)
		http.Error(w, "Failed to fetch movie", http.StatusBadGateway)
		return
	}

	var movie library.Movie = library.Movie{
		TMDBID:    tmdbMovie.ID,
		Title:     tmdbMovie.Title,
		Year:      tmdbMovie.Year(),
		AddedOn:   time.Now().UTC(),
		Monitored: true,
	}

	err = s.movieLibrary.Add(movie)
	if errors.Is(err, library.ErrAlreadyExists) {
		http.Error(w, "Movie already exists in the library", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("adding movie %d: %v", body.TMDBID, err)
		http.Error(w, "Failed to add movie", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(toMovieResponse(movie)); err != nil {
		log.Printf("writing response: %v", err)
	}
}
func (s *Server) handleSearchMovies(w http.ResponseWriter, r *http.Request) {
	var searchTerm string = r.URL.Query().Get("q")
	if strings.TrimSpace(searchTerm) == "" {
		http.Error(w, "Missing search query parameter", http.StatusBadRequest)
		return
	}
	tmdbMovies, err := s.fetcher.SearchMovies(searchTerm)
	if err != nil {
		log.Printf("searching movies: %v", err)
		http.Error(w, "Failed to search movies", http.StatusBadGateway)
		return
	}

	var savedMovies []library.Movie
	savedMovies, err = s.movieLibrary.List()
	if err != nil {
		log.Printf("listing saved movies: %v", err)
		http.Error(w, "Failed to list saved movies", http.StatusInternalServerError)
		return
	}
	var savedIDs map[int]bool = make(map[int]bool, len(savedMovies))
	for _, movie := range savedMovies {
		savedIDs[movie.TMDBID] = true
	}

	var response []searchResultResponse = make([]searchResultResponse, 0, len(tmdbMovies))
	for _, tmdbMovie := range tmdbMovies {
		response = append(response, searchResultResponse{
			TMDBID:    tmdbMovie.ID,
			Title:     tmdbMovie.Title,
			Year:      tmdbMovie.Year(),
			InLibrary: savedIDs[tmdbMovie.ID],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}

func (s *Server) handleSearchReleases(w http.ResponseWriter, r *http.Request) {
	tmdbIDStr := r.PathValue("tmdbId")
	tmdbID, err := strconv.Atoi(tmdbIDStr)
	if err != nil {
		http.Error(w, "Invalid TMDB ID", http.StatusBadRequest)
		return
	}
	if s.releaseSearcher == nil {

		http.Error(w, "Release search is not configured", http.StatusServiceUnavailable)
		return
	}

	movie, err := s.movieLibrary.Get(tmdbID)
	if errors.Is(err, library.ErrMovieNotFound) {
		http.Error(w, "Movie not found in library", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("getting movie %d: %v", tmdbID, err)
		http.Error(w, "Failed to get movie", http.StatusInternalServerError)
		return
	}

	releases, err := s.releaseSearcher.Search(movie.SearchQuery())
	if err != nil {
		log.Printf("searching releases for movie %d: %v", tmdbID, err)
		http.Error(w, "Failed to search releases", http.StatusBadGateway)
		return
	}

	response := make([]releaseResponse, 0, len(releases))
	for _, release := range releases {
		parsed := parser.ParseRelease(release.Title)
		response = append(response, releaseResponse{
			Title:       release.Title,
			GUID:        release.GUID,
			Resolution:  parsed.Resolution,
			Source:      parsed.Source,
			Codecs:      parsed.Codec,
			Group:       parsed.Group,
			SizeBytes:   release.SizeBytes,
			PublishedAt: release.PublishedAt,
			Seeders:     release.Seeders,
			Peers:       release.Peers,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}
func toMovieResponse(movie library.Movie) movieResponse {
	return movieResponse{
		TMDBID:    movie.TMDBID,
		Title:     movie.Title,
		Year:      movie.Year,
		AddedOn:   movie.AddedOn,
		Monitored: movie.Monitored,
	}
}
