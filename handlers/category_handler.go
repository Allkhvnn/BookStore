package handlers

import (
	"net/http"
	"strings"

	"BookStoreGin/models"

	"github.com/gin-gonic/gin"
)

var Categories = []models.Category{
	{ID: 1, Name: "Programming"},
	{ID: 2, Name: "Backend"},
	{ID: 3, Name: "Fiction"},
}

var NextCategoryID = 4

func GetCategories(c *gin.Context) {
	c.JSON(http.StatusOK, Categories)
}

func CreateCategory(c *gin.Context) {
	var newCategory models.Category

	if err := c.ShouldBindJSON(&newCategory); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	if strings.TrimSpace(newCategory.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Category name is required"})
		return
	}

	newCategory.ID = NextCategoryID
	NextCategoryID++
	Categories = append(Categories, newCategory)

	c.JSON(http.StatusCreated, newCategory)
}
