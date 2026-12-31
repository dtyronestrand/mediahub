package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func TestListShows(t *testing.T) {
	t.Run("returns shows sorted by title", func(t *testing.T) {
		lib := openTestLibrary(t)
		addedOn := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

		shows := []library.Show{
			{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, AddedOn: addedOn, Monitored: true},
			{TMDBID: 1399, Title: "Andor", Year: 2022, AddedOn: addedOn, Monitored: false},
		}
		for _, show := range shows {
			if err := lib.AddShow(show, nil); err != nil {
				t.Fatalf("lib.AddShow(%q) error = %v", show.Title, err)
			}
		}

		server := NewServer(lib, nil, nil)
		req := httptest.NewRequest(http.MethodGet, "/api/shows", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want %q", got, "application/json")
		}

		var got []showResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d shows, want 2", len(got))
		}

		if got[0].Title != "Andor" || got[0].TMDBID != 1399 || got[0].Year != 2022 || got[0].Monitored {
			t.Errorf("got[0] = %+v, want Andor (1399, 2022, monitored=false)", got[0])
		}
		if got[1].Title != "Breaking Bad" || got[1].TMDBID != 1396 || got[1].Year != 2008 || !got[1].Monitored {
			t.Errorf("got[1] = %+v, want Breaking Bad (1396, 2008, monitored=true)", got[1])
		}
		if !got[1].AddedOn.Equal(addedOn) {
			t.Errorf("got[1].AddedOn = %v, want %v", got[1].AddedOn, addedOn)
		}
	})

	t.Run("empty library returns an empty list", func(t *testing.T) {
		lib := openTestLibrary(t)
		server := NewServer(lib, nil, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/shows", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
			t.Errorf("body = %q, want %q", body, "[]")
		}
	})
}

func TestSearchShows(t *testing.T) {
	t.Run("marks shows already in the library", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddShow(library.Show{
			TMDBID:    1396,
			Title:     "Breaking Bad",
			Year:      2008,
			Monitored: true,
		}, nil); err != nil {
			t.Fatalf("lib.AddShow() error = %v", err)
		}

		fetcher := &stubMovieFetcher{
			showSearchResults: []tmdb.Show{
				{ID: 1396, Name: "Breaking Bad", FirstAirDate: "2008-01-20"},
				{ID: 60059, Name: "Better Call Saul", FirstAirDate: "2015-02-08"},
			},
		}
		server := NewServer(lib, fetcher, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/shows/search?q=breaking+bad", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if fetcher.lastQuery != "breaking bad" {
			t.Errorf("fetcher.lastQuery = %q, want %q", fetcher.lastQuery, "breaking bad")
		}

		var got []searchResultResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d results, want 2", len(got))
		}

		want := []searchResultResponse{
			{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, InLibrary: true},
			{TMDBID: 60059, Title: "Better Call Saul", Year: 2015, InLibrary: false},
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("got[%d] = %+v, want %+v", i, got[i], want[i])
			}
		}
	})

	t.Run("missing q is a bad request", func(t *testing.T) {
		lib := openTestLibrary(t)
		fetcher := &stubMovieFetcher{}
		server := NewServer(lib, fetcher, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/shows/search", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		if fetcher.searchCalls != 0 {
			t.Errorf("fetcher.searchCalls = %d, want 0", fetcher.searchCalls)
		}
	})

	t.Run("TMDB error is a bad gateway", func(t *testing.T) {
		lib := openTestLibrary(t)
		fetcher := &stubMovieFetcher{err: errors.New("connection refused")}
		server := NewServer(lib, fetcher, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/shows/search?q=breaking+bad", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadGateway)
		}
		if strings.Contains(rec.Body.String(), "connection refused") {
			t.Errorf("response body leaked internal error: %q", rec.Body.String())
		}
	})
}

