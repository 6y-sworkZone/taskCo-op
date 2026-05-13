package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetTags(c *gin.Context) {
	var tags []Tag
	if err := db.Find(&tags).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tags"})
		return
	}

	c.JSON(http.StatusOK, tags)
}

func CreateTag(c *gin.Context) {
	userRole := c.GetString("user_role")

	if userRole != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only admin can create tags"})
		return
	}

	var input struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tag := Tag{Name: input.Name}
	if err := db.Create(&tag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create tag"})
		return
	}

	c.JSON(http.StatusCreated, tag)
}

func DeleteTag(c *gin.Context) {
	userRole := c.GetString("user_role")

	if userRole != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only admin can delete tags"})
		return
	}

	tagID := c.Param("id")

	if err := db.Delete(&Tag{}, tagID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete tag"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tag deleted successfully"})
}
