import { useEffect, useState } from 'react'
import { api } from '../api/client'
import type { Enrollment } from '../types'

interface DashboardResponse {
  courseCount: number
  unreadNotifications: number
  upcomingCourses: Enrollment[]
}

export function StudentDashboardPage() {
  const [data, setData] = useState<DashboardResponse | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api.get<DashboardResponse>('/api/dashboard/student').then(setData).catch((err) => setError(err.message))
  }, [])

  if (error) return <div className="card"><p className="error">{error}</p></div>
  if (!data) return <div className="card"><p>Loading dashboard...</p></div>

  return (
    <div className="page-grid">
      <section className="card stat-grid">
        <div>
          <h3>My courses</h3>
          <strong>{data.courseCount}</strong>
        </div>
        <div>
          <h3>Unread notifications</h3>
          <strong>{data.unreadNotifications}</strong>
        </div>
      </section>
      <section className="card">
        <h2>Upcoming courses</h2>
        {data.upcomingCourses.length === 0 ? <p>No enrolled courses yet.</p> : (
          <ul className="list">
            {data.upcomingCourses.map((item) => (
              <li key={item.id}>
                <strong>{item.course.title}</strong>
                <span>{item.course.dayOfWeek} {item.course.startTime}–{item.course.endTime}</span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  )
}
