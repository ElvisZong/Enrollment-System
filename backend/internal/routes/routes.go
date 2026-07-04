package routes

import (
	"fmt"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"courseplanner/internal/database"
	"courseplanner/internal/handlers"
	"courseplanner/internal/middleware"
	"courseplanner/internal/models"
)

func SetupRouter() (*gin.Engine, error) {
	if err := database.Init(); err != nil {
		return nil, err
	}

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{database.AppConfig.ClientOrigin},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": fmt.Sprintf("running on %s", database.AppConfig.Port)})
	})

	api := router.Group("/api")
	{
		auth := api.Group("/auth")
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
		auth.GET("/me", middleware.AuthRequired(), handlers.Me)

		courses := api.Group("/courses")
		courses.GET("", handlers.ListCourses)
		courses.GET(":id", handlers.GetCourse)
		courses.POST("", middleware.AuthRequired(), middleware.RequireRole(models.RoleAdmin), handlers.CreateCourse)
		courses.PUT(":id", middleware.AuthRequired(), middleware.RequireRole(models.RoleAdmin), handlers.UpdateCourse)
		courses.DELETE(":id", middleware.AuthRequired(), middleware.RequireRole(models.RoleAdmin), handlers.DeleteCourse)
		courses.GET(":id/enrollments", middleware.AuthRequired(), middleware.RequireRole(models.RoleAdmin), handlers.ListEnrollmentsForCourse)

		enrollments := api.Group("/enrollments", middleware.AuthRequired())
		enrollments.GET("/me", middleware.RequireRole(models.RoleStudent), handlers.ListMyEnrollments)
		enrollments.POST("", middleware.RequireRole(models.RoleStudent), handlers.CreateEnrollment)
		enrollments.DELETE(":courseId", middleware.RequireRole(models.RoleStudent), handlers.DeleteEnrollment)

		notifications := api.Group("/notifications", middleware.AuthRequired())
		notifications.GET("/me", handlers.ListMyNotifications)
		notifications.PUT(":id/read", middleware.RequireRole(models.RoleStudent), handlers.MarkNotificationRead)
		notifications.POST("", middleware.RequireRole(models.RoleAdmin), handlers.CreateNotification)

		dashboard := api.Group("/dashboard", middleware.AuthRequired())
		dashboard.GET("/student", middleware.RequireRole(models.RoleStudent), handlers.StudentDashboard)
		dashboard.GET("/admin", middleware.RequireRole(models.RoleAdmin), handlers.AdminDashboard)

		admin := api.Group("/admin", middleware.AuthRequired(), middleware.RequireRole(models.RoleAdmin))
		admin.GET("/students", handlers.ListStudents)
	}

	router.GET("/ws/notifications", handlers.NotificationsSocket)

	return router, nil
}
