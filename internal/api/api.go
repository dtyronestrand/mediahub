package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
)

type movieResponse struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Year      int    `json:"year"`
	AddedOn   string `json:"added_on"`
	Monitored bool   `json:"monitored"`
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
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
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
			ID:        movie.TMDBID,
			Title:     movie.Title,
			Year:      movie.Year,
			AddedOn:   movie.AddedOn.Format(time.DateOnly),
			Monitored: movie.Monitored,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}
