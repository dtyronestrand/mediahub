package qbittorrent

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("qbittorrent: invalid username or password")
	ErrIPBanned           = errors.New("qbittorrent: IP address is banned after too many failed logins")
	ErrNotLoggedIN        = errors.New("qbittorrent: not logged in")
)

type Client struct {
	baseURL    string
	username   string
	password   string
	httpClient *http.Client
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
		return fmt.Errorf("qbitorrent: unexpected login response: %d ", response.StatusCode)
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
	case http.StatusUnauthorized:
		return "", ErrNotLoggedIN
	default:
		return "", fmt.Errorf("qbitorrent version: unexpected status: %d ", response.StatusCode)
	}
}
