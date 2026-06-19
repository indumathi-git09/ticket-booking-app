# Ticket Booking Application — Sprint-wise User Stories

**Project:** Ticket Booking Application
**Source:** Business Requirements Document v1.0
**Date:** 2026-06-19

---

## Sprint 1: Foundation & Authentication (Week 1)

**Goal:** Working monorepo, both backend services running, and users can register/login via the frontend.

---

### US-1.1: Project Scaffold

**As a** developer
**I want** a monorepo with frontend (React + Vite + Tailwind) and two Go microservices
**So that** I have a foundation to build all features on

**Acceptance Criteria:**
- [ ] `frontend/` runs on `localhost:5173` with Tailwind CSS configured
- [ ] `user-service/` runs on `localhost:8081` with Gin and responds to health check
- [ ] `ticket-service/` runs on `localhost:8082` with Gin and responds to health check
- [ ] Frontend Vite dev server proxies `/api/users/*` → `:8081` and `/api/tickets/*` and `/api/bookings/*` → `:8082`
- [ ] Both Go services have layered structure: `handlers/`, `services/`, `repository/`, `models/`, `middleware/`, `config/`

**Maps to:** Task 1

---

### US-1.2: User Registration

**As a** new user
**I want** to create an account with my name, email, phone, and password
**So that** I can access the ticket booking system

**Acceptance Criteria:**
- [ ] Registration form with fields: First Name, Last Name, Email, Phone, Password
- [ ] Password must be minimum 8 characters
- [ ] Email must be valid format
- [ ] Email must be unique — duplicate shows error "Email already exists"
- [ ] Phone number must be provided
- [ ] On success: JWT token generated, user auto-logged in, redirected to Dashboard
- [ ] On failure: inline error message displayed below the form
- [ ] Password stored as bcrypt hash (never plaintext)
- [ ] User record created in in-memory store with `created_at` and `updated_at` timestamps
- [ ] `POST /api/users/register` returns `{ "token": "<jwt>", "user": {...} }` with status 201

**Maps to:** Tasks 2, 3, 4, 5, 6, 7 (backend) + Tasks 14, 15, 17 (frontend)

---

### US-1.3: User Login

**As a** registered user
**I want** to log in with my email and password
**So that** I can access my dashboard and book tickets

**Acceptance Criteria:**
- [ ] Login form with fields: Email, Password
- [ ] On success: JWT token returned, stored in `localStorage`, user redirected to Dashboard
- [ ] On invalid credentials: error message "Invalid email or password" with status 401
- [ ] On nonexistent email: same error message (no information leakage)
- [ ] JWT token contains `user_id` and `email` claims, expires in 24 hours
- [ ] Navbar shows "Hi, [first_name]" and navigation links when authenticated
- [ ] `POST /api/users/login` returns `{ "token": "<jwt>", "user": {...} }` with status 200

**Maps to:** Tasks 2–7 (backend) + Tasks 14–17 (frontend)

---

### US-1.4: JWT Authentication Middleware

**As a** system
**I want** all protected endpoints to validate JWT tokens
**So that** only authenticated users can access their data

**Acceptance Criteria:**
- [ ] Requests without `Authorization` header return 401 "Authentication required"
- [ ] Requests with invalid/expired token return 401 "Invalid or expired token"
- [ ] Requests with malformed header return 401 "Invalid authorization header format"
- [ ] Valid token extracts `user_id` and `email` into request context
- [ ] Both user-service and ticket-service validate tokens independently using the same shared secret
- [ ] Frontend attaches `Authorization: Bearer <token>` to all authenticated API calls
- [ ] Frontend 401 responses auto-redirect to login page (token expired)

**Maps to:** Tasks 5, 11 (middleware) + Task 15 (AuthContext) + Task 16 (ProtectedRoute)

---

**Sprint 1 Definition of Done:**
- Monorepo scaffolded with 3 running processes
- Users can register and log in via frontend
- JWT auth protects backend endpoints
- 18 user-service tests passing
- README documents setup

---

## Sprint 2: Ticket Search & Discovery (Week 2)

**Goal:** Users can search and browse available tickets from the frontend.

---

### US-2.1: Static Ticket Data

**As a** system
**I want** the ticket service to be seeded with sample tickets
**So that** users have real data to search through

**Acceptance Criteria:**
- [ ] Ticket service seeds 8+ sample tickets on startup covering multiple routes (New York→Boston, NY→DC, LA→SF, Chicago→Detroit, NY→Chicago)
- [ ] Multiple ticket types: Economy and Business
- [ ] Varied prices ($39.99–$129.99) and available seats (10–60)
- [ ] Tickets have fields: ID, source, destination, travel_date, available_seats, price, ticket_type

**Maps to:** Task 9 (ticket repository seed)

---

### US-2.2: Search Tickets (Unauthenticated)

**As a** visitor
**I want** to search for available tickets by source, destination, date, and type
**So that** I can see what tickets are available before signing up

