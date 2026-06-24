package repository

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ticketbooking/ticket-service/models"
)

type InMemoryTicketRepository struct {
	mu      sync.RWMutex
	tickets []models.Ticket
}

func NewTicketRepository() *InMemoryTicketRepository {
	return &InMemoryTicketRepository{tickets: []models.Ticket{}}
}

func (r *InMemoryTicketRepository) Seed() {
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

func (r *InMemoryTicketRepository) FindAll() ([]models.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]models.Ticket, len(r.tickets))
	copy(result, r.tickets)
	return result, nil
}

func (r *InMemoryTicketRepository) FindByID(id string) (*models.Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for i := range r.tickets {
		if r.tickets[i].ID == id {
			return &r.tickets[i], nil
		}
	}
	return nil, ErrTicketNotFound
}

func (r *InMemoryTicketRepository) Search(req models.SearchRequest) ([]models.Ticket, error) {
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

func (r *InMemoryTicketRepository) DecrementSeats(id string, count int) error {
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

func (r *InMemoryTicketRepository) IncrementSeats(id string, count int) error {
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

type InMemoryBookingRepository struct {
	mu       sync.RWMutex
	bookings []models.Booking
}

func NewBookingRepository() *InMemoryBookingRepository {
	return &InMemoryBookingRepository{bookings: []models.Booking{}}
}

func (r *InMemoryBookingRepository) Seed() {
	// No-op for in-memory booking repo
}

func (r *InMemoryBookingRepository) Create(booking *models.Booking) error {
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

func (r *InMemoryBookingRepository) FindByID(id string) (*models.Booking, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for i := range r.bookings {
		if r.bookings[i].ID == id {
			return &r.bookings[i], nil
		}
	}
	return nil, ErrBookingNotFound
}

func (r *InMemoryBookingRepository) FindByUserID(userID string) ([]models.Booking, error) {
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

func (r *InMemoryBookingRepository) Cancel(id string) error {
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
