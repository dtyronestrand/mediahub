package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
)

type movieResponse struct {
	TMDBID    int       `json:"tmdbId"`
	Title     string    `json:"title"`
	Year      int       `json:"year"`
	AddedOn   time.Time `json:"addedOn"`
	Monitored bool      `json:"monitored"`
}

type Server struct {
	movieLibrary *library.Library
	mux          *http.ServeMux
}

func NewServer(movieLibrary *library.Library) *Server {
	s := &Server{
		movieLibrary: movieLibrary,
		mux:          http.NewServeMux(),
	}
	s.mux.HandleFunc("GET /api/movies", s.handleListMovies)
	s.mux.HandleFunc("DELETE /api/movies/{tmdbId}", s.handleDeleteMovie)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
func (s *Server) handleDeleteMovie(w http.ResponseWriter, r *http.Request) {
	// Extract the TMDB ID from the URL path
	tmdbIDStr := r.URL.Path[len("/api/movies/"):]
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
		response = append(response, movieResponse{
			TMDBID:    movie.TMDBID,
			Title:     movie.Title,
			Year:      movie.Year,
			AddedOn:   movie.AddedOn,
			Monitored: movie.Monitored,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}
