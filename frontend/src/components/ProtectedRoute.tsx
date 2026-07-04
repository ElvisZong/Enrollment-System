import type { ReactElement } from 'react'
import { Navigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import type { Role } from '../types'

export function ProtectedRoute({
  children,
  roles,
}: {
  children: ReactElement
  roles?: Role[]
}) {
  const { user, isLoading } = useAuth()

  if (isLoading) {
    return <div className="page"><p>Loading...</p></div>
  }

  if (!user) {
    return <Navigate to="/login" replace />
  }

  if (roles && !roles.includes(user.role)) {
    return <Navigate to={user.role === 'admin' ? '/admin' : '/dashboard'} replace />
  }

  return children
}
