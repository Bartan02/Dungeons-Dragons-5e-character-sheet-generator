package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const charactersDir = "infrastructure/characters"

func ServeBackend() {
	http.Handle("/", http.FileServer(http.Dir("web")))

	// API: list all characters
	http.HandleFunc("/api/characters", func(w http.ResponseWriter, r *http.Request) {
		files, err := os.ReadDir(charactersDir)
		if err != nil {
			http.Error(w, "could not read characters directory", 500)
			return
		}
		names := []string{}
		for _, f := range files {
			if !f.IsDir() && strings.HasSuffix(f.Name(), ".json") {
				names = append(names, strings.TrimSuffix(f.Name(), ".json"))
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(names)
	})

	// API: get single character
	http.HandleFunc("/api/character", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "missing name parameter", 400)
			return
		}
		filePath := filepath.Join(charactersDir, name+".json")
		data, err := os.ReadFile(filePath)
		if err != nil {
			http.Error(w, fmt.Sprintf("character %q not found", name), 404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write(data)
	})

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}