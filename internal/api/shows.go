package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

type showResponse struct {
	TMDBID    int       `json:"tmdbId"`
	Title     string    `json:"title"`
	Year      int       `json:"year"`
	AddedOn   time.Time `json:"addedOn"`
	Monitored bool      `json:"monitored"`
}

func (s *Server) handleListShows(w http.ResponseWriter, r *http.Request) {
	shows, err := s.movieLibrary.ListShows()
	if err != nil {
		log.Printf("listing shows: %v", err)
		http.Error(w, "Failed to list shows", http.StatusInternalServerError)
		return
	}
	response := make([]showResponse, 0, len(shows))
	for _, show := range shows {
		response = append(response, showResponse{
			TMDBID:    show.TMDBID,
			Title:     show.Title,
			Year:      show.Year,
			AddedOn:   show.AddedOn,
			Monitored: show.Monitored,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}

}

func (s *Server) handleSearchShows(w http.ResponseWriter, r *http.Request) {
	searchTerm := r.URL.Query().Get("q")
	if strings.TrimSpace(searchTerm) == "" {
		http.Error(w, "Missing search query parameter", http.StatusBadRequest)
		return
	}
	tmdbShows, err := s.fetcher.SearchShows(searchTerm)
	if err != nil {
		log.Printf("searching shows: %v", err)
		http.Error(w, "failed to search shows", http.StatusBadGateway)
		return
	}
	savedShows, err := s.movieLibrary.ListShows()
	if err != nil {
		log.Printf("listing saved shows: %v", err)
		http.Error(w, "failed to list saved shows", http.StatusInternalServerError)
		return
	}
	savedIDs := make(map[int]bool, len(savedShows))
	for _, show := range savedShows {
		savedIDs[show.TMDBID] = true
	}
	response := make([]searchResultResponse, 0, len(tmdbShows))
	for _, tmdbShow := range tmdbShows {
		response = append(response, searchResultResponse{
			TMDBID:    tmdbShow.ID,
			Title:     tmdbShow.Name,
			Year:      tmdbShow.Year(),
			InLibrary: savedIDs[tmdbShow.ID],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}
