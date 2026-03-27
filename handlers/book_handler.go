package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"BookStoreGin/models"

	"github.com/gin-gonic/gin"
)

var Books = []models.Book{
	{ID: 1, Title: "Go Basics", AuthorID: 1, CategoryID: 1, Price: 5000},
	{ID: 2, Title: "REST API Design", AuthorID: 2, CategoryID: 2, Price: 7000},
	{ID: 3, Title: "Harry Potter", AuthorID: 1, CategoryID: 3, Price: 9000},
}

var NextBookID = 4

func GetBooks(c *gin.Context) {
	category := strings.ToLower(strings.TrimSpace(c.Query("category")))
	categoryIDStr := c.Query("category_id")
	authorIDStr := c.Query("author_id")
	title := strings.ToLower(strings.TrimSpace(c.Query("title")))

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 5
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

		if category != "" {
			catName := getCategoryNameByID(book.CategoryID)
			if strings.ToLower(catName) != category {
				match = false
			}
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

	c.JSON(http.StatusOK, gin.H{
		"page":  page,
		"limit": limit,
		"total": len(filtered),
		"data":  filtered[start:end],
	})
}

func GetBookByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	for _, book := range Books {
		if book.ID == id {
			c.JSON(http.StatusOK, book)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}

func CreateBook(c *gin.Context) {
	var newBook models.Book

	if err := c.ShouldBindJSON(&newBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	if errMsg := validateBook(newBook); errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}

	newBook.ID = NextBookID
	NextBookID++
	Books = append(Books, newBook)

	c.JSON(http.StatusCreated, newBook)
}

func UpdateBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	var updatedBook models.Book
	if err := c.ShouldBindJSON(&updatedBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	if errMsg := validateBook(updatedBook); errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}

	for i, book := range Books {
		if book.ID == id {
			updatedBook.ID = id
			Books[i] = updatedBook
			c.JSON(http.StatusOK, updatedBook)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}

func DeleteBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	for i, book := range Books {
		if book.ID == id {
			Books = append(Books[:i], Books[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Book deleted successfully"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
}

func validateBook(book models.Book) string {
	if strings.TrimSpace(book.Title) == "" {
		return "Title is required"
	}

	if book.AuthorID <= 0 {
		return "AuthorID is required and must be > 0"
	}

	if book.CategoryID <= 0 {
		return "CategoryID is required and must be > 0"
	}

	if book.Price < 100 {
		return "Price must be at least 100"
	}

	if !authorExists(book.AuthorID) {
		return "Author does not exist"
	}

	if !categoryExists(book.CategoryID) {
		return "Category does not exist"
	}

	return ""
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

func getCategoryNameByID(categoryID int) string {
	for _, category := range Categories {
		if category.ID == categoryID {
			return category.Name
		}
	}
	return ""
}
