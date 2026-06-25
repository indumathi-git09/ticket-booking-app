package services

import (
	"testing"

	"github.com/ticketbooking/ticket-service/repository"
)

func newTestBookingService() *BookingService {
	ticketRepo := repository.NewTicketRepository()
	ticketRepo.Seed()
	bookingRepo := repository.NewBookingRepository()
	return NewBookingService(bookingRepo, ticketRepo, nil)
}

func TestCreateBooking(t *testing.T) {
	svc := newTestBookingService()
	booking, err := svc.CreateBooking("user-1", "ticket-1", "user1@example.com", 2)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if booking.BookingStatus != "Active" {
		t.Errorf("expected Active, got %s", booking.BookingStatus)
	}
	if booking.SeatsBooked != 2 {
		t.Errorf("expected 2 seats, got %d", booking.SeatsBooked)
	}
	if booking.UserID != "user-1" {
		t.Errorf("expected user-1, got %s", booking.UserID)
	}
}

func TestCreateBookingInsufficientSeats(t *testing.T) {
	svc := newTestBookingService()
	_, err := svc.CreateBooking("user-1", "ticket-1", "user1@example.com", 999)
	if err == nil {
		t.Fatal("expected error for insufficient seats")
	}
}

func TestCreateBookingNonexistentTicket(t *testing.T) {
	svc := newTestBookingService()
	_, err := svc.CreateBooking("user-1", "nonexistent", "user1@example.com", 1)
	if err == nil {
		t.Fatal("expected error for nonexistent ticket")
	}
}

func TestGetUserBookings(t *testing.T) {
	svc := newTestBookingService()
	svc.CreateBooking("user-1", "ticket-1", "user1@example.com", 1)
	svc.CreateBooking("user-2", "ticket-2", "user2@example.com", 1)
	svc.CreateBooking("user-1", "ticket-3", "user1@example.com", 2)

	bookings, err := svc.GetUserBookings("user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(bookings) != 2 {
		t.Errorf("expected 2 bookings, got %d", len(bookings))
	}
}

func TestGetBookingByID(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", "user1@example.com", 1)
	booking, err := svc.GetBookingByID(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if booking.ID != created.ID {
		t.Errorf("expected %s, got %s", created.ID, booking.ID)
	}
}

func TestGetBookingByIDWrongOwner(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", "user1@example.com", 1)
	_, err := svc.GetBookingByIDWithOwner(created.ID, "user-2")
	if err == nil {
		t.Fatal("expected error when accessing another user's booking")
	}
}

func TestCancelBooking(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", "user1@example.com", 2)
	err := svc.CancelBooking(created.ID, "user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	booking, _ := svc.GetBookingByID(created.ID)
	if booking.BookingStatus != "Cancelled" {
		t.Errorf("expected Cancelled, got %s", booking.BookingStatus)
	}
}

func TestCancelBookingWrongOwner(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", "user1@example.com", 1)
	err := svc.CancelBooking(created.ID, "user-2")
	if err == nil {
		t.Fatal("expected error when canceling another user's booking")
	}
}

func TestCancelAlreadyCancelled(t *testing.T) {
	svc := newTestBookingService()
	created, _ := svc.CreateBooking("user-1", "ticket-1", "user1@example.com", 1)
	svc.CancelBooking(created.ID, "user-1")
	err := svc.CancelBooking(created.ID, "user-1")
	if err == nil {
		t.Fatal("expected error when canceling already cancelled booking")
	}
}
