package api

import (
	"encoding/json"
	"log"
	"net/http"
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
