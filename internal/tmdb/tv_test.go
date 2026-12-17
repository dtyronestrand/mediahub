package tmdb

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestGetShow(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.URL.Path != "/tv/1396" {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"status_code": 34, "status_message": "The resource you requested could not be found."}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"id": 1396,
			"name": "Breaking Bad",
			"first_air_date": "2008-01-20",
			"number_of_seasons": 5,
			"seasons": [
				{"season_number": 0, "episode_count": 9, "name": "Specials"},
				{"season_number": 1, "episode_count": 7, "name": "Season 1"},
				{"season_number": 2, "episode_count": 13, "name": "Season 2"}
			]
		}`))
	}))
	defer server.Close()

	client := NewClient("test_token")
	client.baseURL = server.URL

	show, err := client.GetShow(1396)
	if err != nil {
		t.Fatalf("GetShow() error = %v", err)
	}
	if gotPath != "/tv/1396" {
		t.Errorf("path = %q, want /tv/1396", gotPath)
	}
	if show.ID != 1396 || show.Name != "Breaking Bad" || show.Year() != 2008 {
		t.Errorf("show = %+v (year %d), want Breaking Bad (2008)", show, show.Year())
	}
	wantSeasons := []SeasonSummary{
		{SeasonNumber: 0, EpisodeCount: 9},
		{SeasonNumber: 1, EpisodeCount: 7},
		{SeasonNumber: 2, EpisodeCount: 13},
	}
	if !slices.Equal(show.Seasons, wantSeasons) {
		t.Errorf("seasons = %+v, want %+v", show.Seasons, wantSeasons)
	}

	_, err = client.GetShow(9999)
	if !errors.Is(err, ErrShowNotFound) {
		t.Errorf("GetShow(unknown) error = %v, want ErrShowNotFound", err)
	}
}
