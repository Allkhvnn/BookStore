package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"bookstore/models"
)

var Books = []models.Book{
	{ID: 1, Title: "Go Basics", AuthorID: 1, CategoryID: 1, Price: 5000},
	{ID: 2, Title: "REST API Design", AuthorID: 2, CategoryID: 2, Price: 7000},
	{ID: 3, Title: "Learning Backend", AuthorID: 1, CategoryID: 2, Price: 6500},
}

var NextBookID = 4

func BooksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		GetBooks(w, r)
	case http.MethodPost:
		CreateBook(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func BookByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		GetBookByID(w, r, id)
	case http.MethodPut:
		UpdateBook(w, r, id)
	case http.MethodDelete:
		DeleteBook(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func GetBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	categoryIDStr := query.Get("category_id")
	authorIDStr := query.Get("author_id")
	title := strings.ToLower(query.Get("title"))

	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	page := 1
	limit := 5

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err == nil && l > 0 {
			limit = l
		}
	}

	var filtered []models.Book

	for _, book := range Books {
		match := true

		if categoryIDStr != "" {
			categoryID, err := strconv.Atoi(categoryIDStr)
			if err == nil && book.CategoryID != categoryID {
				match = false
			}
		}

		if authorIDStr != "" {
			authorID, err := strconv.Atoi(authorIDStr)
			if err == nil && book.AuthorID != authorID {
				match = false
			}
		}

		if title != "" && !strings.Contains(strings.ToLower(book.Title), title) {
			match = false
		}

		if match {
			filtered = append(filtered, book)
		}
	}

	start := (page - 1) * limit
	end := start + limit

	if start > len(filtered) {
		start = len(filtered)
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	result := map[string]interface{}{
		"page":  page,
		"limit": limit,
		"total": len(filtered),
		"data":  filtered[start:end],
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func GetBookByID(w http.ResponseWriter, r *http.Request, id int) {
	for _, book := range Books {
		if book.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(book)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	var newBook models.Book

	err := json.NewDecoder(r.Body).Decode(&newBook)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(newBook.Title) == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	if newBook.AuthorID <= 0 {
		http.Error(w, "AuthorID is required and must be > 0", http.StatusBadRequest)
		return
	}

	if newBook.CategoryID <= 0 {
		http.Error(w, "CategoryID is required and must be > 0", http.StatusBadRequest)
		return
	}

	if newBook.Price < 100 {
		http.Error(w, "Price must be at least 100", http.StatusBadRequest)
		return
	}

	if !authorExists(newBook.AuthorID) {
		http.Error(w, "Author does not exist", http.StatusBadRequest)
		return
	}

	if !categoryExists(newBook.CategoryID) {
		http.Error(w, "Category does not exist", http.StatusBadRequest)
		return
	}

	newBook.ID = NextBookID
	NextBookID++
	Books = append(Books, newBook)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newBook)
}

func UpdateBook(w http.ResponseWriter, r *http.Request, id int) {
	var updatedBook models.Book

	err := json.NewDecoder(r.Body).Decode(&updatedBook)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(updatedBook.Title) == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	if updatedBook.AuthorID <= 0 {
		http.Error(w, "AuthorID is required and must be > 0", http.StatusBadRequest)
		return
	}

	if updatedBook.CategoryID <= 0 {
		http.Error(w, "CategoryID is required and must be > 0", http.StatusBadRequest)
		return
	}

	if updatedBook.Price < 100 {
		http.Error(w, "Price must be at least 100", http.StatusBadRequest)
		return
	}

	if !authorExists(updatedBook.AuthorID) {
		http.Error(w, "Author does not exist", http.StatusBadRequest)
		return
	}

	if !categoryExists(updatedBook.CategoryID) {
		http.Error(w, "Category does not exist", http.StatusBadRequest)
		return
	}

	for i, book := range Books {
		if book.ID == id {
			updatedBook.ID = id
			Books[i] = updatedBook

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updatedBook)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}

func DeleteBook(w http.ResponseWriter, r *http.Request, id int) {
	for i, book := range Books {
		if book.ID == id {
			Books = append(Books[:i], Books[i+1:]...)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"message": "Book deleted successfully",
			})
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}

func authorExists(authorID int) bool {
	for _, author := range Authors {
		if author.ID == authorID {
			return true
		}
	}
	return false
}

func categoryExists(categoryID int) bool {
	for _, category := range Categories {
		if category.ID == categoryID {
			return true
		}
	}
	return false
}
