# Ticket Booking Application Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a web-based ticket booking platform with React frontend and two Go microservices (User Management + Ticket Management), using static in-memory data and JWT authentication.

**Architecture:** Monorepo with 3 independent projects — `frontend/` (React + Vite + Tailwind), `user-service/` (Go + Gin, port 8081), and `ticket-service/` (Go + Gin, port 8082). Each Go service follows a 3-layer pattern (handler → service → repository). Frontend proxies API calls to both services via Vite dev server. JWT shared secret for cross-service auth.

**Tech Stack:** Go 1.21+, Gin, jwt-go, bcrypt, React 18, Vite, Tailwind CSS, React Router v6, Axios

---

## Phase 1: Monorepo Scaffold

### Task 1: Initialize monorepo structure

**Files:**
- Create: `user-service/main.go`
- Create: `user-service/go.mod`
- Create: `ticket-service/main.go`
- Create: `ticket-service/go.mod`
- Create: `frontend/` (via Vite scaffold)
- Create: `README.md`

- [ ] **Step 1: Initialize Git repo and create directory structure**

```bash
cd D:/Claude/TicketBookingSystem
git init
mkdir -p user-service ticket-service
```

- [ ] **Step 2: Initialize user-service Go module**

```bash
cd user-service
go mod init github.com/ticketbooking/user-service
```

Create `user-service/main.go`:

```go
package main

import (
	"log"
)

func main() {
	log.Println("User Service starting...")
}
```

- [ ] **Step 3: Initialize ticket-service Go module**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go mod init github.com/ticketbooking/ticket-service
```

Create `ticket-service/main.go`:

```go
package main

import (
	"log"
)

func main() {
	log.Println("Ticket Service starting...")
}
```

- [ ] **Step 4: Scaffold React frontend with Vite**

```bash
cd D:/Claude/TicketBookingSystem
npm create vite@latest frontend -- --template react
cd frontend
npm install
```

- [ ] **Step 5: Install frontend dependencies**

```bash
cd D:/Claude/TicketBookingSystem/frontend
npm install react-router-dom axios
npm install -D tailwindcss @tailwindcss/vite
```

- [ ] **Step 6: Configure Tailwind CSS**

Modify `frontend/vite.config.js`:

```js
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    proxy: {
      '/api/users': 'http://localhost:8081',
      '/api/tickets': 'http://localhost:8082',
      '/api/bookings': 'http://localhost:8082',
    }
  }
})
```

Replace `frontend/src/index.css` with:

```css
@import "tailwindcss";
```

- [ ] **Step 7: Verify all 3 projects start**

```bash
# Terminal 1
cd D:/Claude/TicketBookingSystem/user-service && go run main.go
# Expected: "User Service starting..."

# Terminal 2
cd D:/Claude/TicketBookingSystem/ticket-service && go run main.go
# Expected: "Ticket Service starting..."

# Terminal 3
cd D:/Claude/TicketBookingSystem/frontend && npm run dev
# Expected: Vite dev server on http://localhost:5173
```

- [ ] **Step 8: Commit scaffold**

```bash
cd D:/Claude/TicketBookingSystem
git add -A
git commit -m "chore: scaffold monorepo with frontend, user-service, ticket-service"
```

---

## Phase 2: User Service

### Task 2: User Service — Config & Models

**Files:**
- Create: `user-service/config/config.go`
- Create: `user-service/models/user.go`

- [ ] **Step 1: Create config**

Create `user-service/config/config.go`:

```go
package config

import "os"

type Config struct {
	Port     string
	JWTSecret string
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
	return &Config{
		Port:     port,
		JWTSecret: secret,
	}
}
```

- [ ] **Step 2: Create user models**

Create `user-service/models/user.go`:

```go
package models

import "time"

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


type RegisterRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Phone     string `json:"phone" binding:"required"`
	Password  string `json:"password" binding:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Phone     string `json:"phone" binding:"required"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
```

- [ ] **Step 3: Verify compilation**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go build ./...
```

Expected: No errors.

- [ ] **Step 4: Commit**

```bash
git add user-service/config/ user-service/models/
git commit -m "feat(user-service): add config and user models"
```

---

### Task 3: User Service — Repository

**Files:**
- Create: `user-service/repository/user_repository.go`
- Create: `user-service/repository/user_repository_test.go`

- [ ] **Step 1: Write failing tests**

Create `user-service/repository/user_repository_test.go`:

```go
package repository

import (
	"testing"

	"github.com/ticketbooking/user-service/models"
)

func newTestRepo() *UserRepository {
	repo := NewUserRepository()
	repo.Seed()
	return repo
}

func TestFindByEmailReturnsUser(t *testing.T) {
	repo := newTestRepo()
	user, err := repo.FindByEmail("john@example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Email != "john@example.com" {
		t.Errorf("expected john@example.com, got %s", user.Email)
	}
}

func TestFindByEmailReturnsNilWhenNotFound(t *testing.T) {
	repo := newTestRepo()
	_, err := repo.FindByEmail("nonexistent@example.com")
	if err == nil {
		t.Fatal("expected error for nonexistent email")
	}
}

func TestFindByIDReturnsUser(t *testing.T) {
	repo := newTestRepo()
	users, _ := repo.FindAll()
	user, err := repo.FindByID(users[0].ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.ID != users[0].ID {
		t.Errorf("expected user ID %s, got %s", users[0].ID, user.ID)
	}
}

func TestFindByIDReturnsErrorWhenNotFound(t *testing.T) {
	repo := newTestRepo()
	_, err := repo.FindByID("nonexistent-id")
	if err == nil {
		t.Fatal("expected error for nonexistent ID")
	}
}

func TestCreateAddsUser(t *testing.T) {
	repo := newTestRepo()
	initialCount, _ := repo.FindAll()
	newUser := &models.User{
		ID:           "user-new",
		FirstName:    "Test",
		LastName:     "User",
		Email:        "test@example.com",
		Phone:        "1234567890",
		PasswordHash: "$2a$10$hash",
	}
	err := repo.Create(newUser)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	afterCount, _ := repo.FindAll()
	if len(afterCount) != len(initialCount)+1 {
		t.Errorf("expected count %d, got %d", len(initialCount)+1, len(afterCount))
	}
}

func TestCreateFailsForDuplicateEmail(t *testing.T) {
	repo := newTestRepo()
	duplicate := &models.User{
		ID:           "user-dup",
		FirstName:    "Dup",
		LastName:     "User",
		Email:        "john@example.com",
		Phone:        "0000000000",
		PasswordHash: "$2a$10$hash",
	}
	err := repo.Create(duplicate)
	if err == nil {
		t.Fatal("expected error for duplicate email")
	}
}

func TestUpdateModifiesUser(t *testing.T) {
	repo := newTestRepo()
	user, _ := repo.FindByEmail("john@example.com")
	user.FirstName = "Updated"
	err := repo.Update(user)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	updated, _ := repo.FindByEmail("john@example.com")
	if updated.FirstName != "Updated" {
		t.Errorf("expected Updated, got %s", updated.FirstName)
	}
}

func TestUpdatePassword(t *testing.T) {
	repo := newTestRepo()
	user, _ := repo.FindByEmail("john@example.com")
	newHash := "$2a$10$newhash"
	err := repo.UpdatePassword(user.ID, newHash)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	updated, _ := repo.FindByEmail("john@example.com")
	if updated.PasswordHash != newHash {
		t.Errorf("password hash not updated")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go test ./repository/ -v
```

Expected: FAIL — `NewUserRepository` not defined.

- [ ] **Step 3: Write repository implementation**

Create `user-service/repository/user_repository.go`:

```go
package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ticketbooking/user-service/models"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
)

type UserRepository struct {
	mu    sync.RWMutex
	users []models.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: []models.User{},
	}
}

func (r *UserRepository) Seed() {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	r.users = []models.User{
		{
			ID:           "user-1",
			FirstName:    "John",
			LastName:     "Doe",
			Email:        "john@example.com",
			Phone:        "1234567890",
			PasswordHash: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // password: password123
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			ID:           "user-2",
			FirstName:    "Jane",
			LastName:     "Smith",
			Email:        "jane@example.com",
			Phone:        "0987654321",
			PasswordHash: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy", // password: password123
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	}
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for i := range r.users {
		if r.users[i].Email == email {
			return &r.users[i], nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *UserRepository) FindByID(id string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for i := range r.users {
		if r.users[i].ID == id {
			return &r.users[i], nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *UserRepository) FindAll() ([]models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]models.User, len(r.users))
	copy(result, r.users)
	return result, nil
}

func (r *UserRepository) Create(user *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.users {
		if r.users[i].Email == user.Email {
			return ErrEmailAlreadyExists
		}
	}
	if user.ID == "" {
		user.ID = "user-" + uuid.New().String()[:8]
	}
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	r.users = append(r.users, *user)
	return nil
}

func (r *UserRepository) Update(user *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.users {
		if r.users[i].ID == user.ID {
			user.UpdatedAt = time.Now()
			r.users[i] = *user
			return nil
		}
	}
	return ErrUserNotFound
}

func (r *UserRepository) UpdatePassword(userID, newHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.users {
		if r.users[i].ID == userID {
			r.users[i].PasswordHash = newHash
			r.users[i].UpdatedAt = time.Now()
			return nil
		}
	}
	return ErrUserNotFound
}
```

- [ ] **Step 4: Install google/uuid dependency**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go get github.com/google/uuid
go mod tidy
```

- [ ] **Step 5: Run tests to verify they pass**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go test ./repository/ -v
```

Expected: All 8 tests PASS.

- [ ] **Step 6: Commit**

