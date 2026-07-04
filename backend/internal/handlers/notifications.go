package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"courseplanner/internal/database"
	"courseplanner/internal/models"
)

type notificationRequest struct {
	Title      string `json:"title"`
	Message    string `json:"message"`
	TargetType string `json:"targetType"`
	CourseID   *uint  `json:"courseId"`
}

func ListMyNotifications(c *gin.Context) {
	user, ok := getCurrentUser(c)
	if !ok {
		return
	}

	var reads []models.NotificationRead
	if err := database.DB.Preload("Notification").Where("user_id = ?", user.ID).Order("id desc").Find(&reads).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load notifications"})
		return
	}
	c.JSON(http.StatusOK, reads)
}

func CreateNotification(c *gin.Context) {
	user, ok := getCurrentUser(c)
	if !ok {
		return
	}

	var req notificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}
	if req.Title == "" || req.Message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "title and message are required"})
		return
	}

	target := models.NotificationTarget(req.TargetType)
	if target != models.NotificationTargetAll && target != models.NotificationTargetCourse {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid targetType"})
		return
	}
	if target == models.NotificationTargetCourse && req.CourseID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "courseId is required for course notifications"})
		return
	}

	notification := models.Notification{
		Title:      req.Title,
		Message:    req.Message,
		TargetType: target,
		CourseID:   req.CourseID,
		CreatedBy:  user.ID,
	}
	if err := database.DB.Create(&notification).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create notification"})
		return
	}

	var targetUsers []models.User
	switch target {
	case models.NotificationTargetAll:
		database.DB.Where("role = ?", models.RoleStudent).Find(&targetUsers)
	case models.NotificationTargetCourse:
		var enrollments []models.Enrollment
		database.DB.Where("course_id = ?", *req.CourseID).Find(&enrollments)
		userIDs := make([]uint, 0, len(enrollments))
		for _, enrollment := range enrollments {
			userIDs = append(userIDs, enrollment.UserID)
		}
		if len(userIDs) > 0 {
			database.DB.Where("id IN ?", userIDs).Find(&targetUsers)
		}
	}

	created := make([]models.NotificationRead, 0, len(targetUsers))
	for _, targetUser := range targetUsers {
		read := models.NotificationRead{NotificationID: notification.ID, UserID: targetUser.ID, IsRead: false}
		if err := database.DB.Create(&read).Error; err == nil {
			created = append(created, read)
		}
	}

	if Hub != nil {
		payload := gin.H{
			"type":       "notification.created",
			"title":      notification.Title,
			"message":    notification.Message,
			"targetType": notification.TargetType,
		}
		for _, targetUser := range targetUsers {
			Hub.BroadcastToUser(targetUser.ID, payload)
		}
	}

	c.JSON(http.StatusCreated, gin.H{"notification": notification, "assigned": len(created)})
}

func MarkNotificationRead(c *gin.Context) {
	user, ok := getCurrentUser(c)
	if !ok {
		return
	}

	notificationID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var read models.NotificationRead
	if err := database.DB.Where("notification_id = ? AND user_id = ?", notificationID, user.ID).First(&read).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "notification receipt not found"})
		return
	}

	now := time.Now()
	read.IsRead = true
	read.ReadAt = &now
	if err := database.DB.Save(&read).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update notification"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("notification %d marked as read", notificationID)})
}
