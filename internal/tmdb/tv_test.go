package tmdb

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestGetShow(t *testing.T) {
	var gotPath, gotAppend string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAppend = r.URL.Query().Get("append_to_response")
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
			],
			"alternative_titles": {"results": [
				{"iso_3166_1": "US", "title": "BB", "type": ""},
				{"iso_3166_1": "BR", "title": "Breaking Bad", "type": ""},
				{"iso_3166_1": "DE", "title": "BB", "type": ""},
				{"iso_3166_1": "MX", "title": "Breaking Bad: Mi Vida Loca", "type": ""}
			]}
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
	if gotAppend != "alternative_titles" {
		t.Errorf("append_to_response = %q, want alternative_titles", gotAppend)
	}
	wantTitles := []string{"BB", "Breaking Bad: Mi Vida Loca"}
	if got := show.AlternateTitles(); !slices.Equal(got, wantTitles) {
		t.Errorf("AlternateTitles() = %q, want %q", got, wantTitles)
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

func TestGetSeason(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.URL.Path != "/tv/1396/season/1" {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"status_code": 34, "status_message": "The resource you requested could not be found."}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"season_number": 1,
			"name": "Season 1",
			"episodes": [
				{"season_number": 1, "episode_number": 1, "name": "Pilot", "air_date": "2008-01-20", "runtime": 58},
				{"season_number": 1, "episode_number": 2, "name": "Cat's in the Bag...", "air_date": "2008-01-27", "runtime": 48},
				{"season_number": 1, "episode_number": 3, "name": "TBA", "air_date": null}
			]
		}`))
	}))
	defer server.Close()

	client := NewClient("test_token")
	client.baseURL = server.URL

	season, err := client.GetSeason(1396, 1)
	if err != nil {
		t.Fatalf("GetSeason() error = %v", err)
	}
	if gotPath != "/tv/1396/season/1" {
		t.Errorf("path = %q, want /tv/1396/season/1", gotPath)
	}
	wantEpisodes := []Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Name: "Pilot", AirDate: "2008-01-20"},
		{SeasonNumber: 1, EpisodeNumber: 2, Name: "Cat's in the Bag...", AirDate: "2008-01-27"},
		{SeasonNumber: 1, EpisodeNumber: 3, Name: "TBA", AirDate: ""},
	}
	if season.SeasonNumber != 1 || !slices.Equal(season.Episodes, wantEpisodes) {
		t.Errorf("season = %+v, want season 1 with %+v", season, wantEpisodes)
	}

	_, err = client.GetSeason(1396, 99)
	if !errors.Is(err, ErrShowNotFound) {
		t.Errorf("GetSeason(missing season) error = %v, want ErrShowNotFound", err)
	}
}

func TestGetShowWithEpisodes(t *testing.T) {
	responses := map[string]string{
		"/tv/1396": `{"id": 1396, "name": "Breaking Bad", "first_air_date": "2008-01-20", "seasons": [
			{"season_number": 0, "episode_count": 1},
			{"season_number": 1, "episode_count": 2},
			{"season_number": 2, "episode_count": 1},
			{"season_number": 3, "episode_count": 0}
		]}`,
		"/tv/1396/season/0": `{"season_number": 0, "episodes": [
			{"season_number": 0, "episode_number": 1, "name": "Good Cop Bad Cop", "air_date": "2009-02-17"}
		]}`,
		"/tv/1396/season/1": `{"season_number": 1, "episodes": [
			{"season_number": 1, "episode_number": 1, "name": "Pilot", "air_date": "2008-01-20"},
			{"season_number": 1, "episode_number": 2, "name": "Cat's in the Bag...", "air_date": "2008-01-27"}
		]}`,
		"/tv/1396/season/2": `{"season_number": 2, "episodes": [
			{"season_number": 2, "episode_number": 1, "name": "Seven Thirty-Seven", "air_date": "2009-03-08"}
		]}`,
	}
	var requestedPaths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedPaths = append(requestedPaths, r.URL.Path)
		body, found := responses[r.URL.Path]
		if !found {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	defer server.Close()

	client := NewClient("test_token")
	client.baseURL = server.URL

	show, episodes, err := client.GetShowWithEpisodes(1396)
	if err != nil {
		t.Fatalf("GetShowWithEpisodes() error = %v", err)
	}
	if show.Name != "Breaking Bad" {
		t.Errorf("show name = %q, want Breaking Bad", show.Name)
	}
	wantEpisodes := []Episode{
		{SeasonNumber: 0, EpisodeNumber: 1, Name: "Good Cop Bad Cop", AirDate: "2009-02-17"},
		{SeasonNumber: 1, EpisodeNumber: 1, Name: "Pilot", AirDate: "2008-01-20"},
		{SeasonNumber: 1, EpisodeNumber: 2, Name: "Cat's in the Bag...", AirDate: "2008-01-27"},
		{SeasonNumber: 2, EpisodeNumber: 1, Name: "Seven Thirty-Seven", AirDate: "2009-03-08"},
	}
	if !slices.Equal(episodes, wantEpisodes) {
		t.Errorf("episodes = %+v, want %+v", episodes, wantEpisodes)
	}
	wantPaths := []string{"/tv/1396", "/tv/1396/season/0", "/tv/1396/season/1", "/tv/1396/season/2"}
	if !slices.Equal(requestedPaths, wantPaths) {
		t.Errorf("requested %v, want %v (season 3 has no episodes, so it is skipped)", requestedPaths, wantPaths)
	}
}

func TestGetShowWithEpisodesSeasonFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/tv/1396" {
			w.Write([]byte(`{"id": 1396, "name": "Breaking Bad", "seasons": [{"season_number": 1, "episode_count": 7}]}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient("test_token")
	client.baseURL = server.URL

	show, episodes, err := client.GetShowWithEpisodes(1396)
	if err == nil {
		t.Fatal("GetShowWithEpisodes() succeeded, want an error when a season fails")
	}
	if show.ID != 0 || episodes != nil {
		t.Errorf("got show %+v and %d episodes, want nothing on error", show, len(episodes))
	}
}
func TestSearchShows(t *testing.T) {
	t.Run("sends the query and decodes results", func(t *testing.T) {
		var gotPath, gotQuery, gotAuth string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			gotQuery = r.URL.Query().Get("query")
			gotAuth = r.Header.Get("Authorization")
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{
				"page": 1,
				"total_results": 2,
				"results": [
					{"id": 2734, "name": "Law & Order: Special Victims Unit", "first_air_date": "1999-09-20"},
					{"id": 549, "name": "Law & Order", "first_air_date": "1990-09-13"}
				]
			}`))
		}))
		defer server.Close()

		client := NewClient("test_token")
		client.baseURL = server.URL

		shows, err := client.SearchShows("Law & Order")
		if err != nil {
			t.Fatalf("SearchShows() error = %v", err)
		}

		if gotPath != "/search/tv" {
			t.Errorf("path = %q, want /search/tv", gotPath)
		}
		if gotQuery != "Law & Order" {
			t.Errorf("query = %q, want %q", gotQuery, "Law & Order")
		}
		if gotAuth != "Bearer test_token" {
			t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer test_token")
		}

		if len(shows) != 2 {
			t.Fatalf("len(shows) = %d, want 2", len(shows))
		}
		if shows[0].ID != 2734 || shows[0].Name != "Law & Order: Special Victims Unit" || shows[0].Year() != 1999 {
			t.Errorf("shows[0] = %+v (year %d), want ID 2734, Law & Order: Special Victims Unit (1999)", shows[0], shows[0].Year())
		}
		if shows[1].ID != 549 || shows[1].Year() != 1990 {
			t.Errorf("shows[1] = %+v (year %d), want ID 549 (1990)", shows[1], shows[1].Year())
		}
	})

	t.Run("error status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"status_code": 7, "status_message": "Invalid API key"}`))
		}))
		defer server.Close()

		client := NewClient("test_token")
		client.baseURL = server.URL

		shows, err := client.SearchShows("Breaking Bad")
		if err == nil {
			t.Fatal("SearchShows() error = nil, want an error")
		}
		if shows != nil {
			t.Errorf("shows = %+v, want nil", shows)
		}
	})
}
func TestSearchTitles(t *testing.T) {
	show := Show{
		ID:   2734,
		Name: "Law & Order: Special Victims Unit",
		Alternatives: AlternativeTitles{Results: []AlternativeTitle{
			{Country: "US", Title: "Law & Order: SVU"},
			{Country: "ES", Title: "La Ley y el Orden: UVE"},
			{Country: "GB", Title: "Law and Order SVU"},
			{Country: "US", Title: "Law & Order: SVU"},
			{Country: "CA", Title: "Law & Order: Special Victims Unit"},
			{Country: "AU", Title: "  "},
			{Country: "", Title: "SVU"},
		}},
	}

	got := show.SearchTitles()

	want := []string{"Law & Order: SVU", "Law and Order SVU"}
	if !slices.Equal(got, want) {
		t.Errorf("SearchTitles() = %q, want %q", got, want)
	}
	if all := show.AlternateTitles(); len(all) != 4 {
		t.Errorf("AlternateTitles() = %q, want all 4 distinct titles from every country", all)
	}
}
