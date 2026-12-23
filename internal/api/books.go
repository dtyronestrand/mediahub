package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
)

type bookResponse struct {
	HardcoverID int       `json:"hardcoverId"`
	Title       string    `json:"title"`
	Subtitle    string    `json:"subtitle"`
	Authors     []string  `json:"authors"`
	Year        int       `json:"year"`
	AddedOn     time.Time `json:"addedOn"`
	Monitored   bool      `json:"monitored"`
	OnDisk      bool      `json:"onDisk"`
	Format      string    `json:"format,omitempty"`
}

func toBookResponse(book library.Book, files map[int]library.BookFile) bookResponse {
	authors := book.Authors
	if authors == nil {
		authors = []string{}
	}
	file, onDisk := files[book.HardcoverID]
	return bookResponse{
		HardcoverID: book.HardcoverID,
		Title:       book.Title,
		Subtitle:    book.Subtitle,
		Authors:     authors,
		Year:        book.Year,
		AddedOn:     book.AddedOn,
		Monitored:   book.Monitored,
		OnDisk:      onDisk,
		Format:      file.Format,
	}
}

func (s *Server) handleListBooks(w http.ResponseWriter, r *http.Request) {
	books, err := s.movieLibrary.ListBooks()
	if err != nil {
		log.Printf("listing books: %v", err)
		http.Error(w, "Failed to list books", http.StatusInternalServerError)
		return
	}
	files, err := s.movieLibrary.BookFiles()
	if err != nil {
		log.Printf("listing book files: %v", err)
		http.Error(w, "Failed to list books", http.StatusInternalServerError)
		return
	}

	response := make([]bookResponse, 0, len(books))
	for _, book := range books {
		response = append(response, toBookResponse(book, files))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}
