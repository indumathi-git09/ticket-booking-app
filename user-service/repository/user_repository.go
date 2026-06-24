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

// UserRepositoryInterface defines the contract for user data access.
type UserRepositoryInterface interface {
	FindByEmail(email string) (*models.User, error)
	FindByID(id string) (*models.User, error)
	FindAll() ([]models.User, error)
	Create(user *models.User) error
	Update(user *models.User) error
	UpdatePassword(userID, newHash string) error
	Seed()
}

type UserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *UserRepository {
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
