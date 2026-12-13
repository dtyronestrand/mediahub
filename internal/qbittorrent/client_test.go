package qbittorrent

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestLogin(t *testing.T) {
	tests := []struct {
		name         string
		serverStatus int
		serverBody   string
		wantErr      error
	}{
		{
			name:         "5.2+ success",
			serverStatus: http.StatusNoContent,
			serverBody:   "",
			wantErr:      nil,
		},
		{
			name:         "old version success",
			serverStatus: http.StatusOK,
			serverBody:   "Ok.",
			wantErr:      nil,
		},
		{
			name:         "old version wrong password",
			serverStatus: http.StatusOK,
			serverBody:   "Fails.",
			wantErr:      ErrInvalidCredentials,
		},
		{
			name:         "5.2+ wrong password",
			serverStatus: http.StatusUnauthorized,
			serverBody:   "",
			wantErr:      ErrInvalidCredentials,
		},
		{
			name:         "IP banned",
			serverStatus: http.StatusForbidden,
			serverBody:   "",
			wantErr:      ErrIPBanned,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod string
			var gotPath string
			var gotUsername string
			var gotPassword string
			var gotContentType string
			var gotReferer string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				gotUsername = r.FormValue("username")
				gotPassword = r.FormValue("password")
				gotContentType = r.Header.Get("Content-Type")
				gotReferer = r.Header.Get("Referer")

				w.WriteHeader(tc.serverStatus)
				fmt.Fprint(w, tc.serverBody)
			}))
			defer server.Close()

			client, err := NewClient(server.URL, "admin", "the-test-password")
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}

			err = client.Login()
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("Login() error = %v, want %v", err, tc.wantErr)
			}

			if gotMethod != http.MethodPost {
				t.Errorf("Login() sent method = %v, want %v", gotMethod, http.MethodPost)
			}
			if gotPath != "/api/v2/auth/login" {
				t.Errorf("Login() sent path = %v, want %v", gotPath, "/api/v2/auth/login")
			}
			if gotUsername != "admin" {
				t.Errorf("Login() sent username = %v, want %v", gotUsername, "admin")
			}
			if gotPassword != "the-test-password" {
				t.Errorf("Login() sent password = %v, want %v", gotPassword, "the-test-password")
			}
			if gotContentType != "application/x-www-form-urlencoded" {
				t.Errorf("Login() sent Content-Type = %v, want %v", gotContentType, "application/x-www-form-urlencoded")
			}
			if gotReferer != server.URL {
				t.Errorf("Login() sent Referer = %v, want %v", gotReferer, server.URL)
			}
		})
	}
}

func TestLoginUnexpectedStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "admin", "the-test-password")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	err = client.Login()
	if err == nil {
		t.Errorf("Login() error = %v, want non-nil error", err)
	}
	if errors.Is(err, ErrInvalidCredentials) || errors.Is(err, ErrIPBanned) || errors.Is(err, ErrNotLoggedIn) {
		t.Errorf("Login() error = %v, want a different error", err)
	}
	if strings.Contains(err.Error(), "the-test-password") {
		t.Errorf("Login() error %q contains the password", err.Error())
	}
}

func TestVersionUsesLoginCookie(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v2/auth/login", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "SID", Value: "test-session", Path: "/"})
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/v2/app/version", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("SID")
		if err != nil || cookie.Value != "test-session" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		fmt.Fprint(w, "v5.0.4\n")
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	t.Run("version after login", func(t *testing.T) {
		client, err := NewClient(server.URL, "admin", "the-test-password")
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		err = client.Login()
		if err != nil {
			t.Fatalf("Login() error = %v", err)
		}

		version, err := client.Version()
		if err != nil {
			t.Fatalf("Version() error = %v", err)
		}
		if version != "v5.0.4" {
			t.Errorf("Version() = %v, want %v", version, "v5.0.4")
		}
	})

	t.Run("version without login", func(t *testing.T) {
		client, err := NewClient(server.URL, "admin", "the-test-password")
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		version, err := client.Version()
		if !errors.Is(err, ErrNotLoggedIn) {
			t.Errorf("Version() error = %v, want %v", err, ErrNotLoggedIn)
		}
		if version != "" {
			t.Errorf("Version() = %v, want empty string", version)
		}
	})
}

