# PostgreSQL Migration Design

**Date:** 2026-06-24
**Status:** Approved
**Approach:** `database/sql` + `pgx/v5` driver (stdlib)

## Context

Both user-service and ticket-service currently use in-memory Go slices for data storage. No real database exists. The repository pattern is already in place, making the migration straightforward — only repository implementations change; handlers, services, middleware, and models stay the same.

## Decision: Separate Databases Per Service

- `ticketbooking_users` — user-service (tables: `users`)
- `ticketbooking_tickets` — ticket-service (tables: `tickets`, `bookings`)

## Database Schema

### users (ticketbooking_users)

| Column | Type | Constraints |
|---|---|---|
| id | VARCHAR(255) | PRIMARY KEY |
| first_name | VARCHAR(255) | NOT NULL |
| last_name | VARCHAR(255) | NOT NULL |
| email | VARCHAR(255) | UNIQUE, NOT NULL |
| phone | VARCHAR(255) | NOT NULL |
| password_hash | VARCHAR(255) | NOT NULL |
| created_at | TIMESTAMP | NOT NULL |
| updated_at | TIMESTAMP | NOT NULL |

### tickets (ticketbooking_tickets)

| Column | Type | Constraints |
|---|---|---|
| id | VARCHAR(255) | PRIMARY KEY |
| source | VARCHAR(255) | NOT NULL |
| destination | VARCHAR(255) | NOT NULL |
| travel_date | VARCHAR(255) | NOT NULL |
| available_seats | INTEGER | NOT NULL, DEFAULT 0 |
| price | NUMERIC(10,2) | NOT NULL |
| ticket_type | VARCHAR(255) | NOT NULL |

### bookings (ticketbooking_tickets)

| Column | Type | Constraints |
|---|---|---|
| id | VARCHAR(255) | PRIMARY KEY |
| user_id | VARCHAR(255) | NOT NULL |
| ticket_id | VARCHAR(255) | NOT NULL |
| seats_booked | INTEGER | NOT NULL |
| booking_status | VARCHAR(255) | NOT NULL, DEFAULT 'Active' |
| booking_date | TIMESTAMP | NOT NULL |
| total_price | NUMERIC(10,2) | NOT NULL |

## Connection Config

Each service loads `DATABASE_URL` from the environment with sensible defaults:

- user-service default: `postgres://postgres:postgres@localhost:5432/ticketbooking_users?sslmode=disable`
- ticket-service default: `postgres://postgres:postgres@localhost:5432/ticketbooking_tickets?sslmode=disable`

## Database Init Layer

New `db` package per service with three responsibilities:

1. **`Connect(url)`** — Opens `*sql.DB` via `pgx/v5/stdlib`, pings, sets pool parameters (`max_open_conns: 10`, `max_idle_conns: 5`, `conn_max_lifetime: 1h`)
2. **`Schema(db)`** — Executes `schema.sql` via `db.Exec` (CREATE TABLE IF NOT EXISTS)
3. **`Seed(db)`** — Inserts sample data guarded by `ON CONFLICT (id) DO NOTHING`, safe to re-run on startup

## Repository SQL Mapping

### UserRepository

| Method | SQL |
|---|---|
| `FindByEmail` | `SELECT id, first_name, last_name, email, phone, password_hash, created_at, updated_at FROM users WHERE email = $1` |
| `FindByID` | `SELECT ... FROM users WHERE id = $1` |
| `FindAll` | `SELECT ... FROM users` |
| `Create` | `INSERT INTO users (id, first_name, last_name, email, phone, password_hash, created_at, updated_at) VALUES (...) RETURNING id, created_at, updated_at` |
| `Update` | `UPDATE users SET first_name=$1, last_name=$2, email=$3, phone=$4, updated_at=$5 WHERE id=$6` |
| `UpdatePassword` | `UPDATE users SET password_hash=$1, updated_at=$2 WHERE id=$3` |

### TicketRepository

| Method | SQL |
|---|---|
| `FindAll` | `SELECT * FROM tickets` |
| `FindByID` | `SELECT * FROM tickets WHERE id = $1` |
| `Search` | Dynamic WHERE with `AND` clauses, only non-empty filters applied |
| `DecrementSeats` | `UPDATE tickets SET available_seats = available_seats - $1 WHERE id = $2 AND available_seats >= $1` (returns ErrInsufficientSeats if 0 rows affected) |
| `IncrementSeats` | `UPDATE tickets SET available_seats = available_seats + $1 WHERE id = $2` |

### BookingRepository

| Method | SQL |
|---|---|
| `Create` | `INSERT INTO bookings (...) VALUES (...) RETURNING id, booking_date, booking_status` |
| `FindByID` | `SELECT * FROM bookings WHERE id = $1` |
| `FindByUserID` | `SELECT * FROM bookings WHERE user_id = $1` |
| `Cancel` | `UPDATE bookings SET booking_status = 'Cancelled' WHERE id = $1 AND booking_status != 'Cancelled'` (returns ErrAlreadyCancelled if 0 rows affected) |

## Atomicity: DecrementSeats

The current in-memory code does a check-then-decrement under a mutex. PostgreSQL handles this with a single atomic `UPDATE ... WHERE available_seats >= $count`. If `RowsAffected() == 0`, we return `ErrInsufficientSeats`. This is correct and simpler than the in-memory approach.

## Files Changed

### user-service

| File | Action |
|---|---|
| `config/config.go` | Add `DatabaseURL` field |
| `db/init.go` | New — `Connect()` function |
| `db/schema.sql` | New — `users` table DDL |
| `db/seed.go` | New — sample user inserts |
| `repository/user_repository.go` | Rewrite — SQL-based |
| `main.go` | Wire DB init before repo |

### ticket-service

| File | Action |
|---|---|
| `config/config.go` | Add `DatabaseURL` field |
| `db/init.go` | New — `Connect()` function |
| `db/schema.sql` | New — `tickets`, `bookings` table DDL |
| `db/seed.go` | New — sample ticket/booking inserts |
| `repository/ticket_repository.go` | Rewrite — SQL-based |
| `repository/booking_repository.go` | Rewrite — SQL-based |
| `main.go` | Wire DB init before repos |

### Unchanged

Handlers, services, middleware, models — the repository interface stays identical.
