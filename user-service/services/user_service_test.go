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