func TestNewClientTrimsTrailingSlash(t *testing.T) {
	tests := []struct {
		name   string
		suffix string
	}{
		{
			name:   "single trailing slash",
			suffix: "/",
		},
		{
			name:   "multiple trailing slashes",
			suffix: "///",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotPath string
			var gotReferer string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				gotReferer = r.Header.Get("Referer")
				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()

			client, err := NewClient(server.URL+tc.suffix, "admin", "the-test-password")
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}

			if client.baseURL != server.URL {
				t.Errorf("NewClient() baseURL = %q, want %q", client.baseURL, server.URL)
			}

			if err := client.Login(); err != nil {
				t.Fatalf("Login() error = %v", err)
			}

			if gotPath != "/api/v2/auth/login" {
				t.Errorf("Login() sent path = %q, want %q", gotPath, "/api/v2/auth/login")
			}
			if gotReferer != server.URL {
				t.Errorf("Login() sent Referer = %q, want %q", gotReferer, server.URL)
			}
		})
	}
}

func TestAddTorrent(t *testing.T) {
	tests := []struct {
		name         string
		serverStatus int
		serverBody   string
		wantErr      error
	}{
		{
			name:         "5.2+ accepted for background fetch",
			serverStatus: http.StatusAccepted,
			serverBody:   "",
			wantErr:      nil,
		},
		{
			name:         "5.2+ added immediately",
			serverStatus: http.StatusOK,
			serverBody:   "",
			wantErr:      nil,
		},
		{
			name:         "old version success",
			serverStatus: http.StatusOK,
			serverBody:   "",
			wantErr:      nil,
		},
		{
			name:         "old version failure",
			serverStatus: http.StatusOK,
			serverBody:   "Fails.",
			wantErr:      ErrTorrentRejected,
		},
		{
			name:         "already exists",
			serverStatus: http.StatusConflict,
			serverBody:   "",
			wantErr:      ErrTorrentRejected,
		},
		{
			name:         "invalid torrent",
			serverStatus: http.StatusUnsupportedMediaType,
			serverBody:   "",
			wantErr:      ErrTorrentRejected,
		},
		{
			name:         "not logged in",
			serverStatus: http.StatusForbidden,
			serverBody:   "",
			wantErr:      ErrNotLoggedIn,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod string
			var gotPath string
			var gotContentType string
			var gotURLs string
			var gotCategory string
			var gotTags string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				gotContentType = r.Header.Get("Content-Type")
				gotURLs = r.FormValue("urls")
				gotCategory = r.FormValue("category")
				gotTags = r.FormValue("tags")

				w.WriteHeader(tc.serverStatus)
				fmt.Fprint(w, tc.serverBody)
			}))
			defer server.Close()

			const testURL = "https://indexer.example/download/1?apikey=secret123"

			client, err := NewClient(server.URL, "admin", "the-test-password")
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}

			err = client.AddTorrent(testURL, "mediahub", "tmdb-841")
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("AddTorrent() error = %v, want %v", err, tc.wantErr)
			}

			if gotMethod != http.MethodPost {
				t.Errorf("AddTorrent() sent method = %v, want %v", gotMethod, http.MethodPost)
			}
			if gotPath != "/api/v2/torrents/add" {
				t.Errorf("AddTorrent() sent path = %v, want %v", gotPath, "/api/v2/torrents/add")
			}
			if !strings.HasPrefix(gotContentType, "multipart/form-data; boundary=") {
				t.Errorf("AddTorrent() sent Content-Type = %v, want it to start with %q", gotContentType, "multipart/form-data; boundary=")
			}
			if gotURLs != testURL {
				t.Errorf("AddTorrent() sent urls = %v, want %v", gotURLs, testURL)
			}
			if gotCategory != "mediahub" {
				t.Errorf("AddTorrent() sent category = %v, want %v", gotCategory, "mediahub")
			}
			if gotTags != "tmdb-841" {
				t.Errorf("AddTorrent() sent tags = %v, want %v", gotTags, "tmdb-841")
			}
		})
	}
}

func TestAddTorrentErrorDoesNotLeakURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	const testURL = "https://indexer.example/download/1?apikey=secret123"

	client, err := NewClient(server.URL, "admin", "the-test-password")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	err = client.AddTorrent(testURL, "mediahub", "tmdb-841")
	if err == nil {
		t.Fatal("AddTorrent() error = nil, want non-nil error")
	}
	if strings.Contains(err.Error(), testURL) {
		t.Errorf("AddTorrent() error %q contains the download URL", err.Error())
	}
	if strings.Contains(err.Error(), "secret123") {
		t.Errorf("AddTorrent() error %q contains the API key", err.Error())
	}
}