```bash
git add user-service/repository/
git commit -m "feat(user-service): add user repository with in-memory store and tests"
```

---

### Task 4: User Service — Service Layer

**Files:**
- Create: `user-service/services/user_service.go`
- Create: `user-service/services/user_service_test.go`

- [ ] **Step 1: Write failing tests**

Create `user-service/services/user_service_test.go`:

```go
package services

import (
	"testing"

	"github.com/ticketbooking/user-service/models"
	"github.com/ticketbooking/user-service/repository"
)

const testJWTSecret = "test-secret"

func newTestUserService() *UserService {
	repo := repository.NewUserRepository()
	repo.Seed()
	return NewUserService(repo, testJWTSecret)
}

func TestRegister(t *testing.T) {
	svc := newTestUserService()
	req := models.RegisterRequest{
		FirstName: "New",
		LastName:  "User",
		Email:     "new@example.com",
		Phone:     "5551234567",
		Password:  "securepass123",
	}
	resp, err := svc.Register(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}
	if resp.User.Email != "new@example.com" {
		t.Errorf("expected new@example.com, got %s", resp.User.Email)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	svc := newTestUserService()
	req := models.RegisterRequest{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@example.com",
		Phone:     "5551234567",
		Password:  "securepass123",
	}
	_, err := svc.Register(req)
	if err == nil {
		t.Fatal("expected error for duplicate email")
	}
}

func TestLoginSuccess(t *testing.T) {
	svc := newTestUserService()
	req := models.LoginRequest{
		Email:    "john@example.com",
		Password: "password123",
	}
	resp, err := svc.Login(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Token == "" {
		t.Error("expected non-empty token")
	}
	if resp.User.FirstName != "John" {
		t.Errorf("expected John, got %s", resp.User.FirstName)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	svc := newTestUserService()
	req := models.LoginRequest{
		Email:    "john@example.com",
		Password: "wrongpassword",
	}
	_, err := svc.Login(req)
	if err == nil {
		t.Fatal("expected error for wrong password")
	}
}

func TestLoginNonexistentUser(t *testing.T) {
	svc := newTestUserService()
	req := models.LoginRequest{
		Email:    "nobody@example.com",
		Password: "password123",
	}
	_, err := svc.Login(req)
	if err == nil {
		t.Fatal("expected error for nonexistent user")
	}
}

func TestGetProfile(t *testing.T) {
	svc := newTestUserService()
	user, err := svc.GetProfile("user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.ID != "user-1" {
		t.Errorf("expected user-1, got %s", user.ID)
	}
}

func TestUpdateProfile(t *testing.T) {
	svc := newTestUserService()
	req := models.UpdateProfileRequest{
		FirstName: "Updated",
		LastName:  "Name",
		Phone:     "9999999999",
	}
	user, err := svc.UpdateProfile("user-1", req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.FirstName != "Updated" {
		t.Errorf("expected Updated, got %s", user.FirstName)
	}
	if user.Email != "john@example.com" {
		t.Errorf("email should not change, got %s", user.Email)
	}
}

func TestChangePasswordSuccess(t *testing.T) {
	svc := newTestUserService()
	err := svc.ChangePassword("user-1", "password123", "newpass1234")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	// Verify new password works
	req := models.LoginRequest{
		Email:    "john@example.com",
		Password: "newpass1234",
	}
	_, err = svc.Login(req)
	if err != nil {
		t.Errorf("expected login with new password to succeed, got %v", err)
	}
}

func TestChangePasswordWrongCurrent(t *testing.T) {
	svc := newTestUserService()
	err := svc.ChangePassword("user-1", "wrongpass", "newpass1234")
	if err == nil {
		t.Fatal("expected error for wrong current password")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go test ./services/ -v
```

Expected: FAIL — `NewUserService` not defined.

- [ ] **Step 3: Write service implementation**

Create `user-service/services/user_service.go`:

```go
package services

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"github.com/ticketbooking/user-service/models"
	"github.com/ticketbooking/user-service/repository"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
	ErrWrongPassword      = errors.New("current password is incorrect")
)

type UserService struct {
	repo       *repository.UserRepository
	jwtSecret  string
}

func NewUserService(repo *repository.UserRepository, jwtSecret string) *UserService {
	return &UserService{repo: repo, jwtSecret: jwtSecret}
}

func (s *UserService) generateToken(userID, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *UserService) Register(req models.RegisterRequest) (*models.AuthResponse, error) {
	if _, err := s.repo.FindByEmail(req.Email); err == nil {
		return nil, repository.ErrEmailAlreadyExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: string(hash),
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	token, err := s.generateToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{Token: token, User: *user}, nil
}

func (s *UserService) Login(req models.LoginRequest) (*models.AuthResponse, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := s.generateToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{Token: token, User: *user}, nil
}

func (s *UserService) GetProfile(userID string) (*models.User, error) {
	return s.repo.FindByID(userID)
}

func (s *UserService) UpdateProfile(userID string, req models.UpdateProfileRequest) (*models.User, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.Phone = req.Phone

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) ChangePassword(userID, currentPassword, newPassword string) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
		return ErrWrongPassword
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.repo.UpdatePassword(userID, string(newHash))
}
```

- [ ] **Step 4: Install dependencies**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
go mod tidy
```

- [ ] **Step 5: Run tests to verify they pass**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go test ./services/ -v
```

Expected: All 10 tests PASS.

- [ ] **Step 6: Commit**

```bash
git add user-service/services/
git commit -m "feat(user-service): add user service with auth, profile, password change"
```

---

### Task 5: User Service — Auth Middleware

**Files:**
- Create: `user-service/middleware/auth.go`

- [ ] **Step 1: Create JWT auth middleware**

Create `user-service/middleware/auth.go`:

```go
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		userID, ok := claims["user_id"].(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token: missing user_id"})
			c.Abort()
			return
		}

		email, _ := claims["email"].(string)
		c.Set("user_id", userID)
		c.Set("email", email)
		c.Next()
	}
}
```

- [ ] **Step 2: Verify compilation**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add user-service/middleware/
git commit -m "feat(user-service): add JWT auth middleware"
```

---

### Task 6: User Service — Handlers

**Files:**
- Create: `user-service/handlers/user_handler.go`

- [ ] **Step 1: Create user handlers**

Create `user-service/handlers/user_handler.go`:

```go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/user-service/models"
	"github.com/ticketbooking/user-service/services"
)

