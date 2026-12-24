package indexer

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	ProtocolTorrent = "torrent"
	ProtocolUsenet  = "usenet"
)

type ProwlarrClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewProwlarrClient(baseURL, apiKey string) *ProwlarrClient {
	return &ProwlarrClient{
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

type ProwlarrRelease struct {
	Title       string `json:"title"`
	GUID        string `json:"guid"`
	DownloadURL string `json:"downloadUrl"`
	MagnetURL   string `json:"magnetUrl"`
	Size        int64  `json:"size"`
	PublishDate string `json:"publishDate"`
	Seeders     int    `json:"seeders"`
	Leechers    int    `json:"leechers"`
	Protocol    string `json:"protocol"`
}

func (c *ProwlarrClient) Search(query string) ([]SearchResult, error) {
	return c.search(query, categoryMovies)
}

func (c *ProwlarrClient) SearchTV(query string) ([]SearchResult, error) {
	return c.search(query, categoryTV)
}

func (c *ProwlarrClient) SearchBooks(query string) ([]SearchResult, error) {
	return c.search(query, categoryEbooks)
}

func (c *ProwlarrClient) search(query string, category string) ([]SearchResult, error) {
	// Implementation for searching with the given query and category
	queryParams := url.Values{}
	queryParams.Set("query", query)
	queryParams.Set("categories", category)
	queryParams.Set("type", "search")
	searchURL := c.baseURL + "/api/v1/search?" + queryParams.Encode()

	request, err := http.NewRequest(http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building prowlarr search request: %w", err)
	}
	request.Header.Set("X-Api-Key", c.apiKey)
	request.Header.Set("Accept", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return nil, fmt.Errorf("sending search request to %s: %w", c.baseURL, urlErr.Err)
		}
		return nil, fmt.Errorf("sending search request to %s failed: %w", c.baseURL, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("prowlarr search failed with status: %s", response.Status)
	}
	var releases []ProwlarrRelease
	if err := json.NewDecoder(response.Body).Decode(&releases); err != nil {
		return nil, fmt.Errorf("decoding prowlarr search response: %w", err)
	}

	results := make([]SearchResult, 0, len(releases))
	for _, release := range releases {
		results = append(results, release.toSearchResult())
	}
	return results, nil
}

func (r ProwlarrRelease) toSearchResult() SearchResult {
	downloadURL := r.DownloadURL
	if downloadURL == "" {
		downloadURL = r.MagnetURL
	}
	publishedAt, _ := time.Parse(time.RFC3339, r.PublishDate)
	return SearchResult{
		Title:       r.Title,
		GUID:        r.GUID,
		DownloadURL: downloadURL,
		SizeBytes:   r.Size,
		PublishedAt: publishedAt,
		Seeders:     r.Seeders,
		Peers:       r.Seeders + r.Leechers,
		Protocol:    r.Protocol,
	}
}
