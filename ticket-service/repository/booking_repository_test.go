package repository

import (
	"testing"

	"github.com/ticketbooking/ticket-service/models"
)

func newTestBookingRepo() *InMemoryBookingRepository {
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

func TestFindBookingByID(t *testing.T) {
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
