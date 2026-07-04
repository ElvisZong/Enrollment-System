package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"courseplanner/internal/database"
	"courseplanner/internal/models"
)

func ListStudents(c *gin.Context) {
	var students []models.User
	if err := database.DB.Where("role = ?", models.RoleStudent).Order("created_at desc").Find(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load students"})
		return
	}
	c.JSON(http.StatusOK, students)
}
