package infrastructure

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func ServeBackend() {
	http.Handle("/", http.FileServer(http.Dir("web")))

	// API: list all characters
	http.HandleFunc("/api/characters", func(w http.ResponseWriter, r *http.Request) {
		characters, err := LoadCharacters()
		if err != nil {
			http.Error(w, "could not read characters directory", 500)
			return
		}
		var names []string
		for i := range characters {
			names = append(names, characters[i].CharacterName)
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
		data, err := LoadCharacter(name)
		if err != nil {
			http.Error(w, fmt.Sprintf("character %q not found", name), 404)
			return
		}
		jsonData, err := json.Marshal(data)
		if err != nil {
			http.Error(w, "failed to marshal character data", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write(jsonData)
	})

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
