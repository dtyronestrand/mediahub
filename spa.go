package main

import (
	"net/http"
	"path"
	"path/filepath"
)

func spaHandler(folder string) http.Handler {
	files := http.FileServer(http.Dir(folder))
	indexPath := filepath.Join(folder, "index.html")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if path.Ext(r.URL.Path) != "" {
			files.ServeHTTP(w, r)
			return
		}
		file, err := http.Dir(folder).Open(r.URL.Path)
		if err != nil {
			http.ServeFile(w, r, indexPath)
			return
		}
		file.Close()
		files.ServeHTTP(w, r)
	})
}
