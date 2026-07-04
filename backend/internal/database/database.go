package database

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"courseplanner/internal/models"
)

type Config struct {
	Port         string
	JwtSecret    string
	DBPath       string
	ClientOrigin string
}

var (
	DB        *gorm.DB
	AppConfig Config
)

func loadConfig() Config {
	return Config{
		Port:         getEnv("PORT", "8080"),
		JwtSecret:    getEnv("JWT_SECRET", "super-secret-change-me"),
		DBPath:       getEnv("DB_PATH", "courseplanner.db"),
		ClientOrigin: getEnv("CLIENT_ORIGIN", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func Init() error {
	if DB != nil {
		return nil
	}

	AppConfig = loadConfig()
	db, err := gorm.Open(sqlite.Open(AppConfig.DBPath), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Course{},
		&models.Enrollment{},
		&models.Notification{},
		&models.NotificationRead{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	DB = db
	return nil
}

func Seed() error {
	if err := Init(); err != nil {
		return err
	}

	var count int64
	if err := DB.Model(&models.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	adminPassword, _ := bcrypt.GenerateFromPassword([]byte("Admin123!"), bcrypt.DefaultCost)
	studentPassword, _ := bcrypt.GenerateFromPassword([]byte("Student123!"), bcrypt.DefaultCost)

	admin := models.User{Name: "Admin User", Email: "admin@example.com", PasswordHash: string(adminPassword), Role: models.RoleAdmin}
	alice := models.User{Name: "Alice Student", Email: "alice@example.com", PasswordHash: string(studentPassword), Role: models.RoleStudent}
	bob := models.User{Name: "Bob Student", Email: "bob@example.com", PasswordHash: string(studentPassword), Role: models.RoleStudent}

	if err := DB.Create(&[]models.User{admin, alice, bob}).Error; err != nil {
		return err
	}

	courses := []models.Course{
		{
			Title:       "Web Development Fundamentals",
			Description: "Introduction to HTTP, REST APIs, and frontend tooling.",
			Instructor:  "Dr. Smith",
			Location:    "Room A101",
			DayOfWeek:   "Monday",
			StartTime:   "09:00",
			EndTime:     "11:00",
			Capacity:    30,
		},
		{
			Title:       "Database Systems",
			Description: "Relational modeling, SQL, and backend persistence.",
			Instructor:  "Prof. Chen",
			Location:    "Lab B202",
			DayOfWeek:   "Tuesday",
			StartTime:   "10:00",
			EndTime:     "12:00",
			Capacity:    20,
		},
		{
			Title:       "Cloud Deployment",
			Description: "CI/CD, containers, and modern application deployment.",
			Instructor:  "Ms. Lee",
			Location:    "Online",
			DayOfWeek:   "Thursday",
			StartTime:   "14:00",
			EndTime:     "16:00",
			Capacity:    25,
		},
	}
	if err := DB.Create(&courses).Error; err != nil {
		return err
	}

	var students []models.User
	if err := DB.Where("role = ?", models.RoleStudent).Find(&students).Error; err != nil {
		return err
	}
	var savedCourses []models.Course
	if err := DB.Find(&savedCourses).Error; err != nil {
		return err
	}
	if len(students) > 0 && len(savedCourses) > 1 {
		enrollment := models.Enrollment{UserID: students[0].ID, CourseID: savedCourses[0].ID}
		if err := DB.Create(&enrollment).Error; err != nil {
			return err
		}
	}

	notifications := []models.Notification{
		{
			Title:      "Welcome to the portal",
			Message:    "Use this system to browse courses, manage enrollments, and read announcements.",
			TargetType: models.NotificationTargetAll,
			CreatedBy:  1,
		},
		{
			Title:      "Database Systems starts next week",
			Message:    "Please bring your laptop for the first lab session.",
			TargetType: models.NotificationTargetCourse,
			CourseID:   &savedCourses[1].ID,
			CreatedBy:  1,
		},
	}
	if err := DB.Create(&notifications).Error; err != nil {
		return err
	}

	for _, user := range students {
		for _, notification := range notifications {
			assign := false
			switch notification.TargetType {
			case models.NotificationTargetAll:
				assign = true
			case models.NotificationTargetCourse:
				var enrolled int64
				DB.Model(&models.Enrollment{}).Where("user_id = ? AND course_id = ?", user.ID, *notification.CourseID).Count(&enrolled)
				assign = enrolled > 0
			}
			if assign {
				read := models.NotificationRead{NotificationID: notification.ID, UserID: user.ID, IsRead: false}
				if err := DB.Create(&read).Error; err != nil {
					return err
				}
			}
		}
	}

	_ = strconv.Itoa(int(time.Now().Unix()))
	return nil
}
