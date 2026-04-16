package handlers

import (
	"ginExample/config"
	"ginExample/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func AddToFavorites(c *gin.Context) {
	userID, _ := c.Get("user_id")

	bookID, _ := strconv.Atoi(c.Param("id"))

	var book models.Book
	if err := config.DB.First(&book, bookID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	fav := models.FavoriteBook{
		UserID: userID.(uint),
		BookID: uint(bookID),
	}

	config.DB.Create(&fav)

	c.JSON(http.StatusOK, gin.H{"message": "Added to favorites"})
}

func RemoveFromFavorites(c *gin.Context) {
	userID, _ := c.Get("user_id")
	bookID := c.Param("id")

	config.DB.Where("user_id = ? AND book_id = ?", userID, bookID).
		Delete(&models.FavoriteBook{})

	c.JSON(http.StatusOK, gin.H{"message": "Removed from favorites"})
}

func GetFavoriteBooks(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var favorites []models.FavoriteBook
	config.DB.Where("user_id = ?", userID).Find(&favorites)

	var books []models.Book

	for _, fav := range favorites {
		var book models.Book
		config.DB.First(&book, fav.BookID)
		books = append(books, book)
	}

	c.JSON(http.StatusOK, books)
}
