package indexer

import (
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}
type APIError struct {
	Code    int
	Message string
}

type torznabDocument struct {
	XMLName      xml.Name
	Items        []rssItem `xml:"channel>item"`
	ErrorCode    int       `xml:"code,attr"`
	ErrorMessage string    `xml:"description,attr"`
}
type rssItem struct {
	Title     string       `xml:"title"`
	GUID      string       `xml:"guid"`
	PubDate   string       `xml:"pubDate"`
	Enclosure rssEnclosure `xml:"enclosure"`
	Attrs     []rssAttr    `xml:"attr"`
}

type rssEnclosure struct {
	URL    string `xml:"url,attr"`
	Length int64  `xml:"length,attr"`
	Type   string `xml:"type,attr"`
}

type rssAttr struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type SearchResult struct {
	Title       string
	GUID        string
	DownloadURL string
	SizeBytes   int64
	PublishedAt time.Time
	Seeders     int
	Peers       int
	Protocol    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("torznab error: code %d, message: %s", e.Code, e.Message)
}
func ParseTorznabResponse(reader io.Reader) ([]SearchResult, error) {
	var document torznabDocument
	if err := xml.NewDecoder(reader).Decode(&document); err != nil {
		return nil, fmt.Errorf("decoding torznab response: %w", err)
	}

	switch document.XMLName.Local {
	case "rss":
	case "error":
		return nil, &APIError{
			Code:    document.ErrorCode,
			Message: document.ErrorMessage,
		}
	default:
		return nil, fmt.Errorf("unexpected root element <%s>", document.XMLName.Local)
	}

	results := make([]SearchResult, 0, len(document.Items))
	for _, item := range document.Items {
		result, err := toSearchResult(item)
		if err != nil {
			log.Printf("skipping item %q: %v", item.Title, err)
			continue
		}
		results = append(results, result)
	}
	return results, nil
}

func toSearchResult(item rssItem) (SearchResult, error) {
	publishedAt, err := time.Parse(time.RFC1123Z, item.PubDate)
	if err != nil {
		return SearchResult{}, fmt.Errorf("parsing pubDate %q: %w", item.PubDate, err)
	}

	attrByName := make(map[string]string, len(item.Attrs))
	for _, attr := range item.Attrs {
		attrByName[attr.Name] = attr.Value
	}

	seeders, err := optionalInt(attrByName, "seeders")
	if err != nil {
		return SearchResult{}, err
	}

	peers, err := optionalInt(attrByName, "peers")
	if err != nil {
		return SearchResult{}, err
	}

	return SearchResult{
		Title:       html.UnescapeString(item.Title),
		GUID:        item.GUID,
		DownloadURL: item.Enclosure.URL,
		SizeBytes:   item.Enclosure.Length,
		PublishedAt: publishedAt,
		Seeders:     seeders,
		Peers:       peers,
	}, nil
}

func optionalInt(attrByName map[string]string, name string) (int, error) {
	valueStr, ok := attrByName[name]
	if !ok {
		return 0, nil
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return 0, fmt.Errorf("parsing %s %q: %w", name, valueStr, err)
	}
	return value, nil
}

func NewClient(baseURL string, apiKey string) *Client {
	return &Client{
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

const (
	categoryMovies = "2000"
	categoryTV     = "5000"
	categoryEbooks = "7020"
)

func (c *Client) Search(query string) ([]SearchResult, error) {
	return c.search(query, categoryMovies)
}

func (c *Client) SearchTV(query string) ([]SearchResult, error) {
	return c.search(query, categoryTV)
}

func (c *Client) SearchBooks(query string) ([]SearchResult, error) {
	return c.search(query, categoryEbooks)
}

func (c *Client) search(query string, category string) ([]SearchResult, error) {
	queryParams := url.Values{}
	queryParams.Set("t", "search")
	queryParams.Set("q", query)
	queryParams.Set("cat", category)
	queryParams.Set("apikey", c.apiKey)

	var encodedParams string = queryParams.Encode()

	var searchURL string = c.baseURL + "/api?" + encodedParams

	request, err := http.NewRequest(http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building search request failed: %w", err)
	}
	request.Header.Set("Accept", "application/xml")

	response, err := c.httpClient.Do(request)
	if err != nil {
		var urlError *url.Error
		if errors.As(err, &urlError) {
			return nil, fmt.Errorf("sending search request to %s: %w", c.baseURL, urlError.Err)
		}
		return nil, fmt.Errorf("sending search request to %s failed", c.baseURL)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search request failed with status: %s", response.Status)
	}

	return ParseTorznabResponse(response.Body)
}
