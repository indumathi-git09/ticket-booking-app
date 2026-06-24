package repository

import (
	"testing"

	"github.com/ticketbooking/user-service/models"
)

func newTestRepo() UserRepositoryInterface {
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
