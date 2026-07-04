import { Link, NavLink, Outlet } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export function Layout() {
  const { user, logout } = useAuth()

  return (
    <div className="layout">
      <aside className="sidebar">
        <Link className="brand" to={user?.role === 'admin' ? '/admin' : '/dashboard'}>
          Course Planner
        </Link>
        <nav>
          {user?.role === 'student' ? (
            <>
              <NavLink to="/dashboard">Dashboard</NavLink>
              <NavLink to="/courses">Courses</NavLink>
              <NavLink to="/enrollments">My Enrollments</NavLink>
              <NavLink to="/notifications">Notifications</NavLink>
            </>
          ) : (
            <>
              <NavLink to="/admin">Admin Dashboard</NavLink>
              <NavLink to="/admin/courses">Manage Courses</NavLink>
              <NavLink to="/admin/students">Students</NavLink>
              <NavLink to="/admin/notifications">Notifications</NavLink>
            </>
          )}
        </nav>
        <button className="secondary" onClick={logout}>Log out</button>
      </aside>
      <main className="content">
        <header className="page-header">
          <div>
            <h1>{user?.role === 'admin' ? 'Administrator Portal' : 'Student Portal'}</h1>
            <p>Signed in as {user?.name}</p>
          </div>
        </header>
        <Outlet />
      </main>
    </div>
  )
}
