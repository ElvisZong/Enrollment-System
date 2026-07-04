package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"courseplanner/internal/database"
	"courseplanner/internal/models"
)

func getCurrentUser(c *gin.Context) (*models.User, bool) {
	rawUserID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "missing user id"})
		return nil, false
	}

	userID, ok := rawUserID.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid user id"})
		return nil, false
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "user not found"})
		return nil, false
	}
	return &user, true
}

func parseUintParam(c *gin.Context, key string) (uint, bool) {
	value := c.Param(key)
	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid parameter: " + key})
		return 0, false
	}
	return uint(parsed), true
}

func timesOverlap(startA, endA, startB, endB string) bool {
	layout := "15:04"
	aStart, errA := time.Parse(layout, startA)
	aEnd, errB := time.Parse(layout, endA)
	bStart, errC := time.Parse(layout, startB)
	bEnd, errD := time.Parse(layout, endB)
	if errA != nil || errB != nil || errC != nil || errD != nil {
		return false
	}
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}
