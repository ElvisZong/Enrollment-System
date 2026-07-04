package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"courseplanner/internal/database"
	"courseplanner/internal/models"
)

type enrollRequest struct {
	CourseID uint `json:"courseId"`
}

func ListMyEnrollments(c *gin.Context) {
	user, ok := getCurrentUser(c)
	if !ok {
		return
	}

	var enrollments []models.Enrollment
	if err := database.DB.Preload("Course").Where("user_id = ?", user.ID).Order("enrolled_at desc").Find(&enrollments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load enrollments"})
		return
	}
	c.JSON(http.StatusOK, enrollments)
}

func CreateEnrollment(c *gin.Context) {
	user, ok := getCurrentUser(c)
	if !ok {
		return
	}

	var req enrollRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.CourseID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "courseId is required"})
		return
	}

	var course models.Course
	if err := database.DB.First(&course, req.CourseID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "course not found"})
		return
	}

	var existing models.Enrollment
	if err := database.DB.Where("user_id = ? AND course_id = ?", user.ID, req.CourseID).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"message": "already enrolled"})
		return
	}

	var enrolledCount int64
	database.DB.Model(&models.Enrollment{}).Where("course_id = ?", req.CourseID).Count(&enrolledCount)
	if enrolledCount >= int64(course.Capacity) {
		c.JSON(http.StatusConflict, gin.H{"message": "course is full"})
		return
	}

	var currentEnrollments []models.Enrollment
	if err := database.DB.Preload("Course").Where("user_id = ?", user.ID).Find(&currentEnrollments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load current enrollments"})
		return
	}

	for _, enrollment := range currentEnrollments {
		if enrollment.Course.DayOfWeek == course.DayOfWeek && timesOverlap(enrollment.Course.StartTime, enrollment.Course.EndTime, course.StartTime, course.EndTime) {
			c.JSON(http.StatusConflict, gin.H{"message": "time conflict with another enrolled course"})
			return
		}
	}

	enrollment := models.Enrollment{UserID: user.ID, CourseID: req.CourseID, EnrolledAt: time.Now()}
	if err := database.DB.Create(&enrollment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create enrollment"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "enrolled successfully"})
}

func DeleteEnrollment(c *gin.Context) {
	user, ok := getCurrentUser(c)
	if !ok {
		return
	}

	courseID, ok := parseUintParam(c, "courseId")
	if !ok {
		return
	}

	result := database.DB.Where("user_id = ? AND course_id = ?", user.ID, courseID).Delete(&models.Enrollment{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to delete enrollment"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "enrollment not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "enrollment removed"})
}

func ListEnrollmentsForCourse(c *gin.Context) {
	courseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var enrollments []models.Enrollment
	if err := database.DB.Preload("User").Where("course_id = ?", courseID).Find(&enrollments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load course enrollments"})
		return
	}
	c.JSON(http.StatusOK, enrollments)
}

func EnrollmentExists(userID, courseID uint) bool {
	var enrollment models.Enrollment
	err := database.DB.Where("user_id = ? AND course_id = ?", userID, courseID).First(&enrollment).Error
	return err == nil || err != gorm.ErrRecordNotFound
}
