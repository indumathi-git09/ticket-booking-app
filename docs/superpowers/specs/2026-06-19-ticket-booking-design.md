# Ticket Booking Application — Design Spec

**Date:** 2026-06-19
**Status:** Approved
**Source:** Business Requirements Document v1.0

---

## 1. Overview

A web-based ticket booking platform with a React.js frontend and two Go (Golang) microservices. Users can register, log in, manage profiles, search tickets, book tickets, view booking history, and cancel bookings. The application uses static in-memory data (no database) with a layered architecture (handler → service → repository) in each Go service, making it straightforward to swap in a real database later.

## 2. Technology Stack

| Layer | Technology | Notes |
|---|---|---|
| Frontend | React 18 + Vite | SPA with client-side routing |
| Styling | Tailwind CSS | Utility-first, no component library |
| State Management | React Context + Hooks | AuthContext for auth state |
| Routing | React Router v6 | Auth-guarded protected routes |
| Backend Services | Go + Gin | Two independent microservices |
| Authentication | JWT (HS256) | Shared secret between services |
| Password Hashing | bcrypt | For stored passwords |
| Data Storage | In-memory (static) | Go slices, session-scoped |

## 3. Architecture

### Approach: Monorepo with 2 Go Services + 1 React App

Three independent projects in a single repository, each running as a separate process.

### Repository Layout

```
ticket-booking/
├── frontend/                      # React + Vite + Tailwind
│   ├── public/
│   ├── src/
│   │   ├── components/            # Reusable UI (Button, Input, Navbar, etc.)
│   │   ├── pages/
│   │   │   ├── LoginPage.jsx
│   │   │   ├── RegisterPage.jsx
│   │   │   ├── DashboardPage.jsx
│   │   │   ├── SearchPage.jsx
│   │   │   ├── BookingPage.jsx
│   │   │   ├── BookingsPage.jsx
│   │   │   └── ProfilePage.jsx
│   │   ├── context/
│   │   │   └── AuthContext.jsx     # Auth state (user, token, login/logout)
│   │   ├── services/
│   │   │   ├── userService.js     # API calls to user-service
│   │   │   └── ticketService.js   # API calls to ticket-service
│   │   ├── App.jsx
│   │   └── main.jsx
│   ├── package.json
│   └── vite.config.js             # Proxy /api/users → :8081, /api/tickets → :8082
│
├── user-service/                  # Go + Gin (port 8081)
│   ├── main.go                    # Entry point, Gin router, wire dependencies
│   ├── handlers/
│   │   └── user_handler.go        # HTTP handlers (request/response, validation)
│   ├── services/
│   │   └── user_service.go        # Business logic (auth, profile ops)
│   ├── repository/
│   │   └── user_repository.go     # Data access (static in-memory store)
│   ├── models/
│   │   └── user.go                # User struct, DTOs, request/response types
│   ├── middleware/
│   │   └── auth.go                # JWT validation middleware
│   ├── config/
│   │   └── config.go              # App config (port, JWT secret)
│   ├── go.mod
│   └── go.sum
│
├── ticket-service/                # Go + Gin (port 8082)
│   ├── main.go                    # Entry point, Gin router, wire dependencies
│   ├── handlers/
│   │   ├── ticket_handler.go      # HTTP handlers for ticket search/details
│   │   └── booking_handler.go     # HTTP handlers for booking CRUD
│   ├── services/
│   │   ├── ticket_service.go      # Business logic (search, availability)
│   │   └── booking_service.go     # Business logic (create, list, cancel)
│   ├── repository/
│   │   ├── ticket_repository.go   # Data access for tickets (static)
│   │   └── booking_repository.go  # Data access for bookings (static)
│   ├── models/
│   │   ├── ticket.go              # Ticket struct, DTOs
│   │   └── booking.go             # Booking struct, DTOs
│   ├── middleware/
│   │   └── auth.go                # JWT validation middleware
│   ├── config/
│   │   └── config.go              # App config (port, JWT secret)
│   ├── go.mod
│   └── go.sum
│
└── README.md                      # Run instructions
```

### Request Flow (per service)

```
HTTP Request → Handler (validation, parse body) → Service (business logic) → Repository (data access) → Response
```

### Service Communication

- Frontend → User Service: direct REST calls on port 8081
- Frontend → Ticket Service: direct REST calls on port 8082
- Vite dev server proxies `/api/users/*` to `localhost:8081` and `/api/tickets/*` and `/api/bookings/*` to `localhost:8082`
- No direct service-to-service communication required; both validate JWT independently using a shared secret

## 4. API Endpoints

### User Service (Port 8081)

| Method | Endpoint | Auth? | Description |
|---|---|---|---|
| `POST` | `/api/users/register` | No | Register new user |
| `POST` | `/api/users/login` | No | Login, returns JWT |
| `GET` | `/api/users/profile` | Yes | Get current user profile |
| `PUT` | `/api/users/profile` | Yes | Update profile fields |
| `POST` | `/api/users/change-password` | Yes | Change password |

### Ticket Service (Port 8082)

| Method | Endpoint | Auth? | Description |
|---|---|---|---|
| `GET` | `/api/tickets/search` | No | Search tickets by source/destination/date/type |
| `GET` | `/api/tickets/:id` | Yes | Get single ticket details |
| `POST` | `/api/bookings` | Yes | Create a new booking |
| `GET` | `/api/bookings` | Yes | List current user's bookings |
| `GET` | `/api/bookings/:id` | Yes | Get single booking details |
| `PUT` | `/api/bookings/:id/cancel` | Yes | Cancel a booking |

