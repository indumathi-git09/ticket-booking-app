# Ticket Booking System

A full-stack ticket booking application built as a microservice architecture with a React frontend and two Go backend services.

## Architecture

```
+------------------+       +------------------+       +------------------+
|                  |       |                  |       |                  |
|   Frontend       |------>|  User Service    |       |  Ticket Service  |
|   React + Vite   |       |  Go + Gin       |       |  Go + Gin        |
|   :5173          |       |  :8081          |       |  :8082           |
|                  |       |                  |       |                  |
+------------------+       +------------------+       +------------------+
                                  |                          |
                                  v                          v
                           +----------------------------------+
                           |                                  |
                           |         SQLite Databases          |
                           |                                  |
                           +----------------------------------+
```

- **Frontend** - React + Vite + Tailwind CSS single-page application
- **User Service** - Go + Gin REST API for user authentication and management
- **Ticket Service** - Go + Gin REST API for ticket search and booking management

## Prerequisites

- **Go 1.21+**
- **Node.js 18+**
- **npm**

## Getting Started

### Terminal 1 - User Service

```bash
cd user-service
go mod download
go run main.go
# Starts on http://localhost:8081
```

### Terminal 2 - Ticket Service

```bash
cd ticket-service
go mod download
go run main.go
# Starts on http://localhost:8082
```

### Terminal 3 - Frontend

```bash
cd frontend
npm install
npm run dev
# Starts on http://localhost:5173
```

Open [http://localhost:5173](http://localhost:5173) in your browser to use the application.

## Test Accounts

The following users are seeded automatically on first run (password: `password123`):

| Email              | Name       |
|--------------------|------------|
| john@example.com   | John Doe   |
| jane@example.com   | Jane Smith |

## API Endpoints

### User Service (port 8081)

| Method | Endpoint               | Auth | Description    |
|--------|------------------------|------|----------------|
| POST   | /api/users/register    | No   | Register       |
| POST   | /api/users/login       | No   | Login          |
| GET    | /api/users/profile     | Yes  | Get profile    |
| PUT    | /api/users/profile     | Yes  | Update profile |
| POST   | /api/users/change-password | Yes | Change password |

### Ticket Service (port 8082)

| Method | Endpoint             | Auth | Description      |
|--------|----------------------|------|------------------|
| GET    | /api/tickets/search  | No   | Search tickets   |
| GET    | /api/tickets/:id     | Yes  | Ticket details   |
| POST   | /api/bookings        | Yes  | Create booking   |
| GET    | /api/bookings        | Yes  | List bookings    |
| GET    | /api/bookings/:id    | Yes  | Booking details  |
| PUT    | /api/bookings/:id/cancel | Yes | Cancel booking |

## Running Tests

### Backend Tests (Go)

```bash
# User Service
cd user-service
go test ./... -v

# Ticket Service
cd ticket-service
go test ./... -v
```

### Frontend Build

```bash
cd frontend
npm run build
```
