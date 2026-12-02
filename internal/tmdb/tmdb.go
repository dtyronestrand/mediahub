package tmdb

import "net/http"

type Client struct {
	apikey     string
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

queryParams := url.Values{}
queryParams.Set("searchInput", searchTerm)
searchURL := baseURL + "/search/movie?" + queryParams.Encode()

request, err := http.NewRequest(http.MethodGet, searchURL, nil)
if err != nil {
	return nil, fmt.Errorf("search request failed: %w", err)
}
request.Header.Set("Authorization", "Bearer "+apiKey)
request.Header.Set("Accept", "application/json")

httpClient := &http.Client{Timeout: 10 * time.Second}

response, err := httpClient.Do(request)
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