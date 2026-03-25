package main

import (
	"fmt"
	"net/http"

	"bookstore/handlers"
)

func main() {
	http.HandleFunc("/books", handlers.BooksHandler)
	http.HandleFunc("/books/", handlers.BookByIDHandler)

	http.HandleFunc("/authors", handlers.AuthorsHandler)
	http.HandleFunc("/categories", handlers.CategoriesHandler)

	fmt.Println("Server started at http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
