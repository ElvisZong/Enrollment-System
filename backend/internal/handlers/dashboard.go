package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"courseplanner/internal/database"
	"courseplanner/internal/models"
)

func StudentDashboard(c *gin.Context) {
	user, ok := getCurrentUser(c)
	if !ok {
		return
	}

	var enrollmentCount int64
	database.DB.Model(&models.Enrollment{}).Where("user_id = ?", user.ID).Count(&enrollmentCount)

	var unreadNotifications int64
	database.DB.Model(&models.NotificationRead{}).Where("user_id = ? AND is_read = ?", user.ID, false).Count(&unreadNotifications)

	var upcoming []models.Enrollment
	database.DB.Preload("Course").Where("user_id = ?", user.ID).Limit(3).Find(&upcoming)

	c.JSON(http.StatusOK, gin.H{
		"courseCount":         enrollmentCount,
		"unreadNotifications": unreadNotifications,
		"upcomingCourses":     upcoming,
	})
}

func AdminDashboard(c *gin.Context) {
	var studentCount int64
	var courseCount int64
	var enrollmentCount int64

	database.DB.Model(&models.User{}).Where("role = ?", models.RoleStudent).Count(&studentCount)
	database.DB.Model(&models.Course{}).Count(&courseCount)
	database.DB.Model(&models.Enrollment{}).Count(&enrollmentCount)

	type popularCourse struct {
		ID            uint   `json:"id"`
		Title         string `json:"title"`
		EnrolledCount int64  `json:"enrolledCount"`
	}

	var courses []models.Course
	database.DB.Find(&courses)
	popular := make([]popularCourse, 0, len(courses))
	for _, course := range courses {
		var count int64
		database.DB.Model(&models.Enrollment{}).Where("course_id = ?", course.ID).Count(&count)
		popular = append(popular, popularCourse{ID: course.ID, Title: course.Title, EnrolledCount: count})
	}

	c.JSON(http.StatusOK, gin.H{
		"studentCount":    studentCount,
		"courseCount":     courseCount,
		"enrollmentCount": enrollmentCount,
		"popularCourses":  popular,
	})
}
