package indexer

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"time"
)

type rssDocument struct {
	Items []rssItem `xml:"channel>item"`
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

	var results []SearchResult = make([]SearchResult, 0, len(rss.Items))
	for _, item := range rss.Items {
		var result SearchResult
		var err error
		result, err = toSearchResult(item)
		if err != nil {
			return nil, fmt.Errorf("converting item to search result: %w", err)
		}
		results = append(results, result)
	}
	return results, nil
}

func toSearchResult(item rssItem) (SearchResult, error) {
	var publishedAt time.Time
	var err error

	publishedAt, err = time.Parse(time.RFC1123Z, item.PubDate)
	if err != nil {
		return SearchResult{}, fmt.Errorf("parsing pubDate %q: %w", item.PubDate, err)
	}

	var attrByName map[string]string = make(map[string]string, len(item.Attrs))
	for _, attr := range item.Attrs {
		attrByName[attr.Name] = attr.Value
	}

	var seeders, peers int
	if seedersStr, ok := attrByName["seeders"]; ok {
		seeders, err = strconv.Atoi(seedersStr)
		if err != nil {
			return SearchResult{}, fmt.Errorf("parsing seeders %q: %w", seedersStr, err)
		}
	}
	if peersStr, ok := attrByName["peers"]; ok {
		peers, err = strconv.Atoi(peersStr)
		if err != nil {
			return SearchResult{}, fmt.Errorf("parsing peers %q: %w", peersStr, err)
		}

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
