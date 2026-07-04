import { useEffect, useMemo, useState } from 'react'
import { api } from '../api/client'
import type { Course } from '../types'
import { useAuth } from '../context/AuthContext'

export function CoursesPage() {
  const { user } = useAuth()
  const [courses, setCourses] = useState<Course[]>([])
  const [query, setQuery] = useState('')
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  const loadCourses = () => {
    api.get<Course[]>(`/api/courses${query ? `?q=${encodeURIComponent(query)}` : ''}`)
      .then(setCourses)
      .catch((err) => setError(err.message))
  }

  useEffect(() => {
    loadCourses()
  }, [])

  const handleEnroll = async (courseId: number) => {
    try {
      await api.post('/api/enrollments', { courseId })
      setMessage('Enrolled successfully')
      loadCourses()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to enroll')
    }
  }

  const visibleCourses = useMemo(() => courses, [courses])

  return (
    <div className="page-grid">
      <section className="card">
        <div className="row between">
          <h2>Course catalog</h2>
          <div className="row gap">
            <input placeholder="Search by title or instructor" value={query} onChange={(e) => setQuery(e.target.value)} />
            <button onClick={loadCourses}>Search</button>
          </div>
        </div>
        {error && <p className="error">{error}</p>}
        {message && <p className="success">{message}</p>}
        <div className="cards-grid">
          {visibleCourses.map((course) => (
            <article className="card nested-card" key={course.id}>
              <h3>{course.title}</h3>
              <p>{course.description}</p>
              <p><strong>{course.instructor}</strong> · {course.location}</p>
              <p>{course.dayOfWeek} {course.startTime}–{course.endTime}</p>
              <p>{course.enrolledCount ?? 0} / {course.capacity} students</p>
              {user?.role === 'student' && <button onClick={() => handleEnroll(course.id)}>Enroll</button>}
            </article>
          ))}
        </div>
      </section>
    </div>
  )
}
