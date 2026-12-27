package tmdb

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

var ErrShowNotFound = errors.New("show not found")

type Show struct {
	ID           int               `json:"id"`
	Name         string            `json:"name"`
	FirstAirDate string            `json:"first_air_date"`
	Seasons      []SeasonSummary   `json:"seasons"`
	Alternatives AlternativeTitles `json:"alternative_titles"`
}

type AlternativeTitles struct {
	Results []AlternativeTitle `json:"results"`
}

type AlternativeTitle struct {
	Country string `json:"iso_3166_1"`
	Title   string `json:"title"`
}

type ShowSearchResponse struct {
	Page         int    `json:"page"`
	TotalResults int    `json:"total_results"`
	Results      []Show `json:"results"`
}

type SeasonSummary struct {
	SeasonNumber int `json:"season_number"`
	EpisodeCount int `json:"episode_count"`
}

type Season struct {
	SeasonNumber int       `json:"season_number"`
	Episodes     []Episode `json:"episodes"`
}

type Episode struct {
	SeasonNumber  int    `json:"season_number"`
	EpisodeNumber int    `json:"episode_number"`
	Name          string `json:"name"`
	AirDate       string `json:"air_date"`
}

func (c *Client) SearchShows(searchTerm string) ([]Show, error) {
	queryParams := url.Values{}
	queryParams.Set("query", searchTerm)
	searchURL := c.baseURL + "/search/tv?" + queryParams.Encode()

	request, err := http.NewRequest(http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building search request failed: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("sending search request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search request failed with status: %s", response.Status)
	}

	var searchResponse ShowSearchResponse
	if err := json.NewDecoder(response.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("decoding search response: %w", err)
	}

	return searchResponse.Results, nil
}
func (c *Client) GetSeason(showID int, seasonNumber int) (Season, error) {
	seasonURL := fmt.Sprintf("%s/tv/%d/season/%d", c.baseURL, showID, seasonNumber)
	request, err := http.NewRequest(http.MethodGet, seasonURL, nil)
	if err != nil {
		return Season{}, fmt.Errorf("building get season request failed: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return Season{}, fmt.Errorf("sending get season request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return Season{}, fmt.Errorf("show %d season %d: %w", showID, seasonNumber, ErrShowNotFound)
	}
	if response.StatusCode != http.StatusOK {
		return Season{}, fmt.Errorf("get season request failed with status: %s", response.Status)
	}

	var season Season
	if err := json.NewDecoder(response.Body).Decode(&season); err != nil {
		return Season{}, fmt.Errorf("decoding get season response failed: %w", err)
	}

	return season, nil
}

func (c *Client) GetShowWithEpisodes(showID int) (Show, []Episode, error) {
	show, err := c.GetShow(showID)
	if err != nil {
		return Show{}, nil, fmt.Errorf("getting show failed: %w", err)
	}

	var episodes []Episode
	for _, season := range show.Seasons {
		if season.EpisodeCount <= 0 {
			continue
		}
		seasonData, err := c.GetSeason(showID, season.SeasonNumber)
		if err != nil {
			return Show{}, nil, fmt.Errorf("getting season %d failed: %w", season.SeasonNumber, err)
		}
		episodes = append(episodes, seasonData.Episodes...)
	}

	return show, episodes, nil
}

func (s Show) Year() int {
	t, err := time.Parse("2006-01-02", s.FirstAirDate)
	if err != nil {
		return 0
	}
	return t.Year()
}

func (c *Client) GetShow(showID int) (Show, error) {
	showURL := fmt.Sprintf("%s/tv/%d?append_to_response=alternative_titles", c.baseURL, showID)
	request, err := http.NewRequest(http.MethodGet, showURL, nil)
	if err != nil {
		return Show{}, fmt.Errorf("building get show request failed: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return Show{}, fmt.Errorf("sending get show request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return Show{}, fmt.Errorf("show %d: %w", showID, ErrShowNotFound)
	}
	if response.StatusCode != http.StatusOK {
		return Show{}, fmt.Errorf("get show request failed with status: %s", response.Status)
	}

	var show Show
	if err := json.NewDecoder(response.Body).Decode(&show); err != nil {
		return Show{}, fmt.Errorf("decoding get show response failed: %w", err)
	}

	return show, nil
}

var SearchCountries = []string{"US", "GB", "CA", "AU"}

func (s Show) AlternateTitles() []string {
	return s.alternateTitles(func(alternative AlternativeTitle) bool {
		return true
	})
}

func (s Show) SearchTitles() []string {
	return s.alternateTitles(func(alternative AlternativeTitle) bool {
		return slices.Contains(SearchCountries, alternative.Country)
	})
}

func (s Show) alternateTitles(keep func(AlternativeTitle) bool) []string {
	var titles []string
	for _, alternative := range s.Alternatives.Results {
		if !keep(alternative) {
			continue
		}
		title := strings.TrimSpace(alternative.Title)
		if title == "" || strings.EqualFold(title, s.Name) || slices.Contains(titles, title) {
			continue
		}
		titles = append(titles, title)
	}
	return titles
}
