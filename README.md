## Attention
- Though my concentration is about Go in backend, I have done the whole project as a demo so that it is very easy to show the output of the code in backend.
- I will indicate where each topic appears in the project to help students study based on the content in the PowerPoint presentation. Please check " Where Go Basics Appear in This Project".
## Stack
- Frontend: React + Vite + TypeScript
- Backend: Go + Gin + GORM + SQLite
- Auth: JWT
- Realtime notifications: WebSocket-based notification hub

## Features included
- Student and admin login
- JWT-protected routes
- Course catalog and search
- Student enrollment and drop flow
- Capacity checks and timetable conflict detection
- Admin course management
- Admin student list
- Admin notifications and student inbox
- Student and admin dashboards

## Project structure
- `frontend/` React app
- `backend/` Go API

## Run the backend
```bash
cd backend
cp .env.example .env
go mod tidy
go run ./cmd/server
```

## Run the frontend
```bash
cd frontend
cp .env.example .env
npm install
npm run dev
```

## Demo accounts
- Admin: `admin@example.com` / `Admin123!`
- Student: `alice@example.com` / `Student123!`

## Notes
- The backend seeds demo data on first run.



## Where Go Basics Appear in This Project

This project uses several important Go language and backend development concepts.  
The following section shows where these concepts appear in the codebase.

### 1. Packages and `main()`
The backend entry point is:

- `backend/cmd/server/main.go`

This file contains:

- `package main`
- `func main()`
- router setup
- database seeding
- server startup

The package-based project structure can be seen in:

- `backend/internal/models`
- `backend/internal/routes`
- `backend/internal/handlers`
- `backend/internal/middleware`
- `backend/internal/database`

### 2. Structs and Struct Tags
The main Go structs are defined in:

- `backend/internal/models/models.go`

Examples include:

- `User`
- `Course`
- `Enrollment`
- `Notification`
- `NotificationRead`

This file also contains struct tags such as:

- `json:"id"`
- `json:"email"`
- `gorm:"primaryKey"`
- `gorm:"uniqueIndex"`

Request structs can also be found in:

- `backend/internal/handlers/auth.go`
- `backend/internal/handlers/courses.go`
- `backend/internal/handlers/notifications.go`

### 3. Slices
Slices are used to store collections of data, such as courses, enrollments, users, and notifications.

They can be found in:

- `backend/internal/handlers/courses.go`
- `backend/internal/handlers/enrollments.go`
- `backend/internal/handlers/notifications.go`
- `backend/internal/database/database.go`

Example uses include:

- `[]models.Course`
- `[]models.Enrollment`
- `[]models.User`
- `[]models.NotificationRead`

### 4. Maps
Maps are mainly used in the websocket notification hub.

They can be found in:

- `backend/internal/handlers/hub.go`

A key example is:

- `clients map[uint]map[*websocket.Conn]struct{}`

This map associates each user ID with that user’s active websocket connections.

### 5. Pointers
Pointers are mainly used for optional values and shared objects.

They can be found in:

- `backend/internal/models/models.go`
- `backend/internal/handlers/notifications.go`
- `backend/internal/handlers/hub.go`

Examples include:

- `CourseID *uint`
- `ReadAt *time.Time`
- `*websocket.Conn`

These are used to represent values that may be missing, such as an optional course ID or an unread notification time.

### 6. Functions and Methods
Functions are used throughout the backend to separate responsibilities.

They can be found in:

- `backend/internal/handlers/helpers.go`
- `backend/internal/handlers/auth.go`
- `backend/internal/handlers/courses.go`
- `backend/internal/handlers/enrollments.go`

Examples include:

- `getCurrentUser`
- `parseUintParam`
- `timesOverlap`
- `Register`
- `Login`
- `ListCourses`
- `CreateEnrollment`

Methods can be found in:

- `backend/internal/handlers/hub.go`

Examples include:

- `NewUserHub()`
- `(h *UserHub) add(...)`
- `(h *UserHub) remove(...)`
- `(h *UserHub) BroadcastToUser(...)`

### 7. Error Handling
Go-style error handling appears throughout the backend using the pattern:

- `if err != nil { ... }`

It can be found in:

- `backend/internal/handlers/auth.go`
- `backend/internal/handlers/courses.go`
- `backend/internal/handlers/enrollments.go`
- `backend/internal/middleware/auth.go`

This is used when:

- parsing request data
- validating authentication
- querying the database
- saving records

### 8. Routing
Routing is defined in:

- `backend/internal/routes/routes.go`

This file contains API groups such as:

- `/api/auth`
- `/api/courses`
- `/api/enrollments`
- `/api/notifications`
- `/api/dashboard`

This is where the backend connects incoming HTTP requests to handler functions.

### 9. Middleware
Authentication and authorization middleware are defined in:

- `backend/internal/middleware/auth.go`

Examples include:

- `AuthRequired()`
- `RequireRole(...)`

These middleware functions are applied in:

- `backend/internal/routes/routes.go`

They are used to protect routes and check whether a user is authenticated and authorized.

# cs732-tech-tutorial-ElvisZong
