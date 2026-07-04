import { useEffect, useState } from 'react'
import { api } from '../api/client'
import type { Enrollment } from '../types'

export function MyEnrollmentsPage() {
  const [enrollments, setEnrollments] = useState<Enrollment[]>([])
  const [error, setError] = useState('')

  const load = () => {
    api.get<Enrollment[]>('/api/enrollments/me').then(setEnrollments).catch((err) => setError(err.message))
  }

  useEffect(() => {
    load()
  }, [])

  const handleDrop = async (courseId: number) => {
    try {
      await api.delete(`/api/enrollments/${courseId}`)
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to drop course')
    }
  }

  return (
    <section className="card">
      <h2>My enrollments</h2>
      {error && <p className="error">{error}</p>}
      {enrollments.length === 0 ? <p>No enrollments yet.</p> : (
        <ul className="list">
          {enrollments.map((item) => (
            <li key={item.id}>
              <div>
                <strong>{item.course.title}</strong>
                <div className="muted">{item.course.dayOfWeek} {item.course.startTime}–{item.course.endTime}</div>
              </div>
              <button className="secondary" onClick={() => handleDrop(item.courseId)}>Drop</button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
