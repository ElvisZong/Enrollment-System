import { useEffect, useState } from 'react'
import { api } from '../api/client'
import type { User } from '../types'

export function AdminStudentsPage() {
  const [students, setStudents] = useState<User[]>([])
  const [error, setError] = useState('')

  useEffect(() => {
    api.get<User[]>('/api/admin/students').then(setStudents).catch((err) => setError(err.message))
  }, [])

  return (
    <section className="card">
      <h2>Students</h2>
      {error && <p className="error">{error}</p>}
      <ul className="list stacked">
        {students.map((student) => (
          <li key={student.id}>
            <div>
              <strong>{student.name}</strong>
              <p>{student.email}</p>
            </div>
            <span className="pill">{student.role}</span>
          </li>
        ))}
      </ul>
    </section>
  )
}
