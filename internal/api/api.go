package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dtyronestrand/mediahub/internal/decision"
	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/quality"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

type movieFetcher interface {
	GetMovie(movieID int) (tmdb.Movie, error)
	SearchMovies(searchTerm string) ([]tmdb.Movie, error)
	SearchShows(searchTerm string) ([]tmdb.Show, error)
	GetShowWithEpisodes(showID int) (tmdb.Show, []tmdb.Episode, error)
}

type releaseSearcher interface {
	Search(query string) ([]indexer.SearchResult, error)
}

type movieResponse struct {
	TMDBID    int                `json:"tmdbId"`
	Title     string             `json:"title"`
	Year      int                `json:"year"`
	AddedOn   time.Time          `json:"addedOn"`
	Monitored bool               `json:"monitored"`
	File      *movieFileResponse `json:"file"`
}
type downloadResponse struct {
	ID           int       `json:"id"`
	TMDBID       int       `json:"tmdbId"`
	ReleaseTitle string    `json:"releaseTitle"`
	Quality      string    `json:"quality"`
	SizeBytes    int64     `json:"sizeBytes"`
	GrabbedAt    time.Time `json:"grabbedAt"`
}
type movieFileResponse struct {
	Path       string    `json:"path"`
	Quality    string    `json:"quality"`
	SizeBytes  int64     `json:"sizeBytes"`
	ImportedAt time.Time `json:"importedAt"`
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
	Codec       string    `json:"codec"`
	Group       string    `json:"group"`
	Quality     string    `json:"quality"`
	Rejections  []string  `json:"rejections,omitempty"`
}

type releaseDecisionResponse struct {
	Profile  string            `json:"profile"`
	Accepted []releaseResponse `json:"accepted"`
	Rejected []releaseResponse `json:"rejected"`
	Best     *releaseResponse  `json:"best"`
}
type Server struct {
	releaseSearcher releaseSearcher
	movieLibrary    *library.Library
	fetcher         movieFetcher
	mux             *http.ServeMux
	episodeSearcher grab.Searcher
	downloader      grab.Adder
	bookCatalog     bookCatalog
	bookSearcher    grab.BookSearcher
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
	s.mux.HandleFunc("GET /api/downloads", s.handleListDownloads)
	s.mux.HandleFunc("GET /api/shows", s.handleListShows)
	s.mux.HandleFunc("GET /api/shows/search", s.handleSearchShows)
	s.mux.HandleFunc("POST /api/shows", s.handleAddShow)
	s.mux.HandleFunc("GET /api/shows/{tmdbId}", s.handleGetShow)
	s.mux.HandleFunc("GET /api/episode-downloads", s.handleListEpisodeDownloads)
	s.mux.HandleFunc("POST /api/shows/{tmdbId}/seasons/{season}/episodes/{episode}/grab", s.handleGrabEpisode)
	s.mux.HandleFunc("GET /api/books", s.handleListBooks)
	s.mux.HandleFunc("GET /api/books/search", s.handleSearchBooks)
	s.mux.HandleFunc("POST /api/books", s.handleAddBook)
	s.mux.HandleFunc("GET /api/book-downloads", s.handleListBookDownloads)
	s.mux.HandleFunc("POST /api/books/{hardcoverId}/grab", s.handleGrabBook)
	return s
}

func (s *Server) EnableEpisodeGrabbing(searcher grab.Searcher, downloader grab.Adder) {
	s.episodeSearcher = searcher
	s.downloader = downloader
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
	movies, err := s.movieLibrary.ListWithFiles()
	if err != nil {
		log.Printf("listing movies: %v", err)
		http.Error(w, "Failed to list movies", http.StatusInternalServerError)
		return
	}

	response := make([]movieResponse, 0, len(movies))
	for _, entry := range movies {
		movieJSON := toMovieResponse(entry.Movie)
		if entry.File != nil {
			movieJSON.File = &movieFileResponse{
				Path:       entry.File.Path,
				Quality:    entry.File.Quality,
				SizeBytes:  entry.File.SizeBytes,
				ImportedAt: entry.File.ImportedAt,
			}
		}
		response = append(response, movieJSON)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}

func (s *Server) handleAddMovie(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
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
	failedGUIDs, err := s.movieLibrary.FailedMovieGUIDs(movie.TMDBID)
	if err != nil {
		log.Printf("checking for failed downloads: %v", err)
		http.Error(w, "Failed to check previous downloads", http.StatusInternalServerError)
		return
	}
	candidates := decision.NewCandidates(releases)
	profile := quality.DefaultProfile()
	rules := decision.MovieRules(movie, profile, decision.DefaultLimits())
	rules = append(rules, decision.NotPreviouslyFailed(failedGUIDs))
	decisions := decision.Evaluate(candidates, rules)
	response := releaseDecisionResponse{
		Profile:  profile.Name,
		Accepted: make([]releaseResponse, 0),
		Rejected: make([]releaseResponse, 0),
		Best:     nil,
	}
	for _, rankedDecision := range decision.Rank(decisions) {
		response.Accepted = append(response.Accepted, toReleaseResponse(rankedDecision))

	}
	for _, rejectedDecision := range decisions {
		if !rejectedDecision.Accepted() {
			response.Rejected = append(response.Rejected, toReleaseResponse(rejectedDecision))
		}
	}
	if best, ok := decision.Best(decisions); ok {
		bestResponse := toReleaseResponse(best)
		response.Best = &bestResponse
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

func toReleaseResponse(d decision.Decision) releaseResponse {
	return releaseResponse{
		Title:       d.Candidate.Result.Title,
		GUID:        d.Candidate.Result.GUID,
		SizeBytes:   d.Candidate.Result.SizeBytes,
		PublishedAt: d.Candidate.Result.PublishedAt,
		Seeders:     d.Candidate.Result.Seeders,
		Peers:       d.Candidate.Result.Peers,
		Resolution:  d.Candidate.Release.Resolution,
		Source:      d.Candidate.Release.Source,
		Codec:       d.Candidate.Release.Codec,
		Group:       d.Candidate.Release.Group,
		Quality:     d.Candidate.Quality.String(),
		Rejections:  d.Rejections,
	}
}

func (s *Server) handleListDownloads(w http.ResponseWriter, r *http.Request) {
	downloads, err := s.movieLibrary.ActiveDownloads()
	if err != nil {
		log.Printf("listing active downloads: %v", err)
		http.Error(w, "Failed to list downloads", http.StatusInternalServerError)
		return
	}
	response := make([]downloadResponse, 0, len(downloads))
	for _, download := range downloads {
		response = append(response, downloadResponse{
			ID:           download.ID,
			TMDBID:       download.TMDBID,
			ReleaseTitle: download.ReleaseTitle,
			Quality:      download.Quality,
			SizeBytes:    download.SizeBytes,
			GrabbedAt:    download.GrabbedAt,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}