func TestTorrents(t *testing.T) {
	var gotMethod string
	var gotPath string
	var gotCategory string

	const sampleJSON = `[
		{"hash": "aaa111", "name": "Dune (1984) 1080p BrRip x264 - YIFY", "progress": 0.42,
		 "state": "downloading", "size": 1932735283, "category": "mediahub", "tags": "tmdb-841",
		 "save_path": "/downloads/mediahub/", "dlspeed": 5242880, "eta": 1800, "num_seeds": 37},
		{"hash": "bbb222", "name": "The.Matrix.1999.1080p.BluRay.x264-SPARKS", "progress": 1,
		 "state": "uploading", "size": 8589934592, "category": "mediahub", "tags": "tmdb-603",
		 "save_path": "/downloads/mediahub/", "dlspeed": 0, "eta": 8640000, "num_seeds": 12}
	]`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotCategory = r.URL.Query().Get("category")

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, sampleJSON)
	}))
	defer server.Close()

	client, err := NewClient(server.URL, "admin", "the-test-password")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	torrents, err := client.Torrents("mediahub")
	if err != nil {
		t.Fatalf("Torrents() error = %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("Torrents() sent method = %v, want %v", gotMethod, http.MethodGet)
	}
	if gotPath != "/api/v2/torrents/info" {
		t.Errorf("Torrents() sent path = %v, want %v", gotPath, "/api/v2/torrents/info")
	}
	if gotCategory != "mediahub" {
		t.Errorf("Torrents() sent category = %v, want %v", gotCategory, "mediahub")
	}

	want := []Torrent{
		{
			Hash:      "aaa111",
			Name:      "Dune (1984) 1080p BrRip x264 - YIFY",
			Progress:  0.42,
			State:     "downloading",
			SizeBytes: 1932735283,
			Category:  "mediahub",
			Tags:      "tmdb-841",
			SavePath:  "/downloads/mediahub/",
		},
		{
			Hash:      "bbb222",
			Name:      "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
			Progress:  1,
			State:     "uploading",
			SizeBytes: 8589934592,
			Category:  "mediahub",
			Tags:      "tmdb-603",
			SavePath:  "/downloads/mediahub/",
		},
	}

	if !slices.Equal(torrents, want) {
		t.Errorf("Torrents() =\n%+v\nwant\n%+v", torrents, want)
	}
}

func fakeServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestTorrentsEmptyAndErrors(t *testing.T) {
	t.Run("empty list", func(t *testing.T) {
		server := fakeServer(t, http.StatusOK, `[]`)
		client, err := NewClient(server.URL, "admin", "the-test-password")
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		torrents, err := client.Torrents("mediahub")
		if err != nil {
			t.Fatalf("Torrents() error = %v", err)
		}
		if len(torrents) != 0 {
			t.Errorf("Torrents() returned %d torrents, want 0", len(torrents))
		}
	})

	t.Run("not logged in", func(t *testing.T) {
		server := fakeServer(t, http.StatusForbidden, "Forbidden")
		client, err := NewClient(server.URL, "admin", "the-test-password")
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		torrents, err := client.Torrents("mediahub")
		if !errors.Is(err, ErrNotLoggedIn) {
			t.Errorf("Torrents() error = %v, want %v", err, ErrNotLoggedIn)
		}
		if torrents != nil {
			t.Errorf("Torrents() = %v, want nil", torrents)
		}
	})

	t.Run("bad JSON", func(t *testing.T) {
		server := fakeServer(t, http.StatusOK, "this is not json")
		client, err := NewClient(server.URL, "admin", "the-test-password")
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		torrents, err := client.Torrents("mediahub")
		if err == nil {
			t.Fatal("Torrents() error = nil, want a decoding error")
		}
		if errors.Is(err, ErrNotLoggedIn) {
			t.Errorf("Torrents() error = %v, want a decoding error, not ErrNotLoggedIn", err)
		}
		if torrents != nil {
			t.Errorf("Torrents() = %v, want nil", torrents)
		}
	})
}
