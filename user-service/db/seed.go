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
