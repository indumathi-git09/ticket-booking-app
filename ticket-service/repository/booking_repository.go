package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ticketbooking/ticket-service/models"
)

var (
	ErrBookingNotFound   = errors.New("booking not found")
	ErrAlreadyCancelled = errors.New("booking already cancelled")
)

type BookingRepositoryInterface interface {
	Create(booking *models.Booking) error
	FindByID(id string) (*models.Booking, error)
	FindByUserID(userID string) ([]models.Booking, error)
	Cancel(id string) error
	Seed()
}

type BookingRepository struct {
	db *sql.DB
}

func NewPostgresBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(booking *models.Booking) error {
	if booking.ID == "" {
		booking.ID = "booking-" + uuid.New().String()[:8]
	}
	booking.BookingDate = time.Now()
	booking.BookingStatus = "Active"

	err := r.db.QueryRow(
		`INSERT INTO bookings (id, user_id, ticket_id, seats_booked, booking_status, booking_date, total_price)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, booking_date, booking_status`,
		booking.ID, booking.UserID, booking.TicketID, booking.SeatsBooked, booking.BookingStatus, booking.BookingDate, booking.TotalPrice,
	).Scan(&booking.ID, &booking.BookingDate, &booking.BookingStatus)

	if err != nil {
		return fmt.Errorf("create booking: %w", err)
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
		return nil, fmt.Errorf("query booking by id: %w", err)
	}
	return &b, nil
}

func (r *BookingRepository) FindByUserID(userID string) ([]models.Booking, error) {
	rows, err := r.db.Query(
		"SELECT id, user_id, ticket_id, seats_booked, booking_status, booking_date, total_price FROM bookings WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("query bookings by user: %w", err)
	}
	defer rows.Close()

	var bookings []models.Booking
	for rows.Next() {
		var b models.Booking
		if err := rows.Scan(&b.ID, &b.UserID, &b.TicketID, &b.SeatsBooked, &b.BookingStatus, &b.BookingDate, &b.TotalPrice); err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bookings: %w", err)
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
		return fmt.Errorf("cancel booking: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrAlreadyCancelled
	}
	return nil
}

func (r *BookingRepository) Seed() {
	// Seed is handled by db.Seed in main.go; no-op for PostgreSQL repo
}
