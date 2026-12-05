package tmdb

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

var ErrMovieNotFound = errors.New("movie not found")

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type Movie struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	ReleaseDate string `json:"release_date"`
}

type MovieSearchResponse struct {
	Page         int     `json:"page"`
	TotalResults int     `json:"total_results"`
	Results      []Movie `json:"results"`
}

func (c *Client) SearchMovies(searchTerm string) ([]Movie, error) {
	queryParams := url.Values{}
	queryParams.Set("query", searchTerm)
	searchURL := c.baseURL + "/search/movie?" + queryParams.Encode()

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

	var searchResponse MovieSearchResponse
	if err := json.NewDecoder(response.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("decoding search response: %w", err)
	}

	return searchResponse.Results, nil
}

func (c *Client) GetMovie(movieID int) (Movie, error) {
	movieURL := fmt.Sprintf("%s/movie/%d", c.baseURL, movieID)
	request, err := http.NewRequest(http.MethodGet, movieURL, nil)
	if err != nil {
		return Movie{}, fmt.Errorf("building get movie request failed: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return Movie{}, fmt.Errorf("sending get movie request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return Movie{}, fmt.Errorf("movie %d: %w", movieID, ErrMovieNotFound)
	}
	if response.StatusCode != http.StatusOK {
		return Movie{}, fmt.Errorf("get movie request failed with status: %s", response.Status)
	}

	var movie Movie
	if err := json.NewDecoder(response.Body).Decode(&movie); err != nil {
		return Movie{}, fmt.Errorf("decoding get movie response: %w", err)
	}

	return movie, nil

}

func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		baseURL:    "https://api.themoviedb.org/3",
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (m Movie) Year() int {
	t, err := time.Parse("2006-01-02", m.ReleaseDate)
	if err != nil {
		return 0
	}
	return t.Year()
}
