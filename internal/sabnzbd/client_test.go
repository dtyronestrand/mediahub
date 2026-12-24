package sabnzbd

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAddURL(t *testing.T) {
	const nzbURL = "http://prowlarr:9696/2/download?apikey=PROWLARR-SECRET&link=def"

	t.Run("sends the NZB link with its category and job name", func(t *testing.T) {
		var gotMethod, gotPath, gotRawQuery string
		var gotForm map[string]string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotMethod = r.Method
			gotPath = r.URL.Path
			gotRawQuery = r.URL.RawQuery
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm() error = %v", err)
			}
			gotForm = map[string]string{}
			for key := range r.PostForm {
				gotForm[key] = r.PostForm.Get(key)
			}
			w.Write([]byte(`{"status": true, "nzo_ids": ["SABnzbd_nzo_abc123"]}`))
		}))
		defer server.Close()

		err := NewClient(server.URL+"/", "SAB-SECRET").AddURL(nzbURL, "mediahub", "tv-2734-s25e13")
		if err != nil {
			t.Fatalf("AddURL() error = %v", err)
		}

		if gotMethod != http.MethodPost || gotPath != "/api" {
			t.Errorf("request = %s %s, want POST /api", gotMethod, gotPath)
		}
		if gotRawQuery != "" {
			t.Errorf("URL query = %q, want everything in the form body", gotRawQuery)
		}
		want := map[string]string{
			"mode":    "addurl",
			"name":    nzbURL,
			"cat":     "mediahub",
			"nzbname": "tv-2734-s25e13",
			"apikey":  "SAB-SECRET",
			"output":  "json",
		}
		for key, value := range want {
			if gotForm[key] != value {
				t.Errorf("form %s = %q, want %q", key, gotForm[key], value)
			}
		}
	})

	t.Run("SABnzbd says no", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"status": false, "error": "API Key Incorrect"}`))
		}))
		defer server.Close()

		err := NewClient(server.URL, "SAB-SECRET").AddURL(nzbURL, "mediahub", "tv-2734-s25e13")
		if err == nil || !strings.Contains(err.Error(), "API Key Incorrect") {
			t.Fatalf("error = %v, want SABnzbd's message", err)
		}
	})

	t.Run("no job created", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"status": true, "nzo_ids": []}`))
		}))
		defer server.Close()

		if err := NewClient(server.URL, "key").AddURL(nzbURL, "mediahub", "job"); err == nil {
			t.Fatal("AddURL() error = nil, want an error when no job was created")
		}
	})

	t.Run("connection errors never contain either API key", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Forbidden", http.StatusForbidden)
		}))
		serverURL := server.URL
		server.Close()

		err := NewClient(serverURL, "SAB-SECRET").AddURL(nzbURL, "mediahub", "job")
		if err == nil {
			t.Fatal("AddURL() error = nil, want a connection error")
		}
		if strings.Contains(err.Error(), "SECRET") {
			t.Errorf("error %q contains an API key", err)
		}
	})

	t.Run("bad status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Forbidden", http.StatusForbidden)
		}))
		defer server.Close()

		err := NewClient(server.URL, "SAB-SECRET").AddURL(nzbURL, "mediahub", "job")
		if err == nil || !strings.Contains(err.Error(), "403") {
			t.Fatalf("error = %v, want one mentioning 403", err)
		}
	})
}
