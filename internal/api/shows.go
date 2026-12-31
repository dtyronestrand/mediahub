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
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/quality"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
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

type addShowRequest struct {
	TMDBID int `json:"tmdbId"`
}

func (s *Server) handleAddShow(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var body addShowRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, `request body must be JSON like {"tmdbId": 12345}`, http.StatusBadRequest)
		return
	}
	if body.TMDBID <= 0 {
		http.Error(w, "TMDB ID must be a positive number", http.StatusBadRequest)
		return
	}

	tmdbShow, tmdbEpisodes, err := s.fetcher.GetShowWithEpisodes(body.TMDBID)
	if errors.Is(err, tmdb.ErrShowNotFound) {
		http.Error(w, "Show not found on TMDB", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("fetching show %d: %v", body.TMDBID, err)
		http.Error(w, "Failed to fetch show", http.StatusBadGateway)
		return
	}

	show := library.ShowFromTMDB(tmdbShow)

	episodes := library.EpisodesFromTMDB(tmdbEpisodes)

	err = s.movieLibrary.AddShow(show, episodes)
	if errors.Is(err, library.ErrShowAlreadyExists) {
		http.Error(w, "Show already exists in the library", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("adding show %d: %v", body.TMDBID, err)
		http.Error(w, "Failed to add show", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	showResponse := showResponse{
		TMDBID:    show.TMDBID,
		Title:     show.Title,
		Year:      show.Year,
		AddedOn:   show.AddedOn,
		Monitored: show.Monitored,
	}
	if err := json.NewEncoder(w).Encode(showResponse); err != nil {
		log.Printf("writing response: %v", err)
	}
}

type episodeFileResponse struct {
	Path       string    `json:"path"`
	Quality    string    `json:"quality"`
	SizeBytes  int64     `json:"sizeBytes"`
	ImportedAt time.Time `json:"importedAt"`
}

type episodeResponse struct {
	EpisodeNumber int                  `json:"episodeNumber"`
	Title         string               `json:"title"`
	AirDate       string               `json:"airDate"`
	Monitored     bool                 `json:"monitored"`
	File          *episodeFileResponse `json:"file"`
}

type seasonResponse struct {
	SeasonNumber int               `json:"seasonNumber"`
	Episodes     []episodeResponse `json:"episodes"`
}

type showDetailResponse struct {
	showResponse
	Seasons []seasonResponse `json:"seasons"`
}

func toShowResponse(show library.Show) showResponse {
	return showResponse{
		TMDBID:    show.TMDBID,
		Title:     show.Title,
		Year:      show.Year,
		AddedOn:   show.AddedOn,
		Monitored: show.Monitored,
	}
}

func groupIntoSeasons(entries []library.EpisodeWithFile) []seasonResponse {
	seasons := make([]seasonResponse, 0)
	for _, entry := range entries {
		if len(seasons) == 0 || seasons[len(seasons)-1].SeasonNumber != entry.Episode.SeasonNumber {
			seasons = append(seasons, seasonResponse{SeasonNumber: entry.Episode.SeasonNumber})
		}
		episode := episodeResponse{
			EpisodeNumber: entry.Episode.EpisodeNumber,
			Title:         entry.Episode.Title,
			AirDate:       entry.Episode.AirDate,
			Monitored:     entry.Episode.Monitored,
		}
		if entry.File != nil {
			episode.File = &episodeFileResponse{
				Path:       entry.File.Path,
				Quality:    entry.File.Quality,
				SizeBytes:  entry.File.SizeBytes,
				ImportedAt: entry.File.ImportedAt,
			}
		}
		lastSeason := &seasons[len(seasons)-1]
		lastSeason.Episodes = append(lastSeason.Episodes, episode)
	}
	return seasons
}

func (s *Server) handleGetShow(w http.ResponseWriter, r *http.Request) {
	tmdbID, err := strconv.Atoi(r.PathValue("tmdbId"))
	if err != nil {
		http.Error(w, "Invalid TMDB ID", http.StatusBadRequest)
		return
	}
	show, err := s.movieLibrary.GetShow(tmdbID)
	if errors.Is(err, library.ErrShowNotFound) {
		http.Error(w, "Show not found in the library", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("getting show %d: %v", tmdbID, err)
		http.Error(w, "Failed to get show", http.StatusInternalServerError)
		return
	}
	entries, err := s.movieLibrary.EpisodesWithFilesFor(tmdbID)
	if err != nil {
		log.Printf("listing episodes of show %d: %v", tmdbID, err)
		http.Error(w, "Failed to list episodes", http.StatusInternalServerError)
		return
	}
	response := showDetailResponse{
		showResponse: toShowResponse(show),
		Seasons:      groupIntoSeasons(entries),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}

type episodeDownloadResponse struct {
	ID            int       `json:"id"`
	ShowTMDBID    int       `json:"showTmdbId"`
	SeasonNumber  int       `json:"seasonNumber"`
	EpisodeNumber int       `json:"episodeNumber"`
	ReleaseTitle  string    `json:"releaseTitle"`
	Quality       string    `json:"quality"`
	SizeBytes     int64     `json:"sizeBytes"`
	GrabbedAt     time.Time `json:"grabbedAt"`
}

func toEpisodeDownloadResponse(download library.EpisodeDownload) episodeDownloadResponse {
	return episodeDownloadResponse{
		ID:            download.ID,
		ShowTMDBID:    download.ShowTMDBID,
		SeasonNumber:  download.SeasonNumber,
		EpisodeNumber: download.EpisodeNumber,
		ReleaseTitle:  download.ReleaseTitle,
		Quality:       download.Quality,
		SizeBytes:     download.SizeBytes,
		GrabbedAt:     download.GrabbedAt,
	}
}
func (s *Server) handleListEpisodeDownloads(w http.ResponseWriter, r *http.Request) {
	downloads, err := s.movieLibrary.ActiveEpisodeDownloads()
	if err != nil {
		log.Printf("listing episode downloads: %v", err)
		http.Error(w, "Failed to list episode downloads", http.StatusInternalServerError)
		return
	}
	response := make([]episodeDownloadResponse, 0, len(downloads))
	for _, download := range downloads {
		response = append(response, toEpisodeDownloadResponse(download))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("writing response: %v", err)
	}
}

func (s *Server) handleGrabEpisode(w http.ResponseWriter, r *http.Request) {
	if s.episodeSearcher == nil || s.downloader == nil {
		http.Error(w, "Episode grabbing is not configured", http.StatusServiceUnavailable)
		return
	}
	showTMDBID, err := strconv.Atoi(r.PathValue("tmdbId"))
	if err != nil {
		http.Error(w, "Invalid TMDB ID", http.StatusBadRequest)
		return
	}
	season, err := strconv.Atoi(r.PathValue("season"))
	if err != nil || season < 0 {
		http.Error(w, "Invalid season number", http.StatusBadRequest)
		return
	}
	episode, err := strconv.Atoi(r.PathValue("episode"))
	if err != nil || episode < 1 {
		http.Error(w, "Invalid episode number", http.StatusBadRequest)
		return
	}
	result, err := grab.Episode(s.movieLibrary, s.episodeSearcher, s.downloader, quality.DefaultProfile(), showTMDBID, season, episode)

	var already *grab.AlreadyDownloadingError
	var noRelease *grab.NoAcceptableReleaseError
	switch {
	case errors.Is(err, library.ErrShowNotFound):
		http.Error(w, "show not found", http.StatusNotFound)
		return
	case errors.As(err, &already):
		http.Error(w, "Already downloading: "+already.ReleaseTitle, http.StatusConflict)
		return
	case errors.As(err, &noRelease):
		http.Error(w, "No acceptable release found", http.StatusNotFound)
		return
	case err != nil:
		log.Printf("grabbing episode: %v", err)
		http.Error(w, "Grab failed", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(toEpisodeDownloadResponse(result.Download)); err != nil {
		log.Printf("writing response: %v", err)
	}
}