func TestAddShow(t *testing.T) {
	newFetcher := func() *stubMovieFetcher {
		return &stubMovieFetcher{
			shows: map[int]tmdb.Show{
				1396: {ID: 1396, Name: "Breaking Bad", FirstAirDate: "2008-01-20"},
			},
			episodes: map[int][]tmdb.Episode{
				1396: {
					{SeasonNumber: 0, EpisodeNumber: 1, Name: "Good Cop Bad Cop"},
					{SeasonNumber: 1, EpisodeNumber: 1, Name: "Pilot"},
					{SeasonNumber: 1, EpisodeNumber: 2, Name: "Cat's in the Bag..."},
				},
			},
		}
	}
	postShow := func(server *Server, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/shows", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		return rec
	}

	t.Run("adds the show and its episodes", func(t *testing.T) {
		lib := openTestLibrary(t)
		server := NewServer(lib, newFetcher(), nil)

		rec := postShow(server, `{"tmdbId": 1396}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d (body: %q)", rec.Code, http.StatusCreated, rec.Body.String())
		}

		var got showResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if got.TMDBID != 1396 || got.Title != "Breaking Bad" || got.Year != 2008 || !got.Monitored {
			t.Errorf("got = %+v, want Breaking Bad (1396, 2008, monitored=true)", got)
		}

		episodes, err := lib.EpisodesFor(1396)
		if err != nil {
			t.Fatalf("lib.EpisodesFor(1396) error = %v", err)
		}
		if len(episodes) != 3 {
			t.Fatalf("got %d episodes, want 3", len(episodes))
		}
		if episodes[0].Monitored {
			t.Errorf("episodes[0].Monitored = true, want false (season %d special)", episodes[0].SeasonNumber)
		}
	})

	t.Run("show already in library", func(t *testing.T) {
		lib := openTestLibrary(t)
		server := NewServer(lib, newFetcher(), nil)

		postShow(server, `{"tmdbId": 1396}`)
		rec := postShow(server, `{"tmdbId": 1396}`)
		if rec.Code != http.StatusConflict {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusConflict)
		}
	})

	t.Run("show not in TMDB", func(t *testing.T) {
		lib := openTestLibrary(t)
		server := NewServer(lib, newFetcher(), nil)

		rec := postShow(server, `{"tmdbId": 99999}`)
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("TMDB failure", func(t *testing.T) {
		lib := openTestLibrary(t)
		fetcher := newFetcher()
		fetcher.err = errors.New("connection refused")
		server := NewServer(lib, fetcher, nil)

		rec := postShow(server, `{"tmdbId": 1396}`)
		if rec.Code != http.StatusBadGateway {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadGateway)
		}
		if strings.Contains(rec.Body.String(), "connection refused") {
			t.Errorf("response body leaked internal error: %q", rec.Body.String())
		}
	})

	t.Run("bad requests never reach TMDB", func(t *testing.T) {
		for _, body := range []string{`{not json`, `{}`, `{"tmdbId": -5}`} {
			lib := openTestLibrary(t)
			fetcher := newFetcher()
			server := NewServer(lib, fetcher, nil)

			rec := postShow(server, body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("body %s: status = %d, want %d", body, rec.Code, http.StatusBadRequest)
			}
			if fetcher.showCalls != 0 {
				t.Errorf("body %s: fetcher.showCalls = %d, want 0", body, fetcher.showCalls)
			}
		}
	})
}

func TestGroupIntoSeasons(t *testing.T) {
	t.Run("starts a new season whenever the season number changes", func(t *testing.T) {
		entries := []library.EpisodeWithFile{
			{Episode: library.Episode{SeasonNumber: 0, EpisodeNumber: 1, Title: "Good Cop Bad Cop"}},
			{Episode: library.Episode{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot"}},
			{
				Episode: library.Episode{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag..."},
				File:    &library.EpisodeFile{Path: "/tv/bb-s01e02.mkv", Quality: "Bluray-1080p", SizeBytes: 500},
			},
			{Episode: library.Episode{SeasonNumber: 2, EpisodeNumber: 1, Title: "Seven Thirty-Seven"}},
		}

		got := groupIntoSeasons(entries)

		var gotSeasons []int
		var gotCounts []int
		for _, season := range got {
			gotSeasons = append(gotSeasons, season.SeasonNumber)
			gotCounts = append(gotCounts, len(season.Episodes))
		}

		wantSeasons := []int{0, 1, 2}
		wantCounts := []int{1, 2, 1}
		if !slices.Equal(gotSeasons, wantSeasons) || !slices.Equal(gotCounts, wantCounts) {
			t.Fatalf("got seasons %v with counts %v, want seasons %v with counts %v", gotSeasons, gotCounts, wantSeasons, wantCounts)
		}

		ep1 := got[1].Episodes[0]
		if ep1.EpisodeNumber != 1 || ep1.Title != "Pilot" || ep1.File != nil {
			t.Errorf("got[1].Episodes[0] = %+v, want episode 1 %q with nil File", ep1, "Pilot")
		}

		ep2 := got[1].Episodes[1]
		if ep2.File == nil {
			t.Fatalf("got[1].Episodes[1].File = nil, want non-nil")
		}
		if ep2.File.Quality != "Bluray-1080p" || ep2.File.SizeBytes != 500 {
			t.Errorf("got[1].Episodes[1].File = %+v, want quality %q and size 500", ep2.File, "Bluray-1080p")
		}
	})

	t.Run("no episodes gives an empty, non-nil list", func(t *testing.T) {
		got := groupIntoSeasons(nil)
		if got == nil || len(got) != 0 {
			t.Errorf("groupIntoSeasons(nil) = %#v, want empty non-nil slice", got)
		}
	})
}

func TestGetShow(t *testing.T) {
	getShow := func(server *Server, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		return rec
	}

	t.Run("groups episodes by season with files", func(t *testing.T) {
		lib := openTestLibrary(t)
		episodes := []library.Episode{
			{SeasonNumber: 0, EpisodeNumber: 1, Title: "Good Cop Bad Cop", Monitored: false},
			{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true},
			{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", AirDate: "2008-01-27", Monitored: true},
			{SeasonNumber: 2, EpisodeNumber: 1, Title: "Seven Thirty-Seven", AirDate: "2009-03-08", Monitored: true},
		}
		if err := lib.AddShow(library.Show{
			TMDBID:    1396,
			Title:     "Breaking Bad",
			Year:      2008,
			Monitored: true,
		}, episodes); err != nil {
			t.Fatalf("lib.AddShow() error = %v", err)
		}
		if err := lib.SaveEpisodeFile(library.EpisodeFile{
			ShowTMDBID:    1396,
			SeasonNumber:  1,
			EpisodeNumber: 2,
			Path:          "/tv/bb-s01e02.mkv",
			Quality:       "Bluray-1080p",
			SizeBytes:     500,
		}); err != nil {
			t.Fatalf("lib.SaveEpisodeFile() error = %v", err)
		}

		server := NewServer(lib, nil, nil)
		rec := getShow(server, "/api/shows/1396")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %q)", rec.Code, http.StatusOK, rec.Body.String())
		}

		var raw map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("decoding raw response: %v", err)
		}
		if _, ok := raw["tmdbId"]; !ok {
			t.Errorf("response missing top-level field %q: %v", "tmdbId", raw)
		}

		var got showDetailResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if got.TMDBID != 1396 || got.Title != "Breaking Bad" || got.Year != 2008 {
			t.Errorf("got = %+v, want Breaking Bad (1396, 2008)", got)
		}

		var gotSeasons []int
		var gotCounts []int
		for _, season := range got.Seasons {
			gotSeasons = append(gotSeasons, season.SeasonNumber)
			gotCounts = append(gotCounts, len(season.Episodes))
		}
		wantSeasons := []int{0, 1, 2}
		wantCounts := []int{1, 2, 1}
		if !slices.Equal(gotSeasons, wantSeasons) || !slices.Equal(gotCounts, wantCounts) {
			t.Fatalf("got seasons %v with counts %v, want seasons %v with counts %v", gotSeasons, gotCounts, wantSeasons, wantCounts)
		}

		seasonOne := got.Seasons[1].Episodes
		if seasonOne[0].Title != "Pilot" || seasonOne[0].File != nil {
			t.Errorf("seasonOne[0] = %+v, want %q with nil File", seasonOne[0], "Pilot")
		}
		if seasonOne[1].File == nil {
			t.Fatalf("seasonOne[1].File = nil, want non-nil")
		}
		if seasonOne[1].File.Quality != "Bluray-1080p" {
			t.Errorf("seasonOne[1].File.Quality = %q, want %q", seasonOne[1].File.Quality, "Bluray-1080p")
		}
	})

	t.Run("show with no episodes has an empty seasons list", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddShow(library.Show{
			TMDBID:    1396,
			Title:     "Breaking Bad",
			Year:      2008,
			Monitored: true,
		}, nil); err != nil {
			t.Fatalf("lib.AddShow() error = %v", err)
		}

		server := NewServer(lib, nil, nil)
		rec := getShow(server, "/api/shows/1396")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"seasons":[]`) {
			t.Errorf("body = %q, want it to contain %q", rec.Body.String(), `"seasons":[]`)
		}
	})

	t.Run("show not in library", func(t *testing.T) {
		server := NewServer(openTestLibrary(t), nil, nil)
		rec := getShow(server, "/api/shows/1396")
		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("non-numeric ID", func(t *testing.T) {
		server := NewServer(openTestLibrary(t), nil, nil)
		rec := getShow(server, "/api/shows/abc")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestListEpisodeDownloads(t *testing.T) {
	t.Run("lists active episode downloads without the GUID", func(t *testing.T) {
		lib := openTestLibrary(t)
		episodes := []library.Episode{
			{SeasonNumber: 5, EpisodeNumber: 1, Title: "Live Free or Die", Monitored: true},
			{SeasonNumber: 5, EpisodeNumber: 2, Title: "Madrigal", Monitored: true},
		}
		if err := lib.AddShow(library.Show{
			TMDBID:    1396,
			Title:     "Breaking Bad",
			Year:      2008,
			Monitored: true,
		}, episodes); err != nil {
			t.Fatalf("lib.AddShow() error = %v", err)
		}

		grabbedAt := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
		active, err := lib.AddEpisodeDownload(library.EpisodeDownload{
			ShowTMDBID:    1396,
			SeasonNumber:  5,
			EpisodeNumber: 2,
			ReleaseTitle:  "Breaking Bad S05E02 720p HDTV x264-ORENJI",
			GUID:          "https://indexer.example/details/2?apikey=SECRET",
			Quality:       "HDTV-720p",
			SizeBytes:     1_200_000_000,
			GrabbedAt:     grabbedAt,
		})
		if err != nil {
			t.Fatalf("lib.AddEpisodeDownload(active) error = %v", err)
		}

		finished, err := lib.AddEpisodeDownload(library.EpisodeDownload{
			ShowTMDBID:    1396,
			SeasonNumber:  5,
			EpisodeNumber: 1,
			ReleaseTitle:  "Breaking Bad S05E01 720p HDTV x264-ORENJI",
			GUID:          "https://indexer.example/details/1",
			Quality:       "HDTV-720p",
			SizeBytes:     1_100_000_000,
			GrabbedAt:     grabbedAt.Add(-time.Hour),
		})
		if err != nil {
			t.Fatalf("lib.AddEpisodeDownload(finished) error = %v", err)
		}
		if err := lib.UpdateEpisodeDownloadStatus(finished.ID, library.DownloadStatusCompleted); err != nil {
			t.Fatalf("lib.UpdateEpisodeDownloadStatus() error = %v", err)
		}

		server := NewServer(lib, nil, nil)
		req := httptest.NewRequest(http.MethodGet, "/api/episode-downloads", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "SECRET") {
			t.Errorf("response leaks the GUID: %q", rec.Body.String())
		}

		var got []episodeDownloadResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("got %d downloads (%+v), want 1", len(got), got)
		}

		download := got[0]
		if download.ID != active.ID ||
			download.ShowTMDBID != 1396 ||
			download.SeasonNumber != 5 ||
			download.EpisodeNumber != 2 ||
			download.ReleaseTitle != "Breaking Bad S05E02 720p HDTV x264-ORENJI" ||
			download.Quality != "HDTV-720p" ||
			download.SizeBytes != 1_200_000_000 ||
			!download.GrabbedAt.Equal(grabbedAt) {
			t.Errorf("got[0] = %+v, want ID=%d ShowTMDBID=1396 S05E02 %q HDTV-720p 1200000000 %v", download, active.ID, "Breaking Bad S05E02 720p HDTV x264-ORENJI", grabbedAt)
		}
	})

	t.Run("no downloads returns an empty list", func(t *testing.T) {
		server := NewServer(openTestLibrary(t), nil, nil)
		req := httptest.NewRequest(http.MethodGet, "/api/episode-downloads", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
			t.Errorf("body = %q, want %q", body, "[]")
		}
	})
}

type stubEpisodeSearcher struct {
	results []indexer.SearchResult
	err     error
}

func (s *stubEpisodeSearcher) SearchTV(query string) ([]indexer.SearchResult, error) {
	return s.results, s.err
}

type stubDownloader struct {
	addErr   error
	addCalls int
}

func (s *stubDownloader) Login() error {
	return nil
}

func (s *stubDownloader) AddTorrent(downloadURL, category, tag string) error {
	s.addCalls++
	return s.addErr
}

func TestGrabEpisode(t *testing.T) {
	release := indexer.SearchResult{
		Title:       "Breaking.Bad.S05E02.720p.HDTV.x264-ORENJI",
		GUID:        "https://indexer.example/details/2?apikey=SECRET",
		SizeBytes:   1_200_000_000,
		Seeders:     12,
		DownloadURL: "https://indexer.example/download/2?apikey=SECRET",
	}

	openBreakingBad := func(t *testing.T) *library.Library {
		t.Helper()
		lib := openTestLibrary(t)
		episodes := []library.Episode{
			{SeasonNumber: 5, EpisodeNumber: 2, Title: "Madrigal", Monitored: true},
		}
		if err := lib.AddShow(library.Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, episodes); err != nil {
			t.Fatalf("lib.AddShow() error = %v", err)
		}
		return lib
	}

	postGrab := func(server *Server, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		return rec
	}
	t.Run("grabs the episode and returns the download", func(t *testing.T) {
		lib := openBreakingBad(t)
		downloader := &stubDownloader{}
		server := NewServer(lib, nil, nil)
		server.EnableEpisodeGrabbing(&stubEpisodeSearcher{results: []indexer.SearchResult{release}}, downloader)

		rec := postGrab(server, "/api/shows/1396/seasons/5/episodes/2/grab")

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		var got episodeDownloadResponse
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if got.ID == 0 || got.ShowTMDBID != 1396 || got.SeasonNumber != 5 || got.EpisodeNumber != 2 || got.ReleaseTitle != release.Title {
			t.Errorf("response = %+v, want the S05E02 download", got)
		}
		if downloader.addCalls != 1 {
			t.Errorf("AddTorrent calls = %d, want 1", downloader.addCalls)
		}
	})

	t.Run("response never contains the apikey", func(t *testing.T) {
		lib := openBreakingBad(t)
		server := NewServer(lib, nil, nil)
		server.EnableEpisodeGrabbing(&stubEpisodeSearcher{results: []indexer.SearchResult{release}}, &stubDownloader{})

		rec := postGrab(server, "/api/shows/1396/seasons/5/episodes/2/grab")

		if strings.Contains(rec.Body.String(), "SECRET") {
			t.Errorf("response leaks the apikey: %s", rec.Body.String())
		}
	})

	tests := []struct {
		name       string
		path       string
		searcher   *stubEpisodeSearcher
		downloader *stubDownloader
		before     func(t *testing.T, lib *library.Library)
		wantStatus int
	}{
		{
			name:       "invalid season",
			path:       "/api/shows/1396/seasons/five/episodes/2/grab",
			searcher:   &stubEpisodeSearcher{},
			downloader: &stubDownloader{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "negative season",
			path:       "/api/shows/1396/seasons/-1/episodes/2/grab",
			searcher:   &stubEpisodeSearcher{},
			downloader: &stubDownloader{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "zero episode",
			path:       "/api/shows/1396/seasons/1/episodes/0/grab",
			searcher:   &stubEpisodeSearcher{},
			downloader: &stubDownloader{},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "show not in library",
			path:       "/api/shows/9999/seasons/1/episodes/1/grab",
			searcher:   &stubEpisodeSearcher{},
			downloader: &stubDownloader{},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "no acceptable release",
			path:       "/api/shows/1396/seasons/5/episodes/2/grab",
			searcher:   &stubEpisodeSearcher{},
			downloader: &stubDownloader{},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "already downloading",
			path:       "/api/shows/1396/seasons/5/episodes/2/grab",
			searcher:   &stubEpisodeSearcher{results: []indexer.SearchResult{release}},
			downloader: &stubDownloader{},
			before: func(t *testing.T, lib *library.Library) {
				if _, err := lib.AddEpisodeDownload(library.EpisodeDownload{
					ShowTMDBID:    1396,
					SeasonNumber:  5,
					EpisodeNumber: 2,
					ReleaseTitle:  "Breaking.Bad.S05E02.1080p.WEB-OLD",
					GUID:          "guid-old",
					Quality:       "WEBDL-1080p",
					SizeBytes:     1,
				}); err != nil {
					t.Fatalf("lib.AddEpisodeDownload() error = %v", err)
				}
			},
			wantStatus: http.StatusConflict,
		},
		{
			name:       "qBittorrent fails",
			path:       "/api/shows/1396/seasons/5/episodes/2/grab",
			searcher:   &stubEpisodeSearcher{results: []indexer.SearchResult{release}},
			downloader: &stubDownloader{addErr: errors.New("connection refused")},
			wantStatus: http.StatusBadGateway,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			lib := openBreakingBad(t)
			if test.before != nil {
				test.before(t, lib)
			}
			server := NewServer(lib, nil, nil)
			server.EnableEpisodeGrabbing(test.searcher, test.downloader)

			rec := postGrab(server, test.path)

			if rec.Code != test.wantStatus {
				t.Errorf("status = %d, want %d; body = %s", rec.Code, test.wantStatus, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "SECRET") {
				t.Errorf("response leaks the apikey: %s", rec.Body.String())
			}
		})
	}
	t.Run("not configured", func(t *testing.T) {
		lib := openBreakingBad(t)
		server := NewServer(lib, nil, nil)

		rec := postGrab(server, "/api/shows/1396/seasons/5/episodes/2/grab")

		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
		}
	})
}
