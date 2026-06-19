package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ticketbooking/ticket-service/models"
)

var (
	ErrBookingNotFound   = errors.New("booking not found")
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
