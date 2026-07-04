package models

import "time"

type UserRole string

const (
	RoleStudent UserRole = "student"
	RoleAdmin   UserRole = "admin"
)

type NotificationTarget string

const (
	NotificationTargetAll    NotificationTarget = "all"
	NotificationTargetCourse NotificationTarget = "course"
)

type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name"`
	Email        string    `json:"email" gorm:"uniqueIndex"`
	PasswordHash string    `json:"-"`
	Role         UserRole  `json:"role"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Course struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Instructor  string    `json:"instructor"`
	Location    string    `json:"location"`
	DayOfWeek   string    `json:"dayOfWeek"`
	StartTime   string    `json:"startTime"`
	EndTime     string    `json:"endTime"`
	Capacity    int       `json:"capacity"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Enrollment struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"userId" gorm:"index:idx_user_course,unique"`
	CourseID   uint      `json:"courseId" gorm:"index:idx_user_course,unique"`
	EnrolledAt time.Time `json:"enrolledAt"`
	User       User      `json:"user"`
	Course     Course    `json:"course"`
}

type Notification struct {
	ID         uint               `json:"id" gorm:"primaryKey"`
	Title      string             `json:"title"`
	Message    string             `json:"message"`
	TargetType NotificationTarget `json:"targetType"`
	CourseID   *uint              `json:"courseId"`
	CreatedBy  uint               `json:"createdBy"`
	CreatedAt  time.Time          `json:"createdAt"`
}

type NotificationRead struct {
	ID             uint         `json:"id" gorm:"primaryKey"`
	NotificationID uint         `json:"notificationId" gorm:"index:idx_notification_user,unique"`
	UserID         uint         `json:"userId" gorm:"index:idx_notification_user,unique"`
	IsRead         bool         `json:"isRead"`
	ReadAt         *time.Time   `json:"readAt"`
	Notification   Notification `json:"notification"`
}
