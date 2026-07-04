package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"courseplanner/internal/database"
	"courseplanner/internal/models"
)

type courseRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Instructor  string `json:"instructor"`
	Location    string `json:"location"`
	DayOfWeek   string `json:"dayOfWeek"`
	StartTime   string `json:"startTime"`
	EndTime     string `json:"endTime"`
	Capacity    int    `json:"capacity"`
}

type courseWithStats struct {
	models.Course
	EnrolledCount int64 `json:"enrolledCount"`
}

func ListCourses(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))

	dbQuery := database.DB.Model(&models.Course{})
	if query != "" {
		pattern := "%" + strings.ToLower(query) + "%"
		dbQuery = dbQuery.Where(
			"LOWER(title) LIKE ? OR LOWER(instructor) LIKE ? OR LOWER(day_of_week) LIKE ?",
			pattern, pattern, pattern,
		)
	}

	var courses []models.Course
	if err := dbQuery.Order("day_of_week, start_time").Find(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load courses"})
		return
	}

	result := make([]courseWithStats, 0, len(courses))
	for _, course := range courses {
		var enrolledCount int64
		database.DB.Model(&models.Enrollment{}).Where("course_id = ?", course.ID).Count(&enrolledCount)
		result = append(result, courseWithStats{Course: course, EnrolledCount: enrolledCount})
	}

	c.JSON(http.StatusOK, result)
}

func GetCourse(c *gin.Context) {
	courseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var course models.Course
	if err := database.DB.First(&course, courseID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "course not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to load course"})
		return
	}

	var enrolledCount int64
	database.DB.Model(&models.Enrollment{}).Where("course_id = ?", course.ID).Count(&enrolledCount)
	c.JSON(http.StatusOK, courseWithStats{Course: course, EnrolledCount: enrolledCount})
}

func CreateCourse(c *gin.Context) {
	var req courseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}
	if strings.TrimSpace(req.Title) == "" || req.Capacity <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "title and positive capacity are required"})
		return
	}

	course := models.Course{
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Instructor:  strings.TrimSpace(req.Instructor),
		Location:    strings.TrimSpace(req.Location),
		DayOfWeek:   strings.TrimSpace(req.DayOfWeek),
		StartTime:   strings.TrimSpace(req.StartTime),
		EndTime:     strings.TrimSpace(req.EndTime),
		Capacity:    req.Capacity,
	}

	if err := database.DB.Create(&course).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create course"})
		return
	}

	c.JSON(http.StatusCreated, course)
}

func UpdateCourse(c *gin.Context) {
	courseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var course models.Course
	if err := database.DB.First(&course, courseID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "course not found"})
		return
	}

	var req courseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}

	course.Title = strings.TrimSpace(req.Title)
	course.Description = strings.TrimSpace(req.Description)
	course.Instructor = strings.TrimSpace(req.Instructor)
	course.Location = strings.TrimSpace(req.Location)
	course.DayOfWeek = strings.TrimSpace(req.DayOfWeek)
	course.StartTime = strings.TrimSpace(req.StartTime)
	course.EndTime = strings.TrimSpace(req.EndTime)
	course.Capacity = req.Capacity

	if err := database.DB.Save(&course).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update course"})
		return
	}

	c.JSON(http.StatusOK, course)
}

func DeleteCourse(c *gin.Context) {
	courseID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	if err := database.DB.Where("course_id = ?", courseID).Delete(&models.Enrollment{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to delete course enrollments"})
		return
	}
	if err := database.DB.Delete(&models.Course{}, courseID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to delete course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "course deleted"})
}
