package hardcover

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const userAgent = "mediahub (personal media manager)"

type Client struct {
	token      string
	endpoint   string
	httpClient *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		token:      token,
		endpoint:   "https://api.hardcover.app/v1/graphql",
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type graphQLError struct {
	Message string `json:"message"`
}

type graphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []graphQLError  `json:"errors"`
}

func (c *Client) query(query string, variables map[string]any, data any) error {
	body, err := json.Marshal(graphQLRequest{Query: query, Variables: variables})
	if err != nil {
		return fmt.Errorf("encoding request: %w", err)
	}

	request, err := http.NewRequest(http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", userAgent)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("making request: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("request failed with status: %s", response.Status)
	}
	var envelope graphQLResponse
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	if len(envelope.Errors) > 0 {
		return fmt.Errorf("graphql error: %v", envelope.Errors[0].Message)
	}
	if err := json.Unmarshal(envelope.Data, data); err != nil {
		return fmt.Errorf("decoding data: %w", err)
	}
	return nil
}

type Book struct {
	ID          int      `json:"id,string"`
	Title       string   `json:"title"`
	Subtitle    string   `json:"subtitle"`
	AuthorNames []string `json:"author_names"`
	ReleaseYear int      `json:"release_year"`
	Slug        string   `json:"slug"`
	HasEbook    bool     `json:"has_ebook"`
}

const searchBooksQuery = `query SearchBooks($query: String!) {
search(query: $query, query_type: "Book", per_page: 10, page: 1){
results
}
}`

type searchBooksData struct {
	Search struct {
		Results struct {
			Hits []struct {
				Document Book `json:"document"`
			} `json:"hits"`
		} `json:"results"`
	} `json:"search"`
}

func (c *Client) SearchBooks(searchTerm string) ([]Book, error) {
	var data searchBooksData
	if err := c.query(searchBooksQuery, map[string]any{"query": searchTerm}, &data); err != nil {
		return nil, fmt.Errorf("searching books: %w", err)
	}
	books := make([]Book, 0, len(data.Search.Results.Hits))
	for _, hit := range data.Search.Results.Hits {
		books = append(books, hit.Document)
	}
	return books, nil
}
