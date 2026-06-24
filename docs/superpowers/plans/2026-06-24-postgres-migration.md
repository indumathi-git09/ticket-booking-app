# PostgreSQL Migration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace in-memory Go slices with PostgreSQL persistence in both user-service and ticket-service.

**Architecture:** Two separate PostgreSQL databases (`ticketbooking_users`, `ticketbooking_tickets`), each connected via `database/sql` + `pgx/v5/stdlib`. A new `db` package per service handles connection, schema creation, and seeding. Repository implementations are rewritten to use SQL queries while keeping the same public method signatures.

**Tech Stack:** Go 1.26, `github.com/jackc/pgx/v5`, `database/sql`, PostgreSQL 15+

**Prerequisite:** PostgreSQL must be running locally on `localhost:5432` with user `postgres`/password `postgres`, or set `DATABASE_URL` env var per service.

---

### Task 1: Add pgx dependency to user-service

**Files:**
- Modify: `user-service/go.mod`

- [ ] **Step 1: Add pgx dependency**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go get github.com/jackc/pgx/v5
go mod tidy
```

Expected: `go.sum` updated, `pgx/v5` appears in `go.mod` require block.

- [ ] **Step 2: Commit**

```bash
git add user-service/go.mod user-service/go.sum
git commit -m "chore(user-service): add pgx/v5 dependency"
```

---

### Task 2: Add DatabaseURL to user-service config

**Files:**
- Modify: `user-service/config/config.go`

- [ ] **Step 1: Update config struct and Load function**

Replace the entire file `user-service/config/config.go` with:

```go
package config

import "os"

type Config struct {
	Port        string
	JWTSecret   string
	DatabaseURL string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/ticketbooking_users?sslmode=disable"
	}
	return &Config{
		Port:        port,
		JWTSecret:   secret,
		DatabaseURL: dbURL,
	}
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add user-service/config/config.go
git commit -m "feat(user-service): add DatabaseURL to config"
```

---

### Task 3: Create db/init.go for user-service

**Files:**
- Create: `user-service/db/init.go`

- [ ] **Step 1: Create db package with Connect, Schema, and Seed functions**

Create `user-service/db/init.go`:

```go
package db

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var schemaFS embed.FS

func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(1 * time.Hour)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

func Schema(db *sql.DB) error {
	content, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("read schema.sql: %w", err)
	}
	if _, err := db.Exec(string(content)); err != nil {
		return fmt.Errorf("exec schema: %w", err)
	}
	return nil
}

