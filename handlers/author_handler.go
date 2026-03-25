package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"bookstore/models"
)

var Authors = []models.Author{
	{ID: 1, Name: "Robert Martin"},
	{ID: 2, Name: "Martin Fowler"},
}

var NextAuthorID = 3

func AuthorsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		GetAuthors(w, r)
	case http.MethodPost:
		CreateAuthor(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Authors)
}

func CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var newAuthor models.Author

	err := json.NewDecoder(r.Body).Decode(&newAuthor)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(newAuthor.Name) == "" {
		http.Error(w, "Author name is required", http.StatusBadRequest)
		return
	}

	newAuthor.ID = NextAuthorID
	NextAuthorID++
	Authors = append(Authors, newAuthor)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newAuthor)
}
