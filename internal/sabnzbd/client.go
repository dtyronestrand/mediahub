package sabnzbd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

type addResponse struct {
	Status bool     `json:"status"`
	NzoIDs []string `json:"nzo_ids"`
	Error  string   `json:"error"`
}

func (c *Client) AddURL(downloadURL, category, jobName string) error {
	params := url.Values{}
	params.Set("mode", "addurl")
	params.Set("name", downloadURL)
	params.Set("cat", category)
	params.Set("nzbname", jobName)

	var response addResponse
	if err := c.call(params, &response); err != nil {
		return err
	}
	if !response.Status || len(response.NzoIDs) == 0 {
		if response.Error != "" {
			return fmt.Errorf("SABnzbd refused the NZB: %s", response.Error)
		}
		return fmt.Errorf("SABnzbd refused the NZB")
	}
	return nil
}

func (c *Client) call(params url.Values, target any) error {
	params.Set("apikey", c.apiKey)
	params.Set("output", "json")

	request, err := http.NewRequest(http.MethodPost, c.baseURL+"/api", strings.NewReader(params.Encode()))
	if err != nil {
		return fmt.Errorf("building SABnzbd request: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := c.httpClient.Do(request)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			return fmt.Errorf("sending request to SABnzbd at %s: %w", c.baseURL, urlErr.Err)
		}
		return fmt.Errorf("sending request to SABnzbd at %s failed: %w", c.baseURL, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("SABnzbd request failed with status: %s", response.Status)
	}

	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return fmt.Errorf("decoding SABnzbd response: %w", err)
	}
	return nil
}

const (
	StatusCompleted = "Completed"
	StatusFailed    = "Failed"
)

type Job struct {
	ID          string `json:"nzo_id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Status      string `json:"status"`
	Storage     string `json:"storage"`
	FailMessage string `json:"fail_message"`
	Completed   int64  `json:"completed"`
}

type HistoryResponse struct {
	History struct {
		Slots []Job `json:"slots"`
	} `json:"history"`
}

func (c *Client) History(category string) ([]Job, error) {
	params := url.Values{}
	params.Set("mode", "history")
	params.Set("cat", category)

	var response HistoryResponse
	if err := c.call(params, &response); err != nil {
		return nil, err
	}
	return response.History.Slots, nil
}
