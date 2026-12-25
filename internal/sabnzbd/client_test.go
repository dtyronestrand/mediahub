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
func TestHistory(t *testing.T) {
	t.Run("returns finished jobs for the category", func(t *testing.T) {
		var gotForm map[string]string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm() error = %v", err)
			}
			gotForm = map[string]string{"mode": r.PostForm.Get("mode"), "cat": r.PostForm.Get("cat"), "apikey": r.PostForm.Get("apikey")}
			w.Write([]byte(`{"history": {"noofslots": 2, "slots": [
				{"nzo_id": "SABnzbd_nzo_1", "name": "tv-2734-s25e13", "category": "mediahub", "status": "Completed",
				 "storage": "/downloads/complete/mediahub/tv-2734-s25e13", "fail_message": "", "completed": 1766700000},
				{"nzo_id": "SABnzbd_nzo_2", "name": "movie-603", "category": "mediahub", "status": "Failed",
				 "storage": "", "fail_message": "Repair failed, not enough repair blocks"}
			]}}`))
		}))
		defer server.Close()

		jobs, err := NewClient(server.URL, "SAB-SECRET").History("mediahub")
		if err != nil {
			t.Fatalf("History() error = %v", err)
		}

		if gotForm["mode"] != "history" || gotForm["cat"] != "mediahub" || gotForm["apikey"] != "SAB-SECRET" {
			t.Errorf("form = %v, want mode=history cat=mediahub with the API key", gotForm)
		}
		if len(jobs) != 2 {
			t.Fatalf("got %d jobs, want 2", len(jobs))
		}
		want := Job{ID: "SABnzbd_nzo_1", Name: "tv-2734-s25e13", Category: "mediahub", Status: StatusCompleted, Storage: "/downloads/complete/mediahub/tv-2734-s25e13", Completed: 1766700000}
		if jobs[0] != want {
			t.Errorf("jobs[0] = %+v, want %+v", jobs[0], want)
		}
		if jobs[1].Status != StatusFailed || jobs[1].FailMessage == "" {
			t.Errorf("jobs[1] = %+v, want a failed job with its message", jobs[1])
		}
	})

	t.Run("empty history", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"history": {"noofslots": 0, "slots": []}}`))
		}))
		defer server.Close()

		jobs, err := NewClient(server.URL, "key").History("mediahub")
		if err != nil || len(jobs) != 0 {
			t.Errorf("History() = %v, %v; want no jobs and no error", jobs, err)
		}
	})

	t.Run("bad status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Forbidden", http.StatusForbidden)
		}))
		defer server.Close()

		if _, err := NewClient(server.URL, "key").History("mediahub"); err == nil || !strings.Contains(err.Error(), "403") {
			t.Errorf("History() error = %v, want one mentioning 403", err)
		}
	})
}