type UserHandler struct {
	service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.Register(req)
	if err != nil {
		status := http.StatusInternalServerError
		if err == services.ErrInvalidCredentials || err == services.ErrUserNotFound {
			status = http.StatusUnauthorized
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *UserHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.Login(req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetString("user_id")
	user, err := h.service.GetProfile(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetString("user_id")
	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.UpdateProfile(userID, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID := c.GetString("user_id")
	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	err := h.service.ChangePassword(userID, req.CurrentPassword, req.NewPassword)
	if err != nil {
		status := http.StatusBadRequest
		if err == services.ErrWrongPassword {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password changed successfully"})
}
```

- [ ] **Step 2: Verify compilation**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go build ./...
```

Expected: No errors.

- [ ] **Step 3: Commit**

```bash
git add user-service/handlers/
git commit -m "feat(user-service): add user HTTP handlers"
```

---

### Task 7: User Service — Main.go Wiring

**Files:**
- Modify: `user-service/main.go`

- [ ] **Step 1: Wire up main.go with Gin router**

Replace `user-service/main.go`:

```go
package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/user-service/config"
	"github.com/ticketbooking/user-service/handlers"
	"github.com/ticketbooking/user-service/middleware"
	"github.com/ticketbooking/user-service/repository"
	"github.com/ticketbooking/user-service/services"
)

func main() {
	cfg := config.Load()

	// Repository
	userRepo := repository.NewUserRepository()
	userRepo.Seed()

	// Service
	userService := services.NewUserService(userRepo, cfg.JWTSecret)

	// Handler
	userHandler := handlers.NewUserHandler(userService)

	// Router
	r := gin.Default()

	// Public routes
	r.POST("/api/users/register", userHandler.Register)
	r.POST("/api/users/login", userHandler.Login)

	// Protected routes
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

- [ ] **Step 2: Install Gin**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go get github.com/gin-gonic/gin
go mod tidy
```

- [ ] **Step 3: Run the service and test endpoints**

```bash
cd D:/Claude/TicketBookingSystem/user-service
go run main.go &
sleep 2

# Test register
curl -s -X POST http://localhost:8081/api/users/register \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Test","last_name":"User","email":"test@example.com","phone":"5551234567","password":"password123"}'
# Expected: {"token":"eyJ...","user":{...}}

# Test login
curl -s -X POST http://localhost:8081/api/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}'
# Expected: {"token":"eyJ...","user":{...,"first_name":"John"}}

# Test get profile (save token from login response)
TOKEN=$(curl -s -X POST http://localhost:8081/api/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}' | python -c "import sys,json; print(json.load(sys.stdin)['token'])")
curl -s http://localhost:8081/api/users/profile -H "Authorization: Bearer $TOKEN"
# Expected: {"id":"user-1","first_name":"John",...}

kill %1
```

- [ ] **Step 4: Commit**

```bash
git add user-service/main.go user-service/go.mod user-service/go.sum
git commit -m "feat(user-service): wire up Gin router with all endpoints"
```

---

## Phase 3: Ticket Service

### Task 8: Ticket Service — Config & Models

**Files:**
- Create: `ticket-service/config/config.go`
- Create: `ticket-service/models/ticket.go`
- Create: `ticket-service/models/booking.go`

- [ ] **Step 1: Create config**

Create `ticket-service/config/config.go`:

```go
package config

import "os"

type Config struct {
	Port      string
	JWTSecret string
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
	return &Config{
		Port:      port,
		JWTSecret: secret,
	}
}
```

- [ ] **Step 2: Create ticket model**

Create `ticket-service/models/ticket.go`:

```go
package models

type Ticket struct {
	ID             string  `json:"id"`
	Source         string  `json:"source"`
	Destination    string  `json:"destination"`
	TravelDate     string  `json:"travel_date"`
	AvailableSeats int     `json:"available_seats"`
	Price          float64 `json:"price"`
	TicketType     string  `json:"ticket_type"`
}

type SearchRequest struct {
	Source      string `form:"source"`
	Destination string `form:"destination"`
	TravelDate  string `form:"travel_date"`
	TicketType  string `form:"ticket_type"`
}
```

- [ ] **Step 3: Create booking model**

Create `ticket-service/models/booking.go`:

```go
package models

import "time"

type Booking struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	TicketID      string    `json:"ticket_id"`
	SeatsBooked   int       `json:"seats_booked"`
	BookingStatus string    `json:"booking_status"` // "Active" or "Cancelled"
	BookingDate   time.Time `json:"booking_date"`
	TotalPrice    float64   `json:"total_price"`
}

type CreateBookingRequest struct {
	TicketID    string `json:"ticket_id" binding:"required"`
	SeatsBooked int    `json:"seats_booked" binding:"required,min=1"`
}
```

- [ ] **Step 4: Verify compilation**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go build ./...
```

Expected: No errors.

- [ ] **Step 5: Commit**

```bash
git add ticket-service/config/ ticket-service/models/
git commit -m "feat(ticket-service): add config and ticket/booking models"
```

---

### Task 9: Ticket Service — Repositories

**Files:**
- Create: `ticket-service/repository/ticket_repository.go`
- Create: `ticket-service/repository/ticket_repository_test.go`
- Create: `ticket-service/repository/booking_repository.go`
- Create: `ticket-service/repository/booking_repository_test.go`

- [ ] **Step 1: Write failing ticket repository tests**

Create `ticket-service/repository/ticket_repository_test.go`:

```go
package repository

import (
	"testing"

	"github.com/ticketbooking/ticket-service/models"
)

func newTestTicketRepo() *TicketRepository {
	repo := NewTicketRepository()
	repo.Seed()
	return repo
}

func TestFindAllTickets(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, err := repo.FindAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(tickets) == 0 {
		t.Error("expected seeded tickets")
	}
}

func TestFindByID(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, _ := repo.FindAll()
	ticket, err := repo.FindByID(tickets[0].ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if ticket.ID != tickets[0].ID {
		t.Errorf("expected %s, got %s", tickets[0].ID, ticket.ID)
	}
}

func TestFindByIDNotFound(t *testing.T) {
	repo := newTestTicketRepo()
	_, err := repo.FindByID("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent ticket")
	}
}

func TestSearchBySource(t *testing.T) {
	repo := newTestTicketRepo()
	results, _ := repo.Search(models.SearchRequest{Source: "New York"})
	if len(results) == 0 {
		t.Error("expected tickets from New York")
	}
}

func TestDecrementSeats(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, _ := repo.FindAll()
	originalSeats := tickets[0].AvailableSeats
	err := repo.DecrementSeats(tickets[0].ID, 2)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	updated, _ := repo.FindByID(tickets[0].ID)
	if updated.AvailableSeats != originalSeats-2 {
		t.Errorf("expected %d seats, got %d", originalSeats-2, updated.AvailableSeats)
	}
}

func TestDecrementSeatsInsufficient(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, _ := repo.FindAll()
	err := repo.DecrementSeats(tickets[0].ID, 999)
	if err == nil {
		t.Fatal("expected error for insufficient seats")
	}
}

func TestIncrementSeats(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, _ := repo.FindAll()
	originalSeats := tickets[0].AvailableSeats
	repo.DecrementSeats(tickets[0].ID, 2)
	repo.IncrementSeats(tickets[0].ID, 1)
	updated, _ := repo.FindByID(tickets[0].ID)
	if updated.AvailableSeats != originalSeats-1 {
		t.Errorf("expected %d seats, got %d", originalSeats-1, updated.AvailableSeats)
	}
}
```

- [ ] **Step 2: Write failing booking repository tests**

Create `ticket-service/repository/booking_repository_test.go`:

```go
package repository

import (
	"testing"

	"github.com/ticketbooking/ticket-service/models"
)

func newTestBookingRepo() *BookingRepository {
	return NewBookingRepository()
}

func TestCreateBooking(t *testing.T) {
	repo := newTestBookingRepo()
	booking := &models.Booking{
		ID:            "booking-1",
		UserID:        "user-1",
		TicketID:      "ticket-1",
		SeatsBooked:   2,
		BookingStatus: "Active",
		TotalPrice:    100.0,
	}
	err := repo.Create(booking)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	bookings, _ := repo.FindByUserID("user-1")
	if len(bookings) != 1 {
		t.Errorf("expected 1 booking, got %d", len(bookings))
	}
}

func TestFindByUserID(t *testing.T) {
	repo := newTestBookingRepo()
	repo.Create(&models.Booking{ID: "b1", UserID: "user-1", TicketID: "t1", SeatsBooked: 1, BookingStatus: "Active", TotalPrice: 50})
	repo.Create(&models.Booking{ID: "b2", UserID: "user-2", TicketID: "t2", SeatsBooked: 1, BookingStatus: "Active", TotalPrice: 50})
	repo.Create(&models.Booking{ID: "b3", UserID: "user-1", TicketID: "t3", SeatsBooked: 2, BookingStatus: "Active", TotalPrice: 100})

	bookings, err := repo.FindByUserID("user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(bookings) != 2 {
		t.Errorf("expected 2 bookings for user-1, got %d", len(bookings))
	}
}

func TestFindByID(t *testing.T) {
	repo := newTestBookingRepo()
	repo.Create(&models.Booking{ID: "b1", UserID: "user-1", TicketID: "t1", SeatsBooked: 1, BookingStatus: "Active", TotalPrice: 50})
	booking, err := repo.FindByID("b1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if booking.ID != "b1" {
		t.Errorf("expected b1, got %s", booking.ID)
	}
}

func TestCancelBooking(t *testing.T) {
	repo := newTestBookingRepo()
	repo.Create(&models.Booking{ID: "b1", UserID: "user-1", TicketID: "t1", SeatsBooked: 1, BookingStatus: "Active", TotalPrice: 50})
	err := repo.Cancel("b1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	booking, _ := repo.FindByID("b1")
	if booking.BookingStatus != "Cancelled" {
		t.Errorf("expected Cancelled, got %s", booking.BookingStatus)
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go test ./repository/ -v
```

Expected: FAIL.

- [ ] **Step 4: Write ticket repository implementation**

Create `ticket-service/repository/ticket_repository.go`:

```go
package repository

import (
	"errors"
	"sync"

	"github.com/ticketbooking/ticket-service/models"
)

var (
	ErrTicketNotFound = errors.New("ticket not found")
	ErrInsufficientSeats = errors.New("not enough available seats")
)

type TicketRepository struct {
	mu      sync.RWMutex
	tickets []models.Ticket
}

func NewTicketRepository() *TicketRepository {
	return &TicketRepository{tickets: []models.Ticket{}}
}

func (r *TicketRepository) Seed() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tickets = []models.Ticket{
		{ID: "ticket-1", Source: "New York", Destination: "Boston", TravelDate: "2026-07-15", AvailableSeats: 50, Price: 89.99, TicketType: "Economy"},
		{ID: "ticket-2", Source: "New York", Destination: "Washington DC", TravelDate: "2026-07-16", AvailableSeats: 30, Price: 59.99, TicketType: "Economy"},
		{ID: "ticket-3", Source: "New York", Destination: "Boston", TravelDate: "2026-07-17", AvailableSeats: 10, Price: 129.99, TicketType: "Business"},
		{ID: "ticket-4", Source: "Boston", Destination: "New York", TravelDate: "2026-07-15", AvailableSeats: 45, Price: 89.99, TicketType: "Economy"},
		{ID: "ticket-5", Source: "Chicago", Destination: "Detroit", TravelDate: "2026-07-18", AvailableSeats: 25, Price: 49.99, TicketType: "Economy"},
		{ID: "ticket-6", Source: "Los Angeles", Destination: "San Francisco", TravelDate: "2026-07-20", AvailableSeats: 60, Price: 39.99, TicketType: "Economy"},
		{ID: "ticket-7", Source: "Los Angeles", Destination: "San Francisco", TravelDate: "2026-07-20", AvailableSeats: 15, Price: 99.99, TicketType: "Business"},
		{ID: "ticket-8", Source: "New York", Destination: "Chicago", TravelDate: "2026-07-22", AvailableSeats: 40, Price: 109.99, TicketType: "Economy"},
	}
}

func (r *TicketRepository) FindAll() ([]models.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]models.Ticket, len(r.tickets))
	copy(result, r.tickets)
	return result, nil
}

func (r *TicketRepository) FindByID(id string) (*models.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for i := range r.tickets {
		if r.tickets[i].ID == id {
			return &r.tickets[i], nil
		}
	}
	return nil, ErrTicketNotFound
}

func (r *TicketRepository) Search(req models.SearchRequest) ([]models.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var results []models.Ticket
	for _, t := range r.tickets {
		if req.Source != "" && t.Source != req.Source {
			continue
		}
		if req.Destination != "" && t.Destination != req.Destination {
			continue
		}
		if req.TravelDate != "" && t.TravelDate != req.TravelDate {
			continue
		}
		if req.TicketType != "" && t.TicketType != req.TicketType {
			continue
		}
		results = append(results, t)
	}
	if results == nil {
		results = []models.Ticket{}
	}
	return results, nil
}

func (r *TicketRepository) DecrementSeats(id string, count int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.tickets {
		if r.tickets[i].ID == id {
			if r.tickets[i].AvailableSeats < count {
				return ErrInsufficientSeats
			}
			r.tickets[i].AvailableSeats -= count
			return nil
		}
	}
	return ErrTicketNotFound
}

func (r *TicketRepository) IncrementSeats(id string, count int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.tickets {
		if r.tickets[i].ID == id {
			r.tickets[i].AvailableSeats += count
			return nil
		}
	}
	return ErrTicketNotFound
}
```

- [ ] **Step 5: Write booking repository implementation**

Create `ticket-service/repository/booking_repository.go`:

```go
package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ticketbooking/ticket-service/models"
)

var (
	ErrBookingNotFound = errors.New("booking not found")
	ErrAlreadyCancelled = errors.New("booking already cancelled")
)

type BookingRepository struct {
	mu       sync.RWMutex
	bookings []models.Booking
}

func NewBookingRepository() *BookingRepository {
	return &BookingRepository{bookings: []models.Booking{}}
}

func (r *BookingRepository) Create(booking *models.Booking) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if booking.ID == "" {
		booking.ID = "booking-" + uuid.New().String()[:8]
	}
	booking.BookingDate = time.Now()
	booking.BookingStatus = "Active"
	r.bookings = append(r.bookings, *booking)
	return nil
}

func (r *BookingRepository) FindByID(id string) (*models.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for i := range r.bookings {
		if r.bookings[i].ID == id {
			return &r.bookings[i], nil
		}
	}
	return nil, ErrBookingNotFound
}

func (r *BookingRepository) FindByUserID(userID string) ([]models.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var results []models.Booking
	for _, b := range r.bookings {
		if b.UserID == userID {
			results = append(results, b)
		}
	}
	if results == nil {
		results = []models.Booking{}
	}
	return results, nil
}

func (r *BookingRepository) Cancel(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.bookings {
		if r.bookings[i].ID == id {
			if r.bookings[i].BookingStatus == "Cancelled" {
				return ErrAlreadyCancelled
			}
			r.bookings[i].BookingStatus = "Cancelled"
			return nil
		}
	}
	return ErrBookingNotFound
}
```

- [ ] **Step 6: Install dependencies**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go get github.com/google/uuid
go mod tidy
```

- [ ] **Step 7: Run tests to verify they pass**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go test ./repository/ -v
```

Expected: All 11 tests PASS.

- [ ] **Step 8: Commit**

```bash
git add ticket-service/repository/
git commit -m "feat(ticket-service): add ticket and booking repositories with tests"
```

---

### Task 10: Ticket Service — Service Layer

**Files:**
- Create: `ticket-service/services/ticket_service.go`
- Create: `ticket-service/services/booking_service.go`
- Create: `ticket-service/services/booking_service_test.go`

- [ ] **Step 1: Write ticket service**

Create `ticket-service/services/ticket_service.go`:

```go
package services

import (
	"github.com/ticketbooking/ticket-service/models"
	"github.com/ticketbooking/ticket-service/repository"
)

type TicketService struct {
	repo *repository.TicketRepository
}

func NewTicketService(repo *repository.TicketRepository) *TicketService {
	return &TicketService{repo: repo}
}

func (s *TicketService) Search(req models.SearchRequest) ([]models.Ticket, error) {
	return s.repo.Search(req)
}

func (s *TicketService) GetByID(id string) (*models.Ticket, error) {
	return s.repo.FindByID(id)
}
```

- [ ] **Step 2: Write failing booking service tests**

Create `ticket-service/services/booking_service_test.go`:

```go
package services

import (
	"testing"

	"github.com/ticketbooking/ticket-service/repository"
)

func newTestBookingService() *BookingService {
	ticketRepo := repository.NewTicketRepository()
	ticketRepo.Seed()
	bookingRepo := repository.NewBookingRepository()
	return NewBookingService(bookingRepo, ticketRepo)
}

func TestCreateBooking(t *testing.T) {
	svc := newTestBookingService()
	booking, err := svc.CreateBooking("user-1", "ticket-1", 2)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if booking.BookingStatus != "Active" {
		t.Errorf("expected Active, got %s", booking.BookingStatus)
	}
	if booking.SeatsBooked != 2 {
		t.Errorf("expected 2 seats, got %d", booking.SeatsBooked)
	}
	if booking.UserID != "user-1" {
		t.Errorf("expected user-1, got %s", booking.UserID)
	}
}

func TestCreateBookingInsufficientSeats(t *testing.T) {
	svc := newTestBookingService()
	_, err := svc.CreateBooking("user-1", "ticket-1", 999)
	if err == nil {
		t.Fatal("expected error for insufficient seats")
	}
}

func TestCreateBookingNonexistentTicket(t *testing.T) {
	svc := newTestBookingService()
	_, err := svc.CreateBooking("user-1", "nonexistent", 1)
	if err == nil {
		t.Fatal("expected error for nonexistent ticket")
	}
}

func TestGetUserBookings(t *testing.T) {
	svc := newTestBookingService()
	svc.CreateBooking("user-1", "ticket-1", 1)
	svc.CreateBooking("user-2", "ticket-2", 1)
	svc.CreateBooking("user-1", "ticket-3", 2)

	bookings, err := svc.GetUserBookings("user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(bookings) != 2 {
		t.Errorf("expected 2 bookings, got %d", len(bookings))
	}
}

func TestGetBookingByID(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", 1)
	booking, err := svc.GetBookingByID(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if booking.ID != created.ID {
		t.Errorf("expected %s, got %s", created.ID, booking.ID)
	}
}

func TestGetBookingByIDWrongOwner(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", 1)
	_, err := svc.GetBookingByIDWithOwner(created.ID, "user-2")
	if err == nil {
		t.Fatal("expected error when accessing another user's booking")
	}
}

func TestCancelBooking(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", 2)
	err := svc.CancelBooking(created.ID, "user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	booking, _ := svc.GetBookingByID(created.ID)
	if booking.BookingStatus != "Cancelled" {
		t.Errorf("expected Cancelled, got %s", booking.BookingStatus)
	}
}

func TestCancelBookingWrongOwner(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", 1)
	err := svc.CancelBooking(created.ID, "user-2")
	if err == nil {
		t.Fatal("expected error when canceling another user's booking")
	}
}

func TestCancelAlreadyCancelled(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", 1)
	svc.CancelBooking(created.ID, "user-1")
	err := svc.CancelBooking(created.ID, "user-1")
	if err == nil {
		t.Fatal("expected error when canceling already cancelled booking")
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go test ./services/ -v
```

Expected: FAIL.

- [ ] **Step 4: Write booking service implementation**

Create `ticket-service/services/booking_service.go`:

```go
package services

import (
	"errors"

	"github.com/ticketbooking/ticket-service/repository"
)

var (
	ErrNotYourBooking = errors.New("you can only access your own bookings")
)

type BookingService struct {
	bookingRepo *repository.BookingRepository
	ticketRepo  *repository.TicketRepository
}

func NewBookingService(bookingRepo *repository.BookingRepository, ticketRepo *repository.TicketRepository) *BookingService {
	return &BookingService{
		bookingRepo: bookingRepo,
		ticketRepo:  ticketRepo,
	}
}

func (s *BookingService) CreateBooking(userID, ticketID string, seatsBooked int) (*models.Booking, error) {
	ticket, err := s.ticketRepo.FindByID(ticketID)
	if err != nil {
		return nil, err
	}

	if err := s.ticketRepo.DecrementSeats(ticketID, seatsBooked); err != nil {
		return nil, err
	}

	totalPrice := float64(seatsBooked) * ticket.Price
	booking := &models.Booking{
		UserID:      userID,
		TicketID:    ticketID,
		SeatsBooked: seatsBooked,
		TotalPrice:  totalPrice,
	}

	if err := s.bookingRepo.Create(booking); err != nil {
		s.ticketRepo.IncrementSeats(ticketID, seatsBooked)
		return nil, err
	}

	return booking, nil
}

func (s *BookingService) GetUserBookings(userID string) ([]models.Booking, error) {
	return s.bookingRepo.FindByUserID(userID)
}

func (s *BookingService) GetBookingByID(id string) (*models.Booking, error) {
	return s.bookingRepo.FindByID(id)
}

func (s *BookingService) GetBookingByIDWithOwner(id, userID string) (*models.Booking, error) {
	booking, err := s.bookingRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if booking.UserID != userID {
		return nil, ErrNotYourBooking
	}
	return booking, nil
}

func (s *BookingService) CancelBooking(id, userID string) error {
	booking, err := s.bookingRepo.FindByID(id)
	if err != nil {
		return err
	}
	if booking.UserID != userID {
		return ErrNotYourBooking
	}
	if err := s.bookingRepo.Cancel(id); err != nil {
		return err
	}
	s.ticketRepo.IncrementSeats(booking.TicketID, booking.SeatsBooked)
	return nil
}
```

- [ ] **Step 5: Run tests to verify they pass**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go test ./services/ -v
```

Expected: All 9 tests PASS.

- [ ] **Step 6: Commit**

```bash
git add ticket-service/services/
git commit -m "feat(ticket-service): add ticket and booking service layers with tests"
```

---

### Task 11: Ticket Service — Auth Middleware

**Files:**
- Create: `ticket-service/middleware/auth.go`

- [ ] **Step 1: Create JWT auth middleware (same pattern as user-service)**

Create `ticket-service/middleware/auth.go`:

```go
package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		userID, ok := claims["user_id"].(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token: missing user_id"})
			c.Abort()
			return
		}

		email, _ := claims["email"].(string)
		c.Set("user_id", userID)
		c.Set("email", email)
		c.Next()
	}
}
```

- [ ] **Step 2: Install JWT dependency**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go get github.com/golang-jwt/jwt/v5
go mod tidy
```

- [ ] **Step 3: Commit**

```bash
git add ticket-service/middleware/
git commit -m "feat(ticket-service): add JWT auth middleware"
```

---

### Task 12: Ticket Service — Handlers

**Files:**
- Create: `ticket-service/handlers/ticket_handler.go`
- Create: `ticket-service/handlers/booking_handler.go`

- [ ] **Step 1: Create ticket handler**

Create `ticket-service/handlers/ticket_handler.go`:

```go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/ticket-service/models"
	"github.com/ticketbooking/ticket-service/services"
)

type TicketHandler struct {
	service *services.TicketService
}

func NewTicketHandler(service *services.TicketService) *TicketHandler {
	return &TicketHandler{service: service}
}

func (h *TicketHandler) Search(c *gin.Context) {
	var req models.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	tickets, err := h.service.Search(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tickets)
}

func (h *TicketHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	ticket, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ticket)
}
```

- [ ] **Step 2: Create booking handler**

Create `ticket-service/handlers/booking_handler.go`:

```go
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/ticket-service/models"
	"github.com/ticketbooking/ticket-service/services"
)

type BookingHandler struct {
	service *services.BookingService
}

func NewBookingHandler(service *services.BookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	userID := c.GetString("user_id")
	var req models.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	booking, err := h.service.CreateBooking(userID, req.TicketID, req.SeatsBooked)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "not enough available seats" {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, booking)
}

func (h *BookingHandler) ListBookings(c *gin.Context) {
	userID := c.GetString("user_id")
	bookings, err := h.service.GetUserBookings(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, bookings)
}

func (h *BookingHandler) GetBooking(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")

	booking, err := h.service.GetBookingByIDWithOwner(id, userID)
	if err != nil {
		status := http.StatusNotFound
		if err == services.ErrNotYourBooking {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, booking)
}

func (h *BookingHandler) CancelBooking(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")

	err := h.service.CancelBooking(id, userID)
	if err != nil {
		status := http.StatusBadRequest
		if err == services.ErrNotYourBooking {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Booking cancelled successfully"})
}
```

- [ ] **Step 3: Verify compilation**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go build ./...
```

Expected: No errors.

- [ ] **Step 4: Commit**

```bash
git add ticket-service/handlers/
git commit -m "feat(ticket-service): add ticket and booking HTTP handlers"
```

---

### Task 13: Ticket Service — Main.go Wiring

**Files:**
- Modify: `ticket-service/main.go`

- [ ] **Step 1: Wire up main.go with Gin router**

Replace `ticket-service/main.go`:

```go
package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/ticket-service/config"
	"github.com/ticketbooking/ticket-service/handlers"
	"github.com/ticketbooking/ticket-service/middleware"
	"github.com/ticketbooking/ticket-service/repository"
	"github.com/ticketbooking/ticket-service/services"
)

func main() {
	cfg := config.Load()

	// Repositories
	ticketRepo := repository.NewTicketRepository()
	ticketRepo.Seed()
	bookingRepo := repository.NewBookingRepository()

	// Services
	ticketService := services.NewTicketService(ticketRepo)
	bookingService := services.NewBookingService(bookingRepo, ticketRepo)

	// Handlers
	ticketHandler := handlers.NewTicketHandler(ticketService)
	bookingHandler := handlers.NewBookingHandler(bookingService)

	// Router
	r := gin.Default()

	// Public routes
	r.GET("/api/tickets/search", ticketHandler.Search)

	// Protected routes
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

- [ ] **Step 2: Install Gin**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go get github.com/gin-gonic/gin
go mod tidy
```

- [ ] **Step 3: Run and test the service**

```bash
cd D:/Claude/TicketBookingSystem/ticket-service
go run main.go &
sleep 2

# Test search (public)
curl -s "http://localhost:8082/api/tickets/search?source=New+York&destination=Boston"
# Expected: JSON array with tickets from New York to Boston

# Test create booking (use token from user-service login)
TOKEN=$(curl -s -X POST http://localhost:8081/api/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}' | python -c "import sys,json; print(json.load(sys.stdin)['token'])")

curl -s -X POST http://localhost:8082/api/bookings \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"ticket_id":"ticket-1","seats_booked":2}'
# Expected: {"id":"booking-...","user_id":"user-1","booking_status":"Active",...}

# Test list bookings
curl -s http://localhost:8082/api/bookings -H "Authorization: Bearer $TOKEN"
# Expected: JSON array with bookings

kill %1
```

- [ ] **Step 4: Commit**

```bash
git add ticket-service/main.go ticket-service/go.mod ticket-service/go.sum
git commit -m "feat(ticket-service): wire up Gin router with all endpoints"
```

---

## Phase 4: React Frontend

### Task 14: Frontend — Clean Up Scaffold & Add Structure

**Files:**
- Modify: `frontend/src/App.jsx`
- Modify: `frontend/src/main.jsx`
- Create: `frontend/src/App.css` (remove default)
- Create: directory structure

- [ ] **Step 1: Create directory structure**

```bash
cd D:/Claude/TicketBookingSystem/frontend/src
mkdir -p components pages context services
```

- [ ] **Step 2: Clean up default Vite files**

Replace `frontend/src/App.jsx`:

```jsx
function App() {
  return (
    <div className="min-h-screen bg-gray-50">
      <h1 className="text-center text-2xl font-bold p-8">Ticket Booking</h1>
    </div>
  )
}

export default App
```

Replace `frontend/src/App.css` with empty file.

- [ ] **Step 3: Verify app runs**

```bash
cd D:/Claude/TicketBookingSystem/frontend
npm run dev
# Expected: App shows "Ticket Booking" at http://localhost:5173
```

- [ ] **Step 4: Commit**

```bash
git add frontend/
git commit -m "feat(frontend): clean up Vite scaffold, create directory structure"
```

---

### Task 15: Frontend — Auth Context & API Services

**Files:**
- Create: `frontend/src/context/AuthContext.jsx`
- Create: `frontend/src/services/userService.js`
- Create: `frontend/src/services/ticketService.js`

- [ ] **Step 1: Create user API service**

Create `frontend/src/services/userService.js`:

```js
import axios from 'axios'

const API_BASE = '/api/users'

export const userService = {
  async register(data) {
    const res = await axios.post(`${API_BASE}/register`, data)
    return res.data
  },

  async login(data) {
    const res = await axios.post(`${API_BASE}/login`, data)
    return res.data
  },

  async getProfile() {
    const res = await axios.get(`${API_BASE}/profile`)
    return res.data
  },

  async updateProfile(data) {
    const res = await axios.put(`${API_BASE}/profile`, data)
    return res.data
  },

  async changePassword(data) {
    const res = await axios.post(`${API_BASE}/change-password`, data)
    return res.data
  },
}
```

- [ ] **Step 2: Create ticket API service**

Create `frontend/src/services/ticketService.js`:

```js
import axios from 'axios'

const TICKET_API = '/api/tickets'
const BOOKING_API = '/api/bookings'

export const ticketService = {
  async searchTickets(params) {
    const res = await axios.get(`${TICKET_API}/search`, { params })
    return res.data
  },

  async getTicketById(id) {
    const res = await axios.get(`${TICKET_API}/${id}`)
    return res.data
  },

  async createBooking(data) {
    const res = await axios.post(BOOKING_API, data)
    return res.data
  },

  async getBookings() {
    const res = await axios.get(BOOKING_API)
    return res.data
  },

  async getBookingById(id) {
    const res = await axios.get(`${BOOKING_API}/${id}`)
    return res.data
  },

  async cancelBooking(id) {
    const res = await axios.put(`${BOOKING_API}/${id}/cancel`)
    return res.data
  },
}
```

- [ ] **Step 3: Create AuthContext**

Create `frontend/src/context/AuthContext.jsx`:

```jsx
import { createContext, useContext, useState, useEffect } from 'react'
import axios from 'axios'
import { userService } from '../services/userService'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [token, setToken] = useState(localStorage.getItem('token'))
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (token) {
      axios.defaults.headers.common['Authorization'] = `Bearer ${token}`
      userService.getProfile()
        .then(setUser)
        .catch(() => {
          localStorage.removeItem('token')
          setToken(null)
          setUser(null)
        })
        .finally(() => setLoading(false))
    } else {
      setLoading(false)
    }
  }, [token])

  const login = async (email, password) => {
    const data = await userService.login({ email, password })
    localStorage.setItem('token', data.token)
    setToken(data.token)
    setUser(data.user)
    return data
  }

  const register = async (userData) => {
    const data = await userService.register(userData)
    localStorage.setItem('token', data.token)
    setToken(data.token)
    setUser(data.user)
    return data
  }

  const logout = () => {
    localStorage.removeItem('token')
    setToken(null)
    setUser(null)
    delete axios.defaults.headers.common['Authorization']
  }

  const isAuthenticated = !!token

  return (
    <AuthContext.Provider value={{ user, token, loading, login, register, logout, isAuthenticated }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}
```

Note: Add `import axios from 'axios'` at the top of `AuthContext.jsx` (the services already import it, but AuthContext needs it for the defaults header).

- [ ] **Step 4: Verify no build errors**

```bash
cd D:/Claude/TicketBookingSystem/frontend
npm run build 2>&1 | tail -5
```

Expected: Build succeeds (pages will be empty but no errors).

- [ ] **Step 5: Commit**

```bash
git add frontend/src/context/ frontend/src/services/
git commit -m "feat(frontend): add AuthContext and API services for user and ticket"
```

---

### Task 16: Frontend — Shared Components (Navbar, ProtectedRoute, Alert)

**Files:**
- Create: `frontend/src/components/Navbar.jsx`
- Create: `frontend/src/components/ProtectedRoute.jsx`
- Create: `frontend/src/components/Alert.jsx`

- [ ] **Step 1: Create Navbar**

Create `frontend/src/components/Navbar.jsx`:

```jsx
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export default function Navbar() {
  const { isAuthenticated, user, logout } = useAuth()
  const navigate = useNavigate()

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  return (
    <nav className="bg-white shadow-sm border-b">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex justify-between h-16 items-center">
          <Link to="/" className="text-xl font-bold text-indigo-600">
            TicketBooking
          </Link>

          {isAuthenticated ? (
            <div className="flex items-center gap-6">
              <Link to="/dashboard" className="text-gray-600 hover:text-gray-900">Dashboard</Link>
              <Link to="/search" className="text-gray-600 hover:text-gray-900">Search</Link>
              <Link to="/bookings" className="text-gray-600 hover:text-gray-900">My Bookings</Link>
              <Link to="/profile" className="text-gray-600 hover:text-gray-900">Profile</Link>
              <span className="text-sm text-gray-500">Hi, {user?.first_name}</span>
              <button onClick={handleLogout} className="text-red-600 hover:text-red-800 font-medium">
                Logout
              </button>
            </div>
          ) : (
            <div className="flex items-center gap-4">
              <Link to="/login" className="text-gray-600 hover:text-gray-900">Login</Link>
              <Link to="/register" className="bg-indigo-600 text-white px-4 py-2 rounded hover:bg-indigo-700">
                Register
              </Link>
            </div>
          )}
        </div>
      </div>
    </nav>
  )
}
```

- [ ] **Step 2: Create ProtectedRoute**

Create `frontend/src/components/ProtectedRoute.jsx`:

```jsx
import { Navigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export default function ProtectedRoute({ children }) {
  const { isAuthenticated, loading } = useAuth()

  if (loading) {
    return (
      <div className="flex justify-center items-center min-h-screen">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-indigo-600"></div>
      </div>
    )
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" replace />
  }

  return children
}
```

- [ ] **Step 3: Create Alert component**

Create `frontend/src/components/Alert.jsx`:

```jsx
export default function Alert({ message, type = 'error', onClose }) {
  const bgColor = type === 'error' ? 'bg-red-100 text-red-700' : 'bg-green-100 text-green-700'

  return (
    <div className={`${bgColor} px-4 py-3 rounded mb-4 flex justify-between items-center`}>
      <span>{message}</span>
      {onClose && (
        <button onClick={onClose} className="font-bold text-lg">&times;</button>
      )}
    </div>
  )
}
```

- [ ] **Step 4: Commit**

```bash
git add frontend/src/components/
git commit -m "feat(frontend): add Navbar, ProtectedRoute, and Alert components"
```

---

### Task 17: Frontend — Auth Pages (Login & Register)

**Files:**
- Create: `frontend/src/pages/LoginPage.jsx`
- Create: `frontend/src/pages/RegisterPage.jsx`

- [ ] **Step 1: Create LoginPage**

Create `frontend/src/pages/LoginPage.jsx`:

```jsx
import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import Alert from '../components/Alert'

export default function LoginPage() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const { login } = useAuth()
  const navigate = useNavigate()

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    try {
      await login(email, password)
      navigate('/dashboard')
    } catch (err) {
      setError(err.response?.data?.error || 'Login failed. Please try again.')
    }
  }

  return (
    <div className="min-h-[calc(100vh-4rem)] flex items-center justify-center">
      <div className="bg-white p-8 rounded-lg shadow-md w-full max-w-md">
        <h2 className="text-2xl font-bold mb-6 text-center">Login</h2>
        {error && <Alert message={error} />}
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Email</label>
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500"
              placeholder="you@example.com"
            />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Password</label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500"
              placeholder="Enter your password"
            />
          </div>
          <button
            type="submit"
            className="w-full bg-indigo-600 text-white py-2 rounded hover:bg-indigo-700 font-medium"
          >
            Login
          </button>
        </form>
        <p className="mt-4 text-center text-sm text-gray-600">
          Don't have an account?{' '}
          <Link to="/register" className="text-indigo-600 hover:underline">Register</Link>
        </p>
      </div>
    </div>
  )
}
```

- [ ] **Step 2: Create RegisterPage**

Create `frontend/src/pages/RegisterPage.jsx`:

```jsx
import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import Alert from '../components/Alert'

export default function RegisterPage() {
  const [form, setForm] = useState({ first_name: '', last_name: '', email: '', phone: '', password: '' })
  const [error, setError] = useState('')
  const { register } = useAuth()
  const navigate = useNavigate()

  const handleChange = (e) => {
    setForm({ ...form, [e.target.name]: e.target.value })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    try {
      await register(form)
      navigate('/dashboard')
    } catch (err) {
      setError(err.response?.data?.error || 'Registration failed. Please try again.')
    }
  }

  return (
    <div className="min-h-[calc(100vh-4rem)] flex items-center justify-center">
      <div className="bg-white p-8 rounded-lg shadow-md w-full max-w-md">
        <h2 className="text-2xl font-bold mb-6 text-center">Register</h2>
        {error && <Alert message={error} />}
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">First Name</label>
              <input name="first_name" value={form.first_name} onChange={handleChange} required
                className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">Last Name</label>
              <input name="last_name" value={form.last_name} onChange={handleChange} required
                className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
            </div>
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Email</label>
            <input name="email" type="email" value={form.email} onChange={handleChange} required
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500"
              placeholder="you@example.com" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Phone</label>
            <input name="phone" value={form.phone} onChange={handleChange} required
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500"
              placeholder="1234567890" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Password (min 8 chars)</label>
            <input name="password" type="password" value={form.password} onChange={handleChange} required minLength={8}
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
          </div>
          <button type="submit"
            className="w-full bg-indigo-600 text-white py-2 rounded hover:bg-indigo-700 font-medium">
            Register
          </button>
        </form>
        <p className="mt-4 text-center text-sm text-gray-600">
          Already have an account?{' '}
          <Link to="/login" className="text-indigo-600 hover:underline">Login</Link>
        </p>
      </div>
    </div>
  )
}
```

- [ ] **Step 3: Commit**

```bash
git add frontend/src/pages/LoginPage.jsx frontend/src/pages/RegisterPage.jsx
git commit -m "feat(frontend): add Login and Register pages"
```

---

### Task 18: Frontend — Dashboard & Search Pages

**Files:**
- Create: `frontend/src/pages/DashboardPage.jsx`
- Create: `frontend/src/pages/SearchPage.jsx`

- [ ] **Step 1: Create DashboardPage**

Create `frontend/src/pages/DashboardPage.jsx`:

```jsx
import { Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export default function DashboardPage() {
  const { user } = useAuth()

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold mb-2">Welcome, {user?.first_name}!</h1>
      <p className="text-gray-600 mb-8">What would you like to do today?</p>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <Link to="/search" className="block bg-white p-6 rounded-lg shadow hover:shadow-md transition">
          <h2 className="text-lg font-semibold text-indigo-600 mb-2">Search Tickets</h2>
          <p className="text-gray-600 text-sm">Find available tickets by route, date, or type.</p>
        </Link>

        <Link to="/bookings" className="block bg-white p-6 rounded-lg shadow hover:shadow-md transition">
          <h2 className="text-lg font-semibold text-indigo-600 mb-2">My Bookings</h2>
          <p className="text-gray-600 text-sm">View your booking history and manage reservations.</p>
        </Link>

        <Link to="/profile" className="block bg-white p-6 rounded-lg shadow hover:shadow-md transition">
          <h2 className="text-lg font-semibold text-indigo-600 mb-2">My Profile</h2>
          <p className="text-gray-600 text-sm">Update your personal information and password.</p>
        </Link>
      </div>
    </div>
  )
}
```

- [ ] **Step 2: Create SearchPage**

Create `frontend/src/pages/SearchPage.jsx`:

```jsx
import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { ticketService } from '../services/ticketService'
import Alert from '../components/Alert'

export default function SearchPage() {
  const [filters, setFilters] = useState({ source: '', destination: '', travel_date: '', ticket_type: '' })
  const [results, setResults] = useState([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [searched, setSearched] = useState(false)

  const handleChange = (e) => {
    setFilters({ ...filters, [e.target.name]: e.target.value })
  }

  const handleSearch = async (e) => {
    e.preventDefault()
    setLoading(true)
    setError('')
    setSearched(true)
    try {
      const params = {}
      Object.entries(filters).forEach(([key, val]) => {
        if (val) params[key] = val
      })
      const data = await ticketService.searchTickets(params)
      setResults(data)
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to search tickets.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold mb-6">Search Tickets</h1>

      <form onSubmit={handleSearch} className="bg-white p-6 rounded-lg shadow mb-6">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-4">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Source</label>
            <input name="source" value={filters.source} onChange={handleChange}
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500"
              placeholder="New York" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Destination</label>
            <input name="destination" value={filters.destination} onChange={handleChange}
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500"
              placeholder="Boston" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Travel Date</label>
            <input name="travel_date" type="date" value={filters.travel_date} onChange={handleChange}
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
          </div>
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">Ticket Type</label>
            <select name="ticket_type" value={filters.ticket_type} onChange={handleChange}
              className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500">
              <option value="">All</option>
              <option value="Economy">Economy</option>
              <option value="Business">Business</option>
            </select>
          </div>
        </div>
        <button type="submit"
          className="bg-indigo-600 text-white px-6 py-2 rounded hover:bg-indigo-700 font-medium">
          {loading ? 'Searching...' : 'Search'}
        </button>
      </form>

      {error && <Alert message={error} />}

      {searched && results.length === 0 && (
        <div className="bg-yellow-50 border border-yellow-200 rounded p-4 text-center">
          No tickets found. Try adjusting your search criteria.
        </div>
      )}

      <div className="space-y-3">
        {results.map((ticket) => (
          <div key={ticket.id} className="bg-white p-4 rounded-lg shadow flex justify-between items-center">
            <div>
              <div className="font-semibold">{ticket.source} → {ticket.destination}</div>
              <div className="text-sm text-gray-600">
                {ticket.travel_date} | {ticket.ticket_type} | {ticket.available_seats} seats left
              </div>
            </div>
            <div className="flex items-center gap-4">
              <span className="text-lg font-bold text-indigo-600">${ticket.price.toFixed(2)}</span>
              <Link to={`/book/${ticket.id}`}
                className="bg-indigo-600 text-white px-4 py-2 rounded hover:bg-indigo-700 text-sm">
                Book
              </Link>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
```

- [ ] **Step 3: Commit**

```bash
git add frontend/src/pages/DashboardPage.jsx frontend/src/pages/SearchPage.jsx
git commit -m "feat(frontend): add Dashboard and Search pages"
```

---

### Task 19: Frontend — Booking Pages

**Files:**
- Create: `frontend/src/pages/BookingPage.jsx`
- Create: `frontend/src/pages/BookingsPage.jsx`
- Create: `frontend/src/pages/BookingDetailPage.jsx`

- [ ] **Step 1: Create BookingPage (book a ticket)**

Create `frontend/src/pages/BookingPage.jsx`:

```jsx
import { useState, useEffect } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { ticketService } from '../services/ticketService'
import Alert from '../components/Alert'

export default function BookingPage() {
  const { ticketId } = useParams()
  const navigate = useNavigate()
  const [ticket, setTicket] = useState(null)
  const [seats, setSeats] = useState(1)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    ticketService.getTicketById(ticketId)
      .then(setTicket)
      .catch(() => setError('Failed to load ticket details.'))
      .finally(() => setLoading(false))
  }, [ticketId])

  const handleBook = async (e) => {
    e.preventDefault()
    setError('')
    setSuccess('')
    try {
      const booking = await ticketService.createBooking({ ticket_id: ticketId, seats_booked: seats })
      setSuccess(`Booking confirmed! Booking ID: ${booking.id}`)
      setTimeout(() => navigate('/bookings'), 2000)
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to create booking.')
    }
  }

  if (loading) return <div className="text-center py-8">Loading...</div>
  if (!ticket) return <div className="text-center py-8">Ticket not found.</div>

  return (
    <div className="max-w-lg mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold mb-6">Book Ticket</h1>
      {error && <Alert message={error} />}
      {success && <Alert message={success} type="success" />}

      <div className="bg-white p-6 rounded-lg shadow mb-6">
        <div className="text-lg font-semibold">{ticket.source} → {ticket.destination}</div>
        <div className="text-sm text-gray-600">{ticket.travel_date} | {ticket.ticket_type}</div>
        <div className="text-2xl font-bold text-indigo-600 mt-2">${ticket.price.toFixed(2)} per seat</div>
        <div className="text-sm text-gray-500">{ticket.available_seats} seats available</div>
      </div>

      <form onSubmit={handleBook} className="bg-white p-6 rounded-lg shadow">
        <div className="mb-4">
          <label className="block text-sm font-medium text-gray-700 mb-1">Number of Seats</label>
          <input type="number" min="1" max={ticket.available_seats} value={seats}
            onChange={(e) => setSeats(parseInt(e.target.value) || 1)}
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div className="text-lg font-semibold mb-4">
          Total: ${(ticket.price * seats).toFixed(2)}
        </div>
        <button type="submit"
          className="w-full bg-indigo-600 text-white py-2 rounded hover:bg-indigo-700 font-medium">
          Confirm Booking
        </button>
      </form>
    </div>
  )
}
```

- [ ] **Step 2: Create BookingsPage (list user's bookings)**

Create `frontend/src/pages/BookingsPage.jsx`:

```jsx
import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { ticketService } from '../services/ticketService'
import Alert from '../components/Alert'

export default function BookingsPage() {
  const [bookings, setBookings] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    ticketService.getBookings()
      .then(setBookings)
      .catch(() => setError('Failed to load bookings.'))
      .finally(() => setLoading(false))
  }, [])

  if (loading) return <div className="text-center py-8">Loading...</div>

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold mb-6">My Bookings</h1>
      {error && <Alert message={error} />}

      {bookings.length === 0 ? (
        <div className="bg-yellow-50 border border-yellow-200 rounded p-4 text-center">
          You have no bookings yet.{' '}
          <Link to="/search" className="text-indigo-600 hover:underline">Search tickets</Link>
        </div>
      ) : (
        <div className="space-y-3">
          {bookings.map((b) => (
            <Link key={b.id} to={`/bookings/${b.id}`}
              className="block bg-white p-4 rounded-lg shadow hover:shadow-md transition">
              <div className="flex justify-between items-center">
                <div>
                  <div className="font-semibold">Booking #{b.id}</div>
                  <div className="text-sm text-gray-600">
                    {b.seats_booked} seat(s) | {new Date(b.booking_date).toLocaleDateString()}
                  </div>
                </div>
                <span className={`px-3 py-1 rounded text-sm font-medium ${
                  b.booking_status === 'Active' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'
                }`}>
                  {b.booking_status}
                </span>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}
```

- [ ] **Step 3: Create BookingDetailPage**

Create `frontend/src/pages/BookingDetailPage.jsx`:

```jsx
import { useState, useEffect } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { ticketService } from '../services/ticketService'
import Alert from '../components/Alert'

export default function BookingDetailPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [booking, setBooking] = useState(null)
  const [error, setError] = useState('')
  const [cancelError, setCancelError] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    ticketService.getBookingById(id)
      .then(setBooking)
      .catch((err) => {
        const msg = err.response?.data?.error || 'Failed to load booking.'
        setError(msg)
      })
      .finally(() => setLoading(false))
  }, [id])

  const handleCancel = async () => {
    if (!window.confirm('Are you sure you want to cancel this booking?')) return
    setCancelError('')
    try {
      await ticketService.cancelBooking(id)
      navigate('/bookings')
    } catch (err) {
      setCancelError(err.response?.data?.error || 'Failed to cancel booking.')
    }
  }

  if (loading) return <div className="text-center py-8">Loading...</div>
  if (error) return <div className="max-w-4xl mx-auto px-4 py-8"><Alert message={error} /></div>
  if (!booking) return null

  return (
    <div className="max-w-lg mx-auto px-4 py-8">
      <Link to="/bookings" className="text-indigo-600 hover:underline mb-4 inline-block">&larr; Back to Bookings</Link>
      <h1 className="text-2xl font-bold mb-6">Booking #{booking.id}</h1>

      {cancelError && <Alert message={cancelError} />}

      <div className="bg-white p-6 rounded-lg shadow space-y-3">
        <div className="flex justify-between">
          <span className="text-gray-600">Status</span>
          <span className={`px-3 py-1 rounded text-sm font-medium ${
            booking.booking_status === 'Active' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'
          }`}>
            {booking.booking_status}
          </span>
        </div>
        <div className="flex justify-between">
          <span className="text-gray-600">Ticket ID</span>
          <span className="font-medium">{booking.ticket_id}</span>
        </div>
        <div className="flex justify-between">
          <span className="text-gray-600">Seats Booked</span>
          <span className="font-medium">{booking.seats_booked}</span>
        </div>
        <div className="flex justify-between">
          <span className="text-gray-600">Booking Date</span>
          <span className="font-medium">{new Date(booking.booking_date).toLocaleString()}</span>
        </div>
        <div className="flex justify-between">
          <span className="text-gray-600">Total Price</span>
          <span className="font-bold text-lg">${booking.total_price.toFixed(2)}</span>
        </div>
      </div>

      {booking.booking_status === 'Active' && (
        <button onClick={handleCancel}
          className="w-full mt-6 bg-red-600 text-white py-2 rounded hover:bg-red-700 font-medium">
          Cancel Booking
        </button>
      )}
    </div>
  )
}
```

- [ ] **Step 4: Commit**

```bash
git add frontend/src/pages/BookingPage.jsx frontend/src/pages/BookingsPage.jsx frontend/src/pages/BookingDetailPage.jsx
git commit -m "feat(frontend): add Booking, Bookings list, and Booking detail pages"
```

---

### Task 20: Frontend — Profile Pages

**Files:**
- Create: `frontend/src/pages/ProfilePage.jsx`
- Create: `frontend/src/pages/ChangePasswordPage.jsx`

- [ ] **Step 1: Create ProfilePage**

Create `frontend/src/pages/ProfilePage.jsx`:

```jsx
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import { userService } from '../services/userService'
import Alert from '../components/Alert'

export default function ProfilePage() {
  const { user, setUser } = useAuth()
  const [form, setForm] = useState({
    first_name: user?.first_name || '',
    last_name: user?.last_name || '',
    phone: user?.phone || '',
  })
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const handleChange = (e) => {
    setForm({ ...form, [e.target.name]: e.target.value })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSuccess('')
    try {
      const updated = await userService.updateProfile(form)
      setUser(updated)
      setSuccess('Profile updated successfully.')
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to update profile.')
    }
  }

  return (
    <div className="max-w-lg mx-auto px-4 py-8">
      <h1 className="text-2xl font-bold mb-6">My Profile</h1>
      {error && <Alert message={error} />}
      {success && <Alert message={success} type="success" />}

      <form onSubmit={handleSubmit} className="bg-white p-6 rounded-lg shadow space-y-4">
        <div className="flex justify-between items-center pb-4 border-b">
          <span className="text-gray-600">Email</span>
          <span className="font-medium">{user?.email}</span>
        </div>
        <div className="flex justify-between items-center pb-4 border-b">
          <span className="text-gray-600">User ID</span>
          <span className="font-mono text-sm text-gray-500">{user?.id}</span>
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">First Name</label>
          <input name="first_name" value={form.first_name} onChange={handleChange} required
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Last Name</label>
          <input name="last_name" value={form.last_name} onChange={handleChange} required
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Phone</label>
          <input name="phone" value={form.phone} onChange={handleChange} required
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <button type="submit"
          className="w-full bg-indigo-600 text-white py-2 rounded hover:bg-indigo-700 font-medium">
          Save Changes
        </button>
      </form>

      <div className="mt-4 text-center">
        <Link to="/profile/password" className="text-indigo-600 hover:underline text-sm">
          Change Password
        </Link>
      </div>
    </div>
  )
}
```

- [ ] **Step 2: Create ChangePasswordPage**

Create `frontend/src/pages/ChangePasswordPage.jsx`:

```jsx
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { userService } from '../services/userService'
import Alert from '../components/Alert'

export default function ChangePasswordPage() {
  const [form, setForm] = useState({ current_password: '', new_password: '', confirm_password: '' })
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const handleChange = (e) => {
    setForm({ ...form, [e.target.name]: e.target.value })
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setSuccess('')

    if (form.new_password !== form.confirm_password) {
      setError('New passwords do not match.')
      return
    }

    try {
      await userService.changePassword({
        current_password: form.current_password,
        new_password: form.new_password,
      })
      setSuccess('Password changed successfully.')
      setForm({ current_password: '', new_password: '', confirm_password: '' })
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to change password.')
    }
  }

  return (
    <div className="max-w-lg mx-auto px-4 py-8">
      <Link to="/profile" className="text-indigo-600 hover:underline mb-4 inline-block">&larr; Back to Profile</Link>
      <h1 className="text-2xl font-bold mb-6">Change Password</h1>

      <form onSubmit={handleSubmit} className="bg-white p-6 rounded-lg shadow space-y-4">
        {error && <Alert message={error} />}
        {success && <Alert message={success} type="success" />}
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Current Password</label>
          <input name="current_password" type="password" value={form.current_password} onChange={handleChange} required
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">New Password (min 8 chars)</label>
          <input name="new_password" type="password" value={form.new_password} onChange={handleChange} required minLength={8}
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">Confirm New Password</label>
          <input name="confirm_password" type="password" value={form.confirm_password} onChange={handleChange} required minLength={8}
            className="w-full px-3 py-2 border rounded focus:outline-none focus:ring-2 focus:ring-indigo-500" />
        </div>
        <button type="submit"
          className="w-full bg-indigo-600 text-white py-2 rounded hover:bg-indigo-700 font-medium">
          Change Password
        </button>
      </form>
    </div>
  )
}
```

- [ ] **Step 3: Commit**

```bash
git add frontend/src/pages/ProfilePage.jsx frontend/src/pages/ChangePasswordPage.jsx
git commit -m "feat(frontend): add Profile and Change Password pages"
```

---

### Task 21: Frontend — App.jsx Routing & Wire Up

**Files:**
- Modify: `frontend/src/App.jsx`
- Modify: `frontend/src/main.jsx`

- [ ] **Step 1: Wire up App.jsx with routing**

Replace `frontend/src/App.jsx`:

```jsx
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import Navbar from './components/Navbar'
import ProtectedRoute from './components/ProtectedRoute'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import DashboardPage from './pages/DashboardPage'
import SearchPage from './pages/SearchPage'
import BookingPage from './pages/BookingPage'
import BookingsPage from './pages/BookingsPage'
import BookingDetailPage from './pages/BookingDetailPage'
import ProfilePage from './pages/ProfilePage'
import ChangePasswordPage from './pages/ChangePasswordPage'

function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <div className="min-h-screen bg-gray-50">
          <Navbar />
          <Routes>
            <Route path="/" element={<Navigate replace to="/login" />} />
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />
            <Route path="/search" element={<SearchPage />} />
            <Route path="/dashboard" element={
              <ProtectedRoute><DashboardPage /></ProtectedRoute>
            } />
            <Route path="/book/:ticketId" element={
              <ProtectedRoute><BookingPage /></ProtectedRoute>
            } />
            <Route path="/bookings" element={
              <ProtectedRoute><BookingsPage /></ProtectedRoute>
            } />
            <Route path="/bookings/:id" element={
              <ProtectedRoute><BookingDetailPage /></ProtectedRoute>
            } />
            <Route path="/profile" element={
              <ProtectedRoute><ProfilePage /></ProtectedRoute>
            } />
            <Route path="/profile/password" element={
              <ProtectedRoute><ChangePasswordPage /></ProtectedRoute>
            } />
          </Routes>
        </div>
      </AuthProvider>
    </BrowserRouter>
  )
}

export default App
```

- [ ] **Step 2: Verify build succeeds**

```bash
cd D:/Claude/TicketBookingSystem/frontend
npm run build
```

Expected: Build succeeds.

- [ ] **Step 3: Commit**

```bash
git add frontend/src/App.jsx
git commit -m "feat(frontend): wire up all routes with auth guards"
```

---

## Phase 5: Integration & README

### Task 22: README & Final Integration Test

**Files:**
- Create: `README.md`

- [ ] **Step 1: Write README**

Create `README.md`:

```markdown
# Ticket Booking Application

A web-based ticket booking platform with a React frontend and two Go microservices.

## Architecture

```
frontend/          React + Vite + Tailwind CSS (port 5173)
user-service/      Go + Gin microservice (port 8081)
ticket-service/    Go + Gin microservice (port 8082)
```

## Prerequisites

- Go 1.21+
- Node.js 18+
- npm

## Getting Started

### 1. Start User Service

```bash
cd user-service
go mod download
go run main.go
```
Starts on http://localhost:8081

### 2. Start Ticket Service

```bash
cd ticket-service
go mod download
go run main.go
```
Starts on http://localhost:8082

### 3. Start Frontend

```bash
cd frontend
npm install
npm run dev
```
Starts on http://localhost:5173 (proxies API calls to backend services)

## Test Accounts

Seeded user accounts (password: `password123`):
- john@example.com (John Doe)
- jane@example.com (Jane Smith)

## API Endpoints

### User Service (:8081)

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | /api/users/register | No | Register |
| POST | /api/users/login | No | Login |
| GET | /api/users/profile | Yes | Get profile |
| PUT | /api/users/profile | Yes | Update profile |
| POST | /api/users/change-password | Yes | Change password |

### Ticket Service (:8082)

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | /api/tickets/search | No | Search tickets |
| GET | /api/tickets/:id | Yes | Ticket details |
| POST | /api/bookings | Yes | Create booking |
| GET | /api/bookings | Yes | List bookings |
| GET | /api/bookings/:id | Yes | Booking details |
| PUT | /api/bookings/:id/cancel | Yes | Cancel booking |
```

- [ ] **Step 2: Full integration smoke test**

```bash
# Start all 3 services in separate terminals, then:

# 1. Register new user
curl -s -X POST http://localhost:8081/api/users/register \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Test","last_name":"User","email":"test@test.com","phone":"5555555555","password":"password123"}'
# Expected: {"token":"eyJ...","user":{...,"email":"test@test.com"}}

# 2. Login
curl -s -X POST http://localhost:8081/api/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}'
# Expected: {"token":"eyJ...","user":{...,"first_name":"John"}}

# 3. Search tickets (no auth needed)
curl -s "http://localhost:8082/api/tickets/search?source=New+York"
# Expected: JSON array of tickets

# 4. Book a ticket (with JWT from step 2)
TOKEN="<paste-token-from-step-2>"
curl -s -X POST http://localhost:8082/api/bookings \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"ticket_id":"ticket-1","seats_booked":2}'
# Expected: {"id":"booking-...","booking_status":"Active",...}

# 5. List bookings
curl -s http://localhost:8082/api/bookings -H "Authorization: Bearer $TOKEN"
# Expected: JSON array with the booking from step 4

# 6. Cancel booking (use booking ID from step 4)
BOOKING_ID="<paste-booking-id-from-step-4>"
curl -s -X PUT "http://localhost:8082/api/bookings/$BOOKING_ID/cancel" \
  -H "Authorization: Bearer $TOKEN"
# Expected: {"message":"Booking cancelled successfully"}
```

- [ ] **Step 3: Commit**

```bash
git add README.md
git commit -m "docs: add README with setup instructions and API reference"
```

---

## Summary

| Phase | Tasks | Key Deliverables |
|-------|-------|-----------------|
| 1. Scaffold | Task 1 | Monorepo with 3 projects, Tailwind configured |
| 2. User Service | Tasks 2-7 | Full CRUD + JWT auth, 18 tests |
| 3. Ticket Service | Tasks 8-13 | Ticket search, booking CRUD, 20 tests |
| 4. Frontend | Tasks 14-21 | 7 pages, auth context, protected routes |
| 5. Integration | Task 22 | README + smoke test |
