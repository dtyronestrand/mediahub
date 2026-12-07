package indexer

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type rssDocument struct {
	Items []rssItem `xml:"channel>item"`
}
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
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
}

func ParseTorznabResponse(reader io.Reader) ([]SearchResult, error) {
	var rss rssDocument
	if err := xml.NewDecoder(reader).Decode(&rss); err != nil {
		return nil, fmt.Errorf("decoding torznab response: %w", err)
	}

	results := make([]SearchResult, 0, len(rss.Items))
	for _, item := range rss.Items {
		result, err := toSearchResult(item)
		if err != nil {
			return nil, fmt.Errorf("item %q: %w", item.Title, err)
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
		Title:       item.Title,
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
		BaseURL:    baseURL,
		APIKey:     apiKey,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) Search(query string) ([]SearchResult, error) {
	queryParams := url.Values{}
	queryParams.Set("t", "search")
	queryParams.Set("q", query)
	queryParams.Set("cat", "2000")
	queryParams.Set("apikey", c.APIKey)

	var encodedParams string = queryParams.Encode()
	c.BaseURL = strings.TrimSuffix(c.BaseURL, "/")
	var searchURL string = c.BaseURL + "/api?" + encodedParams

	request, err := http.NewRequest(http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building search request failed: %w", err)
	}
	request.Header.Set("Accept", "application/xml")

	response, err := c.HTTPClient.Do(request)
	var urlError *url.Error
	if errors.As(err, &urlError) {
		return nil, fmt.Errorf("sending search requestto %s: %w", c.BaseURL, urlError.Err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search request failed with status: %s", response.Status)
	}

	return ParseTorznabResponse(response.Body)
}