**Acceptance Criteria:**
- [ ] Search page with form fields: Source (text), Destination (text), Travel Date (date picker), Ticket Type (dropdown: All/Economy/Business)
- [ ] All search fields are optional — empty fields return all tickets
- [ ] Results displayed as a list with: route (Source → Destination), travel date, ticket type, available seats, price, and "Book" button
- [ ] "Book" button links to `/book/:ticketId` (protected route)
- [ ] Empty results show friendly message: "No tickets found. Try adjusting your search criteria."
- [ ] `GET /api/tickets/search?source=...&destination=...&travel_date=...&ticket_type=...` returns JSON array
- [ ] Search is case-sensitive on exact match for source/destination

**Maps to:** Tasks 8–10, 12–13 (backend) + Task 18 (frontend)

---

### US-2.3: View Ticket Details

**As an** authenticated user
**I want** to view detailed information about a specific ticket
**So that** I can make an informed booking decision

**Acceptance Criteria:**
- [ ] `GET /api/tickets/:id` requires JWT authentication
- [ ] Returns full ticket object: ID, source, destination, travel_date, available_seats, price, ticket_type
- [ ] Returns 404 "Ticket not found" for invalid ticket ID
- [ ] Booking page displays ticket details before the booking form

**Maps to:** Tasks 10, 12, 13 (backend) + Task 19 (frontend)

---

### US-2.4: Dashboard Page

**As an** authenticated user
**I want** to see a dashboard with links to key features
**So that** I can navigate the application easily

**Acceptance Criteria:**
- [ ] Dashboard shows welcome message with user's first name
- [ ] Three cards linking to: Search Tickets, My Bookings, My Profile
- [ ] Cards have title, description, and hover effect
- [ ] Unauthenticated users redirected to `/login`
- [ ] `/` root path redirects authenticated users to `/dashboard`, unauthenticated to `/login`

**Maps to:** Tasks 18, 21 (frontend)

---

**Sprint 2 Definition of Done:**
- Ticket service seeded with 8+ tickets
- Search works with all filter combinations
- Dashboard page with navigation cards
- 11 ticket repository tests + 9 booking service tests passing

---

## Sprint 3: Booking & Cancellation (Week 3)

**Goal:** Users can book tickets, view their bookings, and cancel bookings.

---

### US-3.1: Book a Ticket

**As an** authenticated user
**I want** to book a ticket by selecting the number of seats
**So that** I can reserve seats for my trip

**Acceptance Criteria:**
- [ ] Booking page at `/book/:ticketId` shows ticket details (route, date, type, price, available seats)
- [ ] Seat selector: number input with min=1, max=available_seats
- [ ] Total price displayed dynamically: `price × seats_booked`
- [ ] "Confirm Booking" button submits `POST /api/bookings` with `{ ticket_id, seats_booked }`
- [ ] On success: booking created with status "Active", available_seats decremented, redirect to My Bookings
- [ ] On insufficient seats: error "Only N seats available" with status 400
- [ ] On nonexistent ticket: error with status 404
- [ ] Booking record contains: auto-generated ID, user_id (from JWT), ticket_id, seats_booked, booking_status ("Active"), booking_date, total_price

**Maps to:** Tasks 9–10, 12–13 (backend) + Task 19 (frontend)

---

### US-3.2: View Booking History

**As an** authenticated user
**I want** to see a list of all my bookings
**So that** I can track my reservation history

**Acceptance Criteria:**
- [ ] My Bookings page at `/bookings` shows list of user's bookings
- [ ] Each booking shows: Booking ID, seats booked, booking date, status badge
- [ ] Status badge: green for "Active", red for "Cancelled"
- [ ] Each booking is clickable — links to booking detail page
- [ ] Empty state: "You have no bookings yet. Search tickets" with link
- [ ] `GET /api/bookings` returns only bookings for the authenticated user (matched by JWT user_id)
- [ ] User cannot see another user's bookings (403 "You can only access your own bookings")

**Maps to:** Tasks 9–10, 12–13 (backend) + Task 19 (frontend)

---

### US-3.3: View Booking Details

**As an** authenticated user
**I want** to view detailed information about a specific booking
**So that** I can confirm my reservation details

**Acceptance Criteria:**
- [ ] Booking detail page at `/bookings/:id` shows: Booking ID, status, ticket ID, seats booked, booking date, total price
- [ ] "Back to Bookings" link for navigation
- [ ] Attempting to view another user's booking returns 403
- [ ] Nonexistent booking returns 404

**Maps to:** Tasks 10, 12–13 (backend) + Task 19 (frontend)

---

### US-3.4: Cancel a Booking

**As an** authenticated user
**I want** to cancel an active booking
**So that** I can free up seats I no longer need

**Acceptance Criteria:**
- [ ] Cancel button only visible on "Active" bookings
- [ ] Clicking "Cancel Booking" shows confirmation dialog: "Are you sure you want to cancel this booking?"
- [ ] On confirm: `PUT /api/bookings/:id/cancel` sets status to "Cancelled", restores available seats
- [ ] On success: redirect to My Bookings list
- [ ] Cannot cancel already-cancelled booking: error "Booking already cancelled" with status 400
- [ ] Cannot cancel another user's booking: 403 "You can only access your own bookings"
- [ ] Seat inventory is correctly restored after cancellation