### Authentication Flow

1. User submits credentials to `POST /api/users/login`
2. User Service validates credentials, generates JWT token (HS256, includes `user_id` and `email` in claims)
3. Returns `{ "token": "<jwt>", "user": { "id", "first_name", "last_name", "email" } }`
4. React stores token in `localStorage` (via AuthContext)
5. Authenticated requests include `Authorization: Bearer <token>` header
6. Each service's JWT middleware validates the token using the shared secret
7. `user_id` extracted from token claims for ownership checks

## 5. Data Models

### User

```go
type User struct {
    ID           string    `json:"id"`
    FirstName    string    `json:"first_name"`
    LastName     string    `json:"last_name"`
    Email        string    `json:"email"`
    Phone        string    `json:"phone"`
    PasswordHash string    `json:"-"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
```

- Seeded with sample users on startup
- Registration appends to in-memory slice
- Password stored as bcrypt hash

### Ticket

```go
type Ticket struct {
    ID             string  `json:"id"`
    Source         string  `json:"source"`
    Destination    string  `json:"destination"`
    TravelDate     string  `json:"travel_date"`
    AvailableSeats int     `json:"available_seats"`
    Price          float64 `json:"price"`
    TicketType     string  `json:"ticket_type"`
}
```

- Pre-seeded catalog of tickets (read-only, no mutations)
- Search supports filtering by source, destination, date, and ticket type

### Booking

```go
type Booking struct {
    ID           string    `json:"id"`
    UserID       string    `json:"user_id"`
    TicketID     string    `json:"ticket_id"`
    SeatsBooked  int       `json:"seats_booked"`
    BookingStatus string   `json:"booking_status"` // "Active" or "Cancelled"
    BookingDate  time.Time  `json:"booking_date"`
    TotalPrice   float64   `json:"total_price"`
}
```

- Empty on startup
- Created via `POST /api/bookings` (decrements ticket's available_seats)
- Cancelled via `PUT /api/bookings/:id/cancel` (restores seats, sets status to "Cancelled")
- Only the booking owner (matched by JWT `user_id`) can view or cancel

## 6. Frontend Design

### Page Map

| Route | Page | Auth Required | Description |
|---|---|---|---|
| `/` | — | No | Redirects to `/login` or `/dashboard` based on auth state |
| `/login` | LoginPage | No | Email + password form → JWT token |
| `/register` | RegisterPage | No | Name, email, phone, password form |
| `/dashboard` | DashboardPage | Yes | Welcome view with links to search, bookings, profile |
| `/search` | SearchPage | No | Search form + results list |
| `/book/:ticketId` | BookingPage | Yes | Select seats, confirm booking |
| `/bookings` | BookingsPage | Yes | List all user's bookings with status badges |
| `/bookings/:id` | BookingDetailPage | Yes | Booking details + cancel button |
| `/profile` | ProfilePage | Yes | View & edit name, phone |
| `/profile/password` | ChangePasswordPage | Yes | Change password form |

### Auth Guard

- `AuthContext` provides `user`, `token`, `login()`, `logout()`, `isAuthenticated`
- Protected routes redirect to `/login` if no valid token
- 401 API responses auto-redirect to `/login` (token expired)

### UI

- Clean, modern layout with Tailwind CSS
- Top Navbar with logo, navigation links, and Logout button (hidden when unauthenticated)
- Responsive — works on desktop, degrades gracefully on mobile
- Consistent form styling across all form pages

## 7. Error Handling

### API Error Responses

All errors return a consistent JSON shape:

```json
{ "error": "message describing what went wrong" }
```

| Scenario | HTTP Status | Error Message |
|---|---|---|
| Invalid credentials | 401 | "Invalid email or password" |
| Missing/expired token | 401 | "Authentication required" / "Token expired" |
| Email already registered | 409 | "Email already exists" |
| Ticket not found | 404 | "Ticket not found" |
| Booking not found | 404 | "Booking not found" |
| Not your booking | 403 | "You can only access your own bookings" |
| Not enough seats | 400 | "Only N seats available" |
| Already cancelled | 400 | "Booking already cancelled" |
| Validation error | 422 | Specific field validation message |

### Frontend Error Handling

- API service layer catches errors and displays toast/banner to user
- Login/register failures → inline error message below form
- Network errors → "Something went wrong, please try again" fallback
- 401 responses → auto-redirect to `/login` (token expired)

### Edge Cases

- **Duplicate registration** → 409 with clear message
- **Cancel someone else's booking** → JWT user_id vs booking user_id check, 403 on mismatch
- **Seat race condition** → single-server, sequential request handling — adequate for static/dev use
- **Empty search results** → friendly "No tickets found" message with option to refine search
- **Password change requires current password** → validated in service layer

## 8. Development Workflow

### Running Locally

Three terminal windows:

```bash
# Terminal 1 — User Service
cd user-service && go run main.go          # Starts on :8081

# Terminal 2 — Ticket Service
cd ticket-service && go run main.go        # Starts on :8082

# Terminal 3 — Frontend
cd frontend && npm run dev                  # Starts on :5173, proxies API calls
```

### Out of Scope (per BRD)

- Payment gateway integration
- Refund processing
- Admin portal
- Mobile application
- Email/SMS notifications
- Production database
