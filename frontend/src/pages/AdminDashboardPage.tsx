import { useEffect, useState } from 'react'
import { api } from '../api/client'

interface PopularCourse {
  id: number
  title: string
  enrolledCount: number
}

interface DashboardResponse {
  studentCount: number
  courseCount: number
  enrollmentCount: number
  popularCourses: PopularCourse[]
}

export function AdminDashboardPage() {
  const [data, setData] = useState<DashboardResponse | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api.get<DashboardResponse>('/api/dashboard/admin').then(setData).catch((err) => setError(err.message))
  }, [])

  if (error) return <div className="card"><p className="error">{error}</p></div>
  if (!data) return <div className="card"><p>Loading dashboard...</p></div>

  return (
    <div className="page-grid">
      <section className="card stat-grid">
        <div><h3>Students</h3><strong>{data.studentCount}</strong></div>
        <div><h3>Courses</h3><strong>{data.courseCount}</strong></div>
        <div><h3>Enrollments</h3><strong>{data.enrollmentCount}</strong></div>
      </section>
      <section className="card">
        <h2>Popular courses</h2>
        <ul className="list">
          {data.popularCourses.map((course) => (
            <li key={course.id}>
              <strong>{course.title}</strong>
              <span>{course.enrolledCount} enrolled</span>
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}