func Seed(db *sql.DB) {
	seedUsers(db)
	log.Println("User seed data inserted (or already exists)")
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go build ./...
```

Expected: Error about missing `seedUsers` — that's expected, we add it next task.

- [ ] **Step 3: Commit**

```bash
git add user-service/db/init.go
git commit -m "feat(user-service): add db package with Connect and Schema"
```

---

### Task 4: Create schema.sql and seed.go for user-service

**Files:**
- Create: `user-service/db/schema.sql`
- Create: `user-service/db/seed.go`

- [ ] **Step 1: Create schema.sql**

Create `user-service/db/schema.sql`:

```sql
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(255) PRIMARY KEY,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
```

- [ ] **Step 2: Create seed.go**

Create `user-service/db/seed.go`:

```go
package db

import (
	"database/sql"
	"time"

	"github.com/ticketbooking/user-service/models"
)

func seedUsers(db *sql.DB) {
	now := time.Now().UTC()
	users := []models.User{
		{
			ID:           "user-1",
			FirstName:    "John",
			LastName:     "Doe",
			Email:        "john@example.com",
			Phone:        "1234567890",
			PasswordHash: "$2a$10$sBN7WM.zflYGAe226sKSae4bsRCehMi6cV/5OkvUjFILqX9E.9wf6",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			ID:           "user-2",
			FirstName:    "Jane",
			LastName:     "Smith",
			Email:        "jane@example.com",
			Phone:        "0987654321",
			PasswordHash: "$2a$10$sBN7WM.zflYGAe226sKSae4bsRCehMi6cV/5OkvUjFILqX9E.9wf6",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	}

	for _, u := range users {
		_, _ = db.Exec(`
			INSERT INTO users (id, first_name, last_name, email, phone, password_hash, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (id) DO NOTHING`,
			u.ID, u.FirstName, u.LastName, u.Email, u.Phone, u.PasswordHash, u.CreatedAt, u.UpdatedAt,
		)
	}
}
```

- [ ] **Step 3: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go build ./...
```

Expected: No errors.

- [ ] **Step 4: Commit**

```bash
git add user-service/db/schema.sql user-service/db/seed.go
git commit -m "feat(user-service): add schema and seed data"
```

---

### Task 5: Rewrite UserRepository for PostgreSQL

**Files:**
- Modify: `user-service/repository/user_repository.go`

- [ ] **Step 1: Rewrite user_repository.go with SQL implementation**

Replace the entire file `user-service/repository/user_repository.go` with:

```go
package repository

import (
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/ticketbooking/user-service/models"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Seed() {
	// Seed is handled by db.Seed() at startup
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(
		"SELECT id, first_name, last_name, email, phone, password_hash, created_at, updated_at FROM users WHERE email = $1",
		email,
	).Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Phone, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindByID(id string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(
		"SELECT id, first_name, last_name, email, phone, password_hash, created_at, updated_at FROM users WHERE id = $1",
		id,
	).Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Phone, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindAll() ([]models.User, error) {
	rows, err := r.db.Query("SELECT id, first_name, last_name, email, phone, password_hash, created_at, updated_at FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Phone, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if users == nil {
		users = []models.User{}
	}
	return users, nil
}

func (r *UserRepository) Create(user *models.User) error {
	if user.ID == "" {
		user.ID = "user-" + uuid.New().String()[:8]
	}
	err := r.db.QueryRow(
		`INSERT INTO users (id, first_name, last_name, email, phone, password_hash, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		 ON CONFLICT (email) DO NOTHING
		 RETURNING id, created_at, updated_at`,
		user.ID, user.FirstName, user.LastName, user.Email, user.Phone, user.PasswordHash,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return ErrEmailAlreadyExists
	}
	if err != nil {
		return err
	}
	return nil
}

func (r *UserRepository) Update(user *models.User) error {
	result, err := r.db.Exec(
		"UPDATE users SET first_name=$1, last_name=$2, email=$3, phone=$4, updated_at=NOW() WHERE id=$5",
		user.FirstName, user.LastName, user.Email, user.Phone, user.ID,
	)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) UpdatePassword(userID, newHash string) error {
	result, err := r.db.Exec(
		"UPDATE users SET password_hash=$1, updated_at=NOW() WHERE id=$2",
		newHash, userID,
	)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add user-service/repository/user_repository.go
git commit -m "feat(user-service): rewrite UserRepository with PostgreSQL"
```

---

### Task 6: Wire DB into user-service main.go

**Files:**
- Modify: `user-service/main.go`

- [ ] **Step 1: Update main.go to connect to PostgreSQL before creating repositories**

Replace the entire file `user-service/main.go` with:

```go
package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/user-service/config"
	"github.com/ticketbooking/user-service/db"
	"github.com/ticketbooking/user-service/handlers"
	"github.com/ticketbooking/user-service/middleware"
	"github.com/ticketbooking/user-service/repository"
	"github.com/ticketbooking/user-service/services"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := db.Schema(database); err != nil {
		log.Fatalf("Failed to create schema: %v", err)
	}

	db.Seed(database)

	userRepo := repository.NewUserRepository(database)
	userService := services.NewUserService(userRepo, cfg.JWTSecret)
	userHandler := handlers.NewUserHandler(userService)

	r := gin.Default()

	r.POST("/api/users/register", userHandler.Register)
	r.POST("/api/users/login", userHandler.Login)

	auth := r.Group("/api/users")
	auth.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		auth.GET("/profile", userHandler.GetProfile)
		auth.PUT("/profile", userHandler.UpdateProfile)
		auth.POST("/change-password", userHandler.ChangePassword)
	}

	log.Printf("User Service starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add user-service/main.go
git commit -m "feat(user-service): wire PostgreSQL into main.go"
```

---

### Task 7: Add pgx dependency to ticket-service

**Files:**
- Modify: `ticket-service/go.mod`

- [ ] **Step 1: Add pgx dependency**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go get github.com/jackc/pgx/v5
go mod tidy
```

Expected: `go.sum` updated, `pgx/v5` appears in `go.mod` require block.

- [ ] **Step 2: Commit**

```bash
git add ticket-service/go.mod ticket-service/go.sum
git commit -m "chore(ticket-service): add pgx/v5 dependency"
```

---

### Task 8: Add DatabaseURL to ticket-service config

**Files:**
- Modify: `ticket-service/config/config.go`

- [ ] **Step 1: Update config struct and Load function**

Replace the entire file `ticket-service/config/config.go` with:

```go
package config

import "os"

type Config struct {
	Port        string
	JWTSecret   string
	DatabaseURL string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/ticketbooking_tickets?sslmode=disable"
	}
	return &Config{
		Port:        port,
		JWTSecret:   secret,
		DatabaseURL: dbURL,
	}
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add ticket-service/config/config.go
git commit -m "feat(ticket-service): add DatabaseURL to config"
```

---

### Task 9: Create db/init.go for ticket-service

**Files:**
- Create: `ticket-service/db/init.go`

- [ ] **Step 1: Create db package with Connect, Schema, and Seed functions**

Create `ticket-service/db/init.go`:

```go
package db

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var schemaFS embed.FS

func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(1 * time.Hour)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

func Schema(db *sql.DB) error {
	content, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("read schema.sql: %w", err)
	}
	if _, err := db.Exec(string(content)); err != nil {
		return fmt.Errorf("exec schema: %w", err)
	}
	return nil
}

func Seed(db *sql.DB) {
	seedTickets(db)
	log.Println("Ticket seed data inserted (or already exists)")
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go build ./...
```

Expected: Error about missing `seedTickets` — expected, added next task.

- [ ] **Step 3: Commit**

```bash
git add ticket-service/db/init.go
git commit -m "feat(ticket-service): add db package with Connect and Schema"
```

---

### Task 10: Create schema.sql and seed.go for ticket-service

**Files:**
- Create: `ticket-service/db/schema.sql`
- Create: `ticket-service/db/seed.go`

- [ ] **Step 1: Create schema.sql**

Create `ticket-service/db/schema.sql`:

```sql
CREATE TABLE IF NOT EXISTS tickets (
    id VARCHAR(255) PRIMARY KEY,
    source VARCHAR(255) NOT NULL,
    destination VARCHAR(255) NOT NULL,
    travel_date VARCHAR(255) NOT NULL,
    available_seats INTEGER NOT NULL DEFAULT 0,
    price NUMERIC(10,2) NOT NULL,
    ticket_type VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS bookings (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    ticket_id VARCHAR(255) NOT NULL,
    seats_booked INTEGER NOT NULL,
    booking_status VARCHAR(255) NOT NULL DEFAULT 'Active',
    booking_date TIMESTAMP NOT NULL,
    total_price NUMERIC(10,2) NOT NULL
);
```

- [ ] **Step 2: Create seed.go**

Create `ticket-service/db/seed.go`:

```go
package db

import "database/sql"

func seedTickets(db *sql.DB) {
	tickets := []struct {
		ID             string
		Source         string
		Destination    string
		TravelDate     string
		AvailableSeats int
		Price          float64
		TicketType     string
	}{
		{"ticket-1", "New York", "Boston", "2026-07-15", 50, 89.99, "Economy"},
		{"ticket-2", "New York", "Washington DC", "2026-07-16", 30, 59.99, "Economy"},
		{"ticket-3", "New York", "Boston", "2026-07-17", 10, 129.99, "Business"},
		{"ticket-4", "Boston", "New York", "2026-07-15", 45, 89.99, "Economy"},
		{"ticket-5", "Chicago", "Detroit", "2026-07-18", 25, 49.99, "Economy"},
		{"ticket-6", "Los Angeles", "San Francisco", "2026-07-20", 60, 39.99, "Economy"},
		{"ticket-7", "Los Angeles", "San Francisco", "2026-07-20", 15, 99.99, "Business"},
		{"ticket-8", "New York", "Chicago", "2026-07-22", 40, 109.99, "Economy"},
	}

	for _, t := range tickets {
		_, _ = db.Exec(`
			INSERT INTO tickets (id, source, destination, travel_date, available_seats, price, ticket_type)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (id) DO NOTHING`,
			t.ID, t.Source, t.Destination, t.TravelDate, t.AvailableSeats, t.Price, t.TicketType,
		)
	}
}
```

- [ ] **Step 3: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go build ./...
```

Expected: No errors.

- [ ] **Step 4: Commit**

```bash
git add ticket-service/db/schema.sql ticket-service/db/seed.go
git commit -m "feat(ticket-service): add schema and seed data"
```

---

### Task 11: Rewrite TicketRepository for PostgreSQL

**Files:**
- Modify: `ticket-service/repository/ticket_repository.go`

- [ ] **Step 1: Rewrite ticket_repository.go with SQL implementation**

Replace the entire file `ticket-service/repository/ticket_repository.go` with:

```go
package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/ticketbooking/ticket-service/models"
)

var (
	ErrTicketNotFound    = errors.New("ticket not found")
	ErrInsufficientSeats = errors.New("not enough available seats")
)

type TicketRepository struct {
	db *sql.DB
}

func NewTicketRepository(db *sql.DB) *TicketRepository {
	return &TicketRepository{db: db}
}

func (r *TicketRepository) Seed() {
	// Seed is handled by db.Seed() at startup
}

func (r *TicketRepository) FindAll() ([]models.Ticket, error) {
	rows, err := r.db.Query("SELECT id, source, destination, travel_date, available_seats, price, ticket_type FROM tickets")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []models.Ticket
	for rows.Next() {
		var t models.Ticket
		if err := rows.Scan(&t.ID, &t.Source, &t.Destination, &t.TravelDate, &t.AvailableSeats, &t.Price, &t.TicketType); err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	if tickets == nil {
		tickets = []models.Ticket{}
	}
	return tickets, nil
}

func (r *TicketRepository) FindByID(id string) (*models.Ticket, error) {
	var t models.Ticket
	err := r.db.QueryRow(
		"SELECT id, source, destination, travel_date, available_seats, price, ticket_type FROM tickets WHERE id = $1",
		id,
	).Scan(&t.ID, &t.Source, &t.Destination, &t.TravelDate, &t.AvailableSeats, &t.Price, &t.TicketType)
	if err == sql.ErrNoRows {
		return nil, ErrTicketNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TicketRepository) Search(req models.SearchRequest) ([]models.Ticket, error) {
	var conditions []string
	var args []interface{}
	argPos := 1

	base := "SELECT id, source, destination, travel_date, available_seats, price, ticket_type FROM tickets"

	if req.Source != "" {
		conditions = append(conditions, "source = $"+itoa(argPos))
		args = append(args, req.Source)
		argPos++
	}
	if req.Destination != "" {
		conditions = append(conditions, "destination = $"+itoa(argPos))
		args = append(args, req.Destination)
		argPos++
	}
	if req.TravelDate != "" {
		conditions = append(conditions, "travel_date = $"+itoa(argPos))
		args = append(args, req.TravelDate)
		argPos++
	}
	if req.TicketType != "" {
		conditions = append(conditions, "ticket_type = $"+itoa(argPos))
		args = append(args, req.TicketType)
		argPos++
	}

	query := base
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []models.Ticket
	for rows.Next() {
		var t models.Ticket
		if err := rows.Scan(&t.ID, &t.Source, &t.Destination, &t.TravelDate, &t.AvailableSeats, &t.Price, &t.TicketType); err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	if tickets == nil {
		tickets = []models.Ticket{}
	}
	return tickets, nil
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}

func (r *TicketRepository) DecrementSeats(id string, count int) error {
	result, err := r.db.Exec(
		"UPDATE tickets SET available_seats = available_seats - $1 WHERE id = $2 AND available_seats >= $1",
		count, id,
	)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrInsufficientSeats
	}
	return nil
}

func (r *TicketRepository) IncrementSeats(id string, count int) error {
	result, err := r.db.Exec(
		"UPDATE tickets SET available_seats = available_seats + $1 WHERE id = $2",
		count, id,
	)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrTicketNotFound
	}
	return nil
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add ticket-service/repository/ticket_repository.go
git commit -m "feat(ticket-service): rewrite TicketRepository with PostgreSQL"
```

---

### Task 12: Rewrite BookingRepository for PostgreSQL

**Files:**
- Modify: `ticket-service/repository/booking_repository.go`

- [ ] **Step 1: Rewrite booking_repository.go with SQL implementation**

Replace the entire file `ticket-service/repository/booking_repository.go` with:

```go
package repository

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/ticketbooking/ticket-service/models"
)

var (
	ErrBookingNotFound   = errors.New("booking not found")
	ErrAlreadyCancelled = errors.New("booking already cancelled")
)

type BookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(booking *models.Booking) error {
	if booking.ID == "" {
		booking.ID = "booking-" + uuid.New().String()[:8]
	}
	booking.BookingDate = time.Now().UTC()
	booking.BookingStatus = "Active"

	err := r.db.QueryRow(
		`INSERT INTO bookings (id, user_id, ticket_id, seats_booked, booking_status, booking_date, total_price)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, booking_date, booking_status`,
		booking.ID, booking.UserID, booking.TicketID, booking.SeatsBooked, booking.BookingStatus, booking.BookingDate, booking.TotalPrice,
	).Scan(&booking.ID, &booking.BookingDate, &booking.BookingStatus)
	if err != nil {
		return err
	}
	return nil
}

func (r *BookingRepository) FindByID(id string) (*models.Booking, error) {
	var b models.Booking
	err := r.db.QueryRow(
		"SELECT id, user_id, ticket_id, seats_booked, booking_status, booking_date, total_price FROM bookings WHERE id = $1",
		id,
	).Scan(&b.ID, &b.UserID, &b.TicketID, &b.SeatsBooked, &b.BookingStatus, &b.BookingDate, &b.TotalPrice)
	if err == sql.ErrNoRows {
		return nil, ErrBookingNotFound
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BookingRepository) FindByUserID(userID string) ([]models.Booking, error) {
	rows, err := r.db.Query(
		"SELECT id, user_id, ticket_id, seats_booked, booking_status, booking_date, total_price FROM bookings WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking
	for rows.Next() {
		var b models.Booking
		if err := rows.Scan(&b.ID, &b.UserID, &b.TicketID, &b.SeatsBooked, &b.BookingStatus, &b.BookingDate, &b.TotalPrice); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	if bookings == nil {
		bookings = []models.Booking{}
	}
	return bookings, nil
}

func (r *BookingRepository) Cancel(id string) error {
	result, err := r.db.Exec(
		"UPDATE bookings SET booking_status = 'Cancelled' WHERE id = $1 AND booking_status != 'Cancelled'",
		id,
	)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrAlreadyCancelled
	}
	return nil
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add ticket-service/repository/booking_repository.go
git commit -m "feat(ticket-service): rewrite BookingRepository with PostgreSQL"
```

---

### Task 13: Wire DB into ticket-service main.go

**Files:**
- Modify: `ticket-service/main.go`

- [ ] **Step 1: Update main.go to connect to PostgreSQL before creating repositories**

Replace the entire file `ticket-service/main.go` with:

```go
package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/ticket-service/config"
	"github.com/ticketbooking/ticket-service/db"
	"github.com/ticketbooking/ticket-service/handlers"
	"github.com/ticketbooking/ticket-service/middleware"
	"github.com/ticketbooking/ticket-service/repository"
	"github.com/ticketbooking/ticket-service/services"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := db.Schema(database); err != nil {
		log.Fatalf("Failed to create schema: %v", err)
	}

	db.Seed(database)

	ticketRepo := repository.NewTicketRepository(database)
	bookingRepo := repository.NewBookingRepository(database)

	ticketService := services.NewTicketService(ticketRepo)
	bookingService := services.NewBookingService(bookingRepo, ticketRepo)

	ticketHandler := handlers.NewTicketHandler(ticketService)
	bookingHandler := handlers.NewBookingHandler(bookingService)

	r := gin.Default()

	r.GET("/api/tickets/search", ticketHandler.Search)

	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		protected.GET("/api/tickets/:id", ticketHandler.GetByID)
		protected.POST("/api/bookings", bookingHandler.CreateBooking)
		protected.GET("/api/bookings", bookingHandler.ListBookings)
		protected.GET("/api/bookings/:id", bookingHandler.GetBooking)
		protected.PUT("/api/bookings/:id/cancel", bookingHandler.CancelBooking)
	}

	log.Printf("Ticket Service starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
```

- [ ] **Step 2: Verify it compiles**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add ticket-service/main.go
git commit -m "feat(ticket-service): wire PostgreSQL into main.go"
```

---

### Task 14: Full build verification and final commit

**Files:** None — verification only

- [ ] **Step 1: Build both services**

```bash
cd D:/Claude/TicketBookingSystem/user-service && go build ./...
cd D:/Claude/TicketBookingSystem/ticket-service && go build ./...
```

Expected: No errors from either service.

- [ ] **Step 2: Verify go.sum files are clean**

```bash
cd D:/Claude/TicketBookingSystem
git add -A
git status
```

Expected: Only `go.sum` files changed (from pgx addition). No unexpected files.

- [ ] **Step 3: Final commit if needed**

```bash
git add user-service/go.sum ticket-service/go.sum
git commit -m "chore: update go.sum files after pgx addition"
```
