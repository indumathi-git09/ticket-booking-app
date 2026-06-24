package repository

import (
	"sync"
	"time"

	"github.com/ticketbooking/user-service/models"
)

// InMemoryUserRepository is a thread-safe in-memory implementation
// of UserRepositoryInterface for testing and development use.
type InMemoryUserRepository struct {
	mu    sync.RWMutex
	users map[string]*models.User // keyed by ID
}

// NewUserRepository creates an in-memory UserRepository.
// This is the no-arg constructor used by tests and main.go
// before the PostgreSQL migration is fully wired up.
func NewUserRepository() *InMemoryUserRepository {
	repo := &InMemoryUserRepository{
		users: make(map[string]*models.User),
	}
	repo.Seed()
	return repo
}

func (r *InMemoryUserRepository) Seed() {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	r.users = map[string]*models.User{
		"user-1": {
			ID: "user-1", FirstName: "John", LastName: "Doe",
			Email: "john@example.com", Phone: "5551234567",
			PasswordHash: "$2a$04$QwPVRb3rN4a.eQAFmapa1en7LWhyYLcqtbCcE66Xtgw1kSU8DTe1C",
			CreatedAt: now, UpdatedAt: now,
		},
		"user-2": {
			ID: "user-2", FirstName: "Jane", LastName: "Smith",
			Email: "jane@example.com", Phone: "5559876543",
			PasswordHash: "$2a$04$QwPVRb3rN4a.eQAFmapa1en7LWhyYLcqtbCcE66Xtgw1kSU8DTe1C",
			CreatedAt: now, UpdatedAt: now,
		},
	}
}

func (r *InMemoryUserRepository) FindByEmail(email string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, ErrUserNotFound
}

func (r *InMemoryUserRepository) FindByID(id string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (r *InMemoryUserRepository) FindAll() ([]models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]models.User, 0, len(r.users))
	for _, u := range r.users {
		result = append(result, *u)
	}
	return result, nil
}

func (r *InMemoryUserRepository) Create(user *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.Email == user.Email {
			return ErrEmailAlreadyExists
		}
	}
	if user.ID == "" {
		user.ID = "user-new-" + time.Now().Format("150405")
	}
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	r.users[user.ID] = user
	return nil
}

func (r *InMemoryUserRepository) Update(user *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.users[user.ID]
	if !ok {
		return ErrUserNotFound
	}
	existing.FirstName = user.FirstName
	existing.LastName = user.LastName
	existing.Email = user.Email
	existing.Phone = user.Phone
	existing.UpdatedAt = time.Now()
	return nil
}

func (r *InMemoryUserRepository) UpdatePassword(userID, newHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.users[userID]
	if !ok {
		return ErrUserNotFound
	}
	existing.PasswordHash = newHash
	existing.UpdatedAt = time.Now()
	return nil
}
