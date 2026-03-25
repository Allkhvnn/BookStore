package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"bookstore/models"
)

var Categories = []models.Category{
	{ID: 1, Name: "Programming"},
	{ID: 2, Name: "Backend"},
}

var NextCategoryID = 3

func CategoriesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		GetCategories(w, r)
	case http.MethodPost:
		CreateCategory(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func GetCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Categories)
}

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var newCategory models.Category

	err := json.NewDecoder(r.Body).Decode(&newCategory)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(newCategory.Name) == "" {
		http.Error(w, "Category name is required", http.StatusBadRequest)
		return
	}

	newCategory.ID = NextCategoryID
	NextCategoryID++
	Categories = append(Categories, newCategory)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newCategory)
}
