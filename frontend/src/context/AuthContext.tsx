import { createContext, useContext, useEffect, useMemo, useState } from 'react'
import { api } from '../api/client'
import type { User } from '../types'

interface AuthContextValue {
  user: User | null
  token: string | null
  login: (token: string, user: User) => void
  logout: () => void
  isLoading: boolean
}

const AuthContext = createContext<AuthContextValue | undefined>(undefined)

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [token, setToken] = useState<string | null>(localStorage.getItem('course_planner_token'))
  const [user, setUser] = useState<User | null>(null)
  const [isLoading, setIsLoading] = useState(true)

  useEffect(() => {
    const bootstrap = async () => {
      if (!token) {
        setIsLoading(false)
        return
      }
      try {
        const profile = await api.get<User>('/api/auth/me')
        setUser(profile)
      } catch {
        localStorage.removeItem('course_planner_token')
        setToken(null)
        setUser(null)
      } finally {
        setIsLoading(false)
      }
    }

    void bootstrap()
  }, [token])

  const value = useMemo(
    () => ({
      user,
      token,
      login: (newToken: string, newUser: User) => {
        localStorage.setItem('course_planner_token', newToken)
        setToken(newToken)
        setUser(newUser)
      },
      logout: () => {
        localStorage.removeItem('course_planner_token')
        setToken(null)
        setUser(null)
      },
      isLoading,
    }),
    [isLoading, token, user],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider')
  }
  return context
}
