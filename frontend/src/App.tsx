import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider, useAuth } from './context/AuthContext'
import { Layout } from './components/Layout'
import { ProtectedRoute } from './components/ProtectedRoute'
import { LoginPage } from './pages/LoginPage'
import { RegisterPage } from './pages/RegisterPage'
import { StudentDashboardPage } from './pages/StudentDashboardPage'
import { AdminDashboardPage } from './pages/AdminDashboardPage'
import { CoursesPage } from './pages/CoursesPage'
import { MyEnrollmentsPage } from './pages/MyEnrollmentsPage'
import { NotificationsPage } from './pages/NotificationsPage'
import { AdminCoursesPage } from './pages/AdminCoursesPage'
import { AdminStudentsPage } from './pages/AdminStudentsPage'
import { AdminNotificationsPage } from './pages/AdminNotificationsPage'

function HomeRedirect() {
  const { user } = useAuth()
  if (!user) return <Navigate to="/login" replace />
  return <Navigate to={user.role === 'admin' ? '/admin' : '/dashboard'} replace />
}

export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/" element={<HomeRedirect />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />

          <Route
            element={
              <ProtectedRoute>
                <Layout />
              </ProtectedRoute>
            }
          >
            <Route path="/dashboard" element={<ProtectedRoute roles={['student']}><StudentDashboardPage /></ProtectedRoute>} />
            <Route path="/courses" element={<ProtectedRoute roles={['student']}><CoursesPage /></ProtectedRoute>} />
            <Route path="/enrollments" element={<ProtectedRoute roles={['student']}><MyEnrollmentsPage /></ProtectedRoute>} />
            <Route path="/notifications" element={<ProtectedRoute roles={['student']}><NotificationsPage /></ProtectedRoute>} />

            <Route path="/admin" element={<ProtectedRoute roles={['admin']}><AdminDashboardPage /></ProtectedRoute>} />
            <Route path="/admin/courses" element={<ProtectedRoute roles={['admin']}><AdminCoursesPage /></ProtectedRoute>} />
            <Route path="/admin/students" element={<ProtectedRoute roles={['admin']}><AdminStudentsPage /></ProtectedRoute>} />
            <Route path="/admin/notifications" element={<ProtectedRoute roles={['admin']}><AdminNotificationsPage /></ProtectedRoute>} />
          </Route>
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  )
}
