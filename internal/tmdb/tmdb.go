package tmdb

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	apikey     string
	baseURL    string
	httpClient *http.Client
}

type Movie struct {
	Id          int    `json:"id"`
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
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.apikey)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search request failed with status: %s", response.Status)
	}

	var searchResponse MovieSearchResponse
	if err := json.NewDecoder(response.Body).Decode(&searchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	return searchResponse.Results, nil
}

func NewClient(apikey string) *Client {
	return &Client{
		apikey:     apikey,
		baseURL:    "https://api.themoviedb.org/3",
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}
