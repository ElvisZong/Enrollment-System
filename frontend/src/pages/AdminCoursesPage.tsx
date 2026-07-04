import { FormEvent, useEffect, useState } from 'react'
import { api } from '../api/client'
import type { Course } from '../types'

const emptyCourse = {
  title: '',
  description: '',
  instructor: '',
  location: '',
  dayOfWeek: 'Monday',
  startTime: '09:00',
  endTime: '11:00',
  capacity: 20,
}

export function AdminCoursesPage() {
  const [courses, setCourses] = useState<Course[]>([])
  const [form, setForm] = useState(emptyCourse)
  const [editingId, setEditingId] = useState<number | null>(null)
  const [error, setError] = useState('')

  const load = () => {
    api.get<Course[]>('/api/courses').then(setCourses).catch((err) => setError(err.message))
  }

  useEffect(() => {
    load()
  }, [])

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    try {
      if (editingId) {
        await api.put(`/api/courses/${editingId}`, form)
      } else {
        await api.post('/api/courses', form)
      }
      setForm(emptyCourse)
      setEditingId(null)
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save course')
    }
  }

  const edit = (course: Course) => {
    setEditingId(course.id)
    setForm({
      title: course.title,
      description: course.description,
      instructor: course.instructor,
      location: course.location,
      dayOfWeek: course.dayOfWeek,
      startTime: course.startTime,
      endTime: course.endTime,
      capacity: course.capacity,
    })
  }

  const remove = async (id: number) => {
    try {
      await api.delete(`/api/courses/${id}`)
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete course')
    }
  }

  return (
    <div className="page-grid two-columns">
      <section className="card">
        <h2>{editingId ? 'Edit course' : 'Create course'}</h2>
        {error && <p className="error">{error}</p>}
        <form className="form-grid" onSubmit={submit}>
          <label>Title<input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} /></label>
          <label>Instructor<input value={form.instructor} onChange={(e) => setForm({ ...form, instructor: e.target.value })} /></label>
          <label>Description<textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} /></label>
          <label>Location<input value={form.location} onChange={(e) => setForm({ ...form, location: e.target.value })} /></label>
          <label>Day<input value={form.dayOfWeek} onChange={(e) => setForm({ ...form, dayOfWeek: e.target.value })} /></label>
          <label>Start<input value={form.startTime} onChange={(e) => setForm({ ...form, startTime: e.target.value })} /></label>
          <label>End<input value={form.endTime} onChange={(e) => setForm({ ...form, endTime: e.target.value })} /></label>
          <label>Capacity<input type="number" value={form.capacity} onChange={(e) => setForm({ ...form, capacity: Number(e.target.value) })} /></label>
          <button type="submit">{editingId ? 'Update course' : 'Create course'}</button>
        </form>
      </section>
      <section className="card">
        <h2>Course list</h2>
        <ul className="list stacked">
          {courses.map((course) => (
            <li key={course.id}>
              <div>
                <strong>{course.title}</strong>
                <p>{course.instructor} · {course.dayOfWeek} {course.startTime}–{course.endTime}</p>
              </div>
              <div className="row gap">
                <button className="secondary" onClick={() => edit(course)}>Edit</button>
                <button onClick={() => remove(course.id)}>Delete</button>
              </div>
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}
