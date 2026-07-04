// import { FormEvent, useState } from 'react'
// import { Link, useNavigate } from 'react-router-dom'
// import { api } from '../api/client'
// import { useAuth } from '../context/AuthContext'
// import type { User } from '../types'

// export function LoginPage() {
//   const navigate = useNavigate()
//   const { login } = useAuth()
//   const [email, setEmail] = useState('alice@example.com')
//   const [password, setPassword] = useState('Student123!')
//   const [error, setError] = useState('')

//   const handleSubmit = async (event: FormEvent) => {
//     event.preventDefault()
//     setError('')
//     try {
//       const data = await api.post<{ token: string; user: User }>('/api/auth/login', { email, password })
//       login(data.token, data.user)
//       navigate(data.user.role === 'admin' ? '/admin' : '/dashboard')
//     } catch (err) {
//       setError(err instanceof Error ? err.message : 'Login failed')
//     }
//   }

//   return (
//     <div className="auth-page">
//       <form className="card auth-card" onSubmit={handleSubmit}>
//         <h1>Course Planner</h1>
//         <p>Sign in to manage courses and enrollments.</p>
//         {error && <p className="error">{error}</p>}
//         <label>
//           Email
//           <input value={email} onChange={(e) => setEmail(e.target.value)} />
//         </label>
//         <label>
//           Password
//           <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
//         </label>
//         <button type="submit">Login</button>
//         <p className="muted">Demo admin: admin@example.com / Admin123!</p>
//         <p>
//           Need an account? <Link to="/register">Register</Link>
//         </p>
//       </form>
//     </div>
//   )
// }
import { FormEvent, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import type { User } from '../types'

export function LoginPage() {
  const navigate = useNavigate()
  const { login } = useAuth()
  const [email, setEmail] = useState('alice@example.com')
  const [password, setPassword] = useState('Student123!')
  const [error, setError] = useState('')

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    setError('')
    try {
      const data = await api.post<{ token: string; user: User }>('/api/auth/login', { email, password })
      login(data.token, data.user)
      navigate(data.user.role === 'admin' ? '/admin' : '/dashboard')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Login failed')
    }
  }

  return (
    <div
      style={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        background: '#f5f7fb',
        padding: '24px',
      }}
    >
      <form
        onSubmit={handleSubmit}
        style={{
          width: '100%',
          maxWidth: '420px',
          background: '#fff',
          padding: '32px',
          borderRadius: '16px',
          boxShadow: '0 10px 30px rgba(0, 0, 0, 0.08)',
        }}
      >
        <h1 style={{ margin: '0 0 8px', textAlign: 'center' }}>Course Planner</h1>
        <p style={{ margin: '0 0 20px', textAlign: 'center', color: '#666', fontSize: '14px' }}>
          Sign in to manage courses and enrollments.
        </p>

        {error && (
          <div
            style={{
              marginBottom: '16px',
              padding: '10px 12px',
              borderRadius: '10px',
              background: '#fef2f2',
              color: '#dc2626',
              fontSize: '14px',
            }}
          >
            {error}
          </div>
        )}

        <div style={{ marginBottom: '16px' }}>
          <label
            htmlFor="email"
            style={{
              display: 'block',
              marginBottom: '8px',
              fontSize: '14px',
              fontWeight: 600,
            }}
          >
            Email
          </label>
          <input
            id="email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            style={{
              width: '100%',
              height: '44px',
              padding: '0 14px',
              border: '1px solid #d0d7e2',
              borderRadius: '10px',
              fontSize: '14px',
              boxSizing: 'border-box',
            }}
          />
        </div>

        <div style={{ marginBottom: '16px' }}>
          <label
            htmlFor="password"
            style={{
              display: 'block',
              marginBottom: '8px',
              fontSize: '14px',
              fontWeight: 600,
            }}
          >
            Password
          </label>
          <input
            id="password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            style={{
              width: '100%',
              height: '44px',
              padding: '0 14px',
              border: '1px solid #d0d7e2',
              borderRadius: '10px',
              fontSize: '14px',
              boxSizing: 'border-box',
            }}
          />
        </div>

        <button
          type="submit"
          style={{
            width: '100%',
            height: '44px',
            border: 'none',
            borderRadius: '10px',
            background: '#4f46e5',
            color: '#fff',
            fontSize: '15px',
            fontWeight: 600,
            cursor: 'pointer',
          }}
        >
          Login
        </button>

        <p style={{ margin: '16px 0 0', textAlign: 'center', fontSize: '13px', color: '#666' }}>
          Demo admin: admin@example.com / Admin123!
        </p>

        <p style={{ margin: '12px 0 0', textAlign: 'center', fontSize: '14px' }}>
          Need an account? <Link to="/register">Register</Link>
        </p>
      </form>
    </div>
  )
}