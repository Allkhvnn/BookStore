package handlers

import (
	"net/http"
	"strings"

	"BookStoreGin/models"

	"github.com/gin-gonic/gin"
)

var Authors = []models.Author{
	{ID: 1, Name: "Robert Martin"},
	{ID: 2, Name: "Martin Fowler"},
}

var NextAuthorID = 3

func GetAuthors(c *gin.Context) {
	c.JSON(http.StatusOK, Authors)
}

func CreateAuthor(c *gin.Context) {
	var newAuthor models.Author

	if err := c.ShouldBindJSON(&newAuthor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	if strings.TrimSpace(newAuthor.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Author name is required"})
		return
	}

	newAuthor.ID = NextAuthorID
	NextAuthorID++
	Authors = append(Authors, newAuthor)

	c.JSON(http.StatusCreated, newAuthor)
}
