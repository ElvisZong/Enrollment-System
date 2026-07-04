export type Role = 'student' | 'admin'

export interface User {
  id: number
  name: string
  email: string
  role: Role
}

export interface Course {
  id: number
  title: string
  description: string
  instructor: string
  location: string
  dayOfWeek: string
  startTime: string
  endTime: string
  capacity: number
  enrolledCount?: number
}

export interface Enrollment {
  id: number
  userId: number
  courseId: number
  enrolledAt: string
  course: Course
}

export interface NotificationItem {
  id: number
  notificationId: number
  userId: number
  isRead: boolean
  readAt?: string | null
  notification: {
    id: number
    title: string
    message: string
    targetType: string
    courseId?: number | null
    createdBy: number
    createdAt: string
  }
}
