package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/hardcover"
	"github.com/dtyronestrand/mediahub/internal/library"
)

type bookCatalog interface {
	SearchBooks(searchTerm string) ([]hardcover.Book, error)
	GetBook(bookID int) (hardcover.Book, error)
}

func (s *Server) EnableBookCatalog(catalog bookCatalog) {
	s.bookCatalog = catalog
}

type bookSearchResultResponse struct {
	HardcoverID int      `json:"hardcoverId"`
	Title       string   `json:"title"`
	Subtitle    string   `json:"subtitle"`
	Authors     []string `json:"authors"`
	Year        int      `json:"year"`
	HasEbook    bool     `json:"hasEbook"`
	InLibrary   bool     `json:"inLibrary"`
}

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

func (s *Server) handleSearchBooks(w http.ResponseWriter, r *http.Request) {
	if s.bookCatalog == nil {
		http.Error(w, "Book search is not configured", http.StatusServiceUnavailable)
		return
	}
	searchTerm := r.URL.Query().Get("q")
	if strings.TrimSpace(searchTerm) == "" {
		http.Error(w, "Missing search query parameter", http.StatusBadRequest)
		return
	}
	found, err := s.bookCatalog.SearchBooks(searchTerm)
	if err != nil {
		log.Printf("searching books: %v", err)
		http.Error(w, "Failed to search books", http.StatusBadGateway)
		return
	}
	savedBooks, err := s.movieLibrary.ListBooks()
	if err != nil {
		log.Printf("listing saved books: %v", err)
		http.Error(w, "Failed to search books", http.StatusInternalServerError)
		return
	}
	savedIDs := make(map[int]bool, len(savedBooks))
	for _, book := range savedBooks {
		savedIDs[book.HardcoverID] = true
	}
	response := make([]bookSearchResultResponse, 0, len(found))
	for _, book := range found {
		authors := book.AuthorNames
		if authors == nil {
			authors = []string{}
		}
		response = append(response, bookSearchResultResponse{
			HardcoverID: book.ID,
			Title:       book.Title,
			Subtitle:    book.Subtitle,
			Authors:     authors,
			Year:        book.ReleaseYear,
			HasEbook:    book.HasEbook,
			InLibrary:   savedIDs[book.ID],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}

type addBookRequest struct {
	HardcoverID int `json:"hardcoverId"`
}

func (s *Server) handleAddBook(w http.ResponseWriter, r *http.Request) {
	if s.bookCatalog == nil {
		http.Error(w, "Book search is not configured", http.StatusServiceUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var body addBookRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `request body must be JSON like {"hardcoverId": 427578}`, http.StatusBadRequest)
		return
	}
	if body.HardcoverID <= 0 {
		http.Error(w, "HardcoverID must be a positive number", http.StatusBadRequest)
		return
	}

	hardcoverBook, err := s.bookCatalog.GetBook(body.HardcoverID)
	if errors.Is(err, hardcover.ErrBookNotFound) {
		http.Error(w, "Book not found on Hardcover", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("fetching book %d: %v", body.HardcoverID, err)
		http.Error(w, "Failed to fetch book", http.StatusBadGateway)
		return
	}

	book := library.BookFromHardcover(hardcoverBook)
	err = s.movieLibrary.AddBook(book)
	if errors.Is(err, library.ErrBookAlreadyExists) {
		http.Error(w, "Book already exists in the library", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("adding book %d: %v", body.HardcoverID, err)
		http.Error(w, "Failed to add book", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(toBookResponse(book, nil)); err != nil {
		log.Printf("writing response: %v", err)
	}
}

type bookDownloadResponse struct {
	ID              int       `json:"id"`
	BookHardcoverID int       `json:"bookHardcoverId"`
	BookTitle       string    `json:"bookTitle"`
	ReleaseTitle    string    `json:"releaseTitle"`
	SizeBytes       int64     `json:"sizeBytes"`
	GrabbedAt       time.Time `json:"grabbedAt"`
}

func toBookDownloadResponse(download library.BookDownload, bookTitle string) bookDownloadResponse {
	return bookDownloadResponse{
		ID:              download.ID,
		BookHardcoverID: download.BookHardcoverID,
		BookTitle:       bookTitle,
		ReleaseTitle:    download.ReleaseTitle,
		SizeBytes:       download.SizeBytes,
		GrabbedAt:       download.GrabbedAt,
	}

}

func (s *Server) handleListBookDownloads(w http.ResponseWriter, r *http.Request) {
	downloads, err := s.movieLibrary.ActiveBookDownloads()
	if err != nil {
		log.Printf("listing book downloads: %v", err)
		http.Error(w, "Failed to list book downloads", http.StatusInternalServerError)
		return
	}
	books, err := s.movieLibrary.ListBooks()
	if err != nil {
		log.Printf("listing books for downloads: %v", err)
		http.Error(w, "Failed to list book downloads", http.StatusInternalServerError)
		return
	}
	titles := make(map[int]string, len(books))
	for _, book := range books {
		titles[book.HardcoverID] = book.Title
	}

	response := make([]bookDownloadResponse, 0, len(downloads))
	for _, download := range downloads {

		response = append(response, toBookDownloadResponse(download, titles[download.BookHardcoverID]))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}

func (s *Server) EnableBookGrabbing(searcher grab.BookSearcher, downloader grab.Adder) {
	s.bookSearcher = searcher
	s.downloader = downloader
}

func (s *Server) handleGrabBook(w http.ResponseWriter, r *http.Request) {
	if s.bookSearcher == nil || s.downloader == nil {
		http.Error(w, "Book grabbing is not configured", http.StatusServiceUnavailable)
		return
	}
	hardcoverID, err := strconv.Atoi(r.PathValue("hardcoverId"))
	if err != nil {
		http.Error(w, "Invalid Hardcover ID", http.StatusBadRequest)
		return
	}

	result, err := grab.Book(s.movieLibrary, s.bookSearcher, s.downloader, hardcoverID)

	var already *grab.AlreadyDownloadingError
	var noRelease *grab.NoAcceptableReleaseError
	switch {
	case errors.Is(err, library.ErrBookNotFound):
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	case errors.As(err, &already):
		http.Error(w, "Already downloading: "+already.ReleaseTitle, http.StatusConflict)
		return
	case errors.As(err, &noRelease):
		http.Error(w, "No acceptable release found", http.StatusNotFound)
		return
	case err != nil:
		log.Printf("grabbing book %d: %v", hardcoverID, err)
		http.Error(w, "Grab failed", http.StatusBadGateway)
		return
	}
	book, err := s.movieLibrary.GetBook(hardcoverID)
	if err != nil {
		log.Printf("reading book %d after grab: %v", hardcoverID, err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(toBookDownloadResponse(result.Download, book.Title)); err != nil {
		log.Printf("writing response: %v", err)
	}
}
