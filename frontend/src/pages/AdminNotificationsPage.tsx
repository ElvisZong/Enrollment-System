import { FormEvent, useEffect, useState } from 'react'
import { api } from '../api/client'
import type { Course } from '../types'

export function AdminNotificationsPage() {
  const [courses, setCourses] = useState<Course[]>([])
  const [title, setTitle] = useState('')
  const [message, setMessage] = useState('')
  const [targetType, setTargetType] = useState('all')
  const [courseId, setCourseId] = useState<number | undefined>(undefined)
  const [status, setStatus] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    api.get<Course[]>('/api/courses').then(setCourses).catch((err) => setError(err.message))
  }, [])

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    setStatus('')
    setError('')
    try {
      await api.post('/api/notifications', {
        title,
        message,
        targetType,
        courseId: targetType === 'course' ? courseId : undefined,
      })
      setTitle('')
      setMessage('')
      setCourseId(undefined)
      setStatus('Notification sent successfully.')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to send notification')
    }
  }

  return (
    <section className="card">
      <h2>Send notification</h2>
      {status && <p className="success">{status}</p>}
      {error && <p className="error">{error}</p>}
      <form className="form-grid" onSubmit={handleSubmit}>
        <label>Title<input value={title} onChange={(e) => setTitle(e.target.value)} /></label>
        <label>Message<textarea value={message} onChange={(e) => setMessage(e.target.value)} /></label>
        <label>
          Target
          <select value={targetType} onChange={(e) => setTargetType(e.target.value)}>
            <option value="all">All students</option>
            <option value="course">One course</option>
          </select>
        </label>
        {targetType === 'course' && (
          <label>
            Course
            <select value={courseId ?? ''} onChange={(e) => setCourseId(Number(e.target.value))}>
              <option value="">Select a course</option>
              {courses.map((course) => <option key={course.id} value={course.id}>{course.title}</option>)}
            </select>
          </label>
        )}
        <button type="submit">Send notification</button>
      </form>
    </section>
  )
}
