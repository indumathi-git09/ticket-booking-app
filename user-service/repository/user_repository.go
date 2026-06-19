package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ticketbooking/user-service/models"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
)

type UserRepository struct {
	mu    sync.RWMutex
	users []models.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{users: []models.User{}}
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