**Maps to:** Tasks 9–10, 12–13 (backend) + Task 19 (frontend)

---

**Sprint 3 Definition of Done:**
- Full booking lifecycle works: create → view → cancel
- Seat inventory decrements on booking, restores on cancellation
- Ownership enforced on all booking operations
- All 29 backend tests passing

---

## Sprint 4: Profile Management (Week 4)

**Goal:** Users can view and update their profile and change their password.

---

### US-4.1: View Profile

**As an** authenticated user
**I want** to view my profile information
**So that** I can verify my account details are correct

**Acceptance Criteria:**
- [ ] Profile page at `/profile` displays: User ID, First Name, Last Name, Email, Phone, Registration Date
- [ ] Email and User ID are read-only (displayed as non-editable)
- [ ] `GET /api/users/profile` returns current user data from JWT user_id

**Maps to:** Tasks 3–7 (backend) + Task 20 (frontend)

---

### US-4.2: Update Profile

**As an** authenticated user
**I want** to update my first name, last name, and phone number
**So that** I can keep my information current

**Acceptance Criteria:**
- [ ] Editable fields: First Name, Last Name, Phone
- [ ] Email is not editable
- [ ] All fields required
- [ ] "Save Changes" button submits `PUT /api/users/profile`
- [ ] On success: profile updated in memory, success message displayed, Navbar reflects new name
- [ ] `updated_at` timestamp refreshed on save

**Maps to:** Tasks 3–7 (backend) + Task 20 (frontend)

---

### US-4.3: Change Password

**As an** authenticated user
**I want** to change my password
**So that** I can keep my account secure

**Acceptance Criteria:**
- [ ] Change Password page at `/profile/password` with fields: Current Password, New Password, Confirm New Password
- [ ] New password must be minimum 8 characters
- [ ] Confirm password must match new password — mismatch shows "New passwords do not match"
- [ ] Wrong current password shows error: "Current password is incorrect"
- [ ] On success: new bcrypt hash stored, success message displayed, form cleared
- [ ] Old password no longer works after change (verifiable via login)
- [ ] `POST /api/users/change-password` with `{ current_password, new_password }`

**Maps to:** Tasks 3–7 (backend) + Task 20 (frontend)

---

**Sprint 4 Definition of Done:**
- Full profile management works
- Password change invalidates old credentials
- All backend tests passing (18 user + 29 ticket/booking = 47 total)

---

## Sprint 5: Polish & Integration (Week 5)

**Goal:** Final integration testing, error handling polish, and documentation.

---

### US-5.1: Consistent Error Handling

**As a** user
**I want** to see clear error messages when something goes wrong
**So that** I understand what happened and what to do next

**Acceptance Criteria:**
- [ ] All API errors return `{ "error": "<message>" }` format
- [ ] Frontend displays errors as red alert banners
- [ ] Login/Register failures show inline errors below the form
- [ ] Network errors show "Something went wrong, please try again"
- [ ] 401 responses auto-redirect to login page
- [ ] Validation errors return 422 with specific field messages

**Maps to:** Built into all handler tasks + Alert component

---

### US-5.2: README & Developer Documentation

**As a** developer
**I want** clear documentation on how to set up and run the project
**So that** any team member can get started quickly

**Acceptance Criteria:**
- [ ] README with prerequisites, startup instructions for all 3 services, test account credentials
- [ ] API endpoint reference table for both services
- [ ] Full integration smoke test script (curl commands)

**Maps to:** Task 22

---

### US-5.3: Full Integration Smoke Test

**As a** QA engineer
**I want** to run an end-to-end smoke test
**So that** I can verify all features work together

**Acceptance Criteria:**
- [ ] Register → Login → Search → Book → View Bookings → Cancel → Profile Update → Password Change
- [ ] All 47 backend tests pass (`go test ./...`)
- [ ] Frontend builds without errors (`npm run build`)
- [ ] All 3 services start and communicate correctly

**Maps to:** Task 22

---

**Sprint 5 Definition of Done:**
- All user stories across all sprints accepted
- 47+ backend tests passing
- Frontend builds clean
- README complete
- Project ready for handoff

---

## Summary

| Sprint | Theme | User Stories | Key Deliverables |
|--------|-------|-------------|------------------|
| **1** | Foundation & Auth | US-1.1 to US-1.4 | Monorepo, Register, Login, JWT middleware |
| **2** | Ticket Search | US-2.1 to US-2.4 | Static ticket data, Search page, Dashboard |
| **3** | Booking & Cancel | US-3.1 to US-3.4 | Book tickets, Booking history, Cancel booking |
| **4** | Profile Management | US-4.1 to US-4.3 | View/Edit profile, Change password |
| **5** | Polish & Integration | US-5.1 to US-5.3 | Error handling, README, Smoke test |

**Total: 18 User Stories across 5 Sprints**
