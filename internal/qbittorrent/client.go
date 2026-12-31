package qbittorrent

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("qbittorrent: invalid username or password")
	ErrIPBanned           = errors.New("qbittorrent: IP address is banned after too many failed logins")
	ErrNotLoggedIn        = errors.New("qbittorrent: not logged in")
	ErrTorrentRejected    = errors.New("qbittorrent: torrent was not added")
)

type Client struct {
	baseURL    string
	username   string
	password   string
	httpClient *http.Client
}

type Torrent struct {
	Hash         string  `json:"hash"`
	Name         string  `json:"name"`
	Progress     float64 `json:"progress"`
	State        string  `json:"state"`
	SizeBytes    int64   `json:"size"`
	Category     string  `json:"category"`
	Tags         string  `json:"tags"`
	SavePath     string  `json:"save_path"`
	ContentPath  string  `json:"content_path"`
	AddedOn      int64   `json:"added_on"`
	CompletionOn int64   `json:"completion_on"`
}

func NewClient(baseURL string, username string, password string) (*Client, error) {
	url := strings.TrimRight(baseURL, "/")
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("creating cookie jar: %w", err)
	}

	return &Client{
		baseURL:    url,
		username:   username,
		password:   password,
		httpClient: &http.Client{Jar: jar, Timeout: 30 * time.Second},
	}, nil
}

func (c *Client) Login() error {
	var form url.Values = url.Values{}
	form.Set("username", c.username)
	form.Set("password", c.password)

	request, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/v2/auth/login", strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("building login request failed: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Referer", c.baseURL)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("logging in to qbittorent: %w", err)
	}

	defer response.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(response.Body, 1024))
	if err != nil {
		return fmt.Errorf("reading login response: %w", err)
	}
	var body string = strings.TrimSpace(string(bodyBytes))

	switch response.StatusCode {
	case http.StatusNoContent:
		return nil
	case http.StatusOK:
		if body == "Ok." {
			return nil
		}
		return ErrInvalidCredentials
	case http.StatusUnauthorized:
		return ErrInvalidCredentials
	case http.StatusForbidden:
		return ErrIPBanned
	default:
		return fmt.Errorf("qbittorrent: unexpected login response: %d", response.StatusCode)
	}
}

func (c *Client) Version() (string, error) {
	request, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/v2/app/version", nil)
	if err != nil {
		return "", fmt.Errorf("building version request failed: %w", err)
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("getting qbittorrent version: %w", err)
	}
	defer response.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(response.Body, 1024))
	if err != nil {
		return "", fmt.Errorf("reading version response: %w", err)
	}
	var body string = strings.TrimSpace(string(bodyBytes))

	switch response.StatusCode {
	case http.StatusOK:
		return body, nil
	case http.StatusForbidden:
		return "", ErrNotLoggedIn
	default:
		return "", fmt.Errorf("qbittorrent version: unexpected status: %d", response.StatusCode)
	}
}

func (c *Client) AddTorrent(downloadURL string, category string, tag string) error {
	var body bytes.Buffer
	var writer *multipart.Writer = multipart.NewWriter(&body)
	if err := writer.WriteField("urls", downloadURL); err != nil {
		return fmt.Errorf("writing urls field: %w", err)
	}
	if err := writer.WriteField("category", category); err != nil {
		return fmt.Errorf("writing category field: %w", err)
	}
	if err := writer.WriteField("tags", tag); err != nil {
		return fmt.Errorf("writing tags field: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("closing multipart writer: %w", err)
	}

	request, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/v2/torrents/add", &body)
	if err != nil {
		return fmt.Errorf("building add torrent request: %w", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())

	response, err := c.httpClient.Do(request)

	if err != nil {
		return fmt.Errorf("adding torrent to qbittorrent: %w", err)
	}

	defer response.Body.Close()

	bodyBytes, err := io.ReadAll(io.LimitReader(response.Body, 1024))
	if err != nil {
		return fmt.Errorf("reading add torrent response: %w", err)
	}

	var responseBody string = strings.TrimSpace(string(bodyBytes))

	switch response.StatusCode {
	case http.StatusAccepted:
		return nil
	case http.StatusOK:
		if responseBody == "Fails." {
			return ErrTorrentRejected
		}
		return nil
	case http.StatusConflict:
		return ErrTorrentRejected
	case http.StatusUnsupportedMediaType:
		return ErrTorrentRejected
	case http.StatusForbidden:
		return ErrNotLoggedIn
	default:
		return fmt.Errorf("qbittorrent add torrent: unexpected status: %d", response.StatusCode)
	}
}

func (c *Client) Torrents(category string) ([]Torrent, error) {
	var query url.Values = url.Values{}
	query.Set("category", category)

	var requestURL string = c.baseURL + "/api/v2/torrents/info?" + query.Encode()

	request, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("building torrents request: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("getting torrents from qbittorrent: %w", err)
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden:
		return nil, ErrNotLoggedIn
	default:
		return nil, fmt.Errorf("qbittorrent torrents: unexpected status: %d", response.StatusCode)
	}

	var torrents []Torrent
	if err := json.NewDecoder(response.Body).Decode(&torrents); err != nil {
		return nil, fmt.Errorf("decoding torrents response: %w", err)
	}
	return torrents, nil
}
