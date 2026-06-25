package services

import (
	"errors"
	"log"

	"github.com/ticketbooking/ticket-service/email"
	"github.com/ticketbooking/ticket-service/models"
	"github.com/ticketbooking/ticket-service/repository"
)

var (
	ErrNotYourBooking = errors.New("you can only access your own bookings")
)

type BookingService struct {
	bookingRepo repository.BookingRepositoryInterface
	ticketRepo  repository.TicketRepositoryInterface
	emailSender *email.Sender
}

func NewBookingService(bookingRepo repository.BookingRepositoryInterface, ticketRepo repository.TicketRepositoryInterface, emailSender *email.Sender) *BookingService {
	return &BookingService{
		bookingRepo: bookingRepo,
		ticketRepo:  ticketRepo,
		emailSender: emailSender,
	}
}

func (s *BookingService) CreateBooking(userID, ticketID, userEmail string, seatsBooked int) (*models.Booking, error) {
	ticket, err := s.ticketRepo.FindByID(ticketID)
	if err != nil {
		return nil, err
	}

	if err := s.ticketRepo.DecrementSeats(ticketID, seatsBooked); err != nil {
		return nil, err
	}

	totalPrice := float64(seatsBooked) * ticket.Price
	booking := &models.Booking{
		UserID:      userID,
		TicketID:    ticketID,
		SeatsBooked: seatsBooked,
		TotalPrice:  totalPrice,
	}

	if err := s.bookingRepo.Create(booking); err != nil {
		s.ticketRepo.IncrementSeats(ticketID, seatsBooked)
		return nil, err
	}

	// Send confirmation email (fire and forget — log error, don't fail booking)
	if s.emailSender != nil && userEmail != "" {
		go func() {
			err := s.emailSender.SendBookingConfirmation(
				userEmail,
				booking.ID,
				ticket.Source,
				ticket.Destination,
				ticket.TravelDate,
				ticket.TicketType,
				booking.SeatsBooked,
				booking.TotalPrice,
			)
			if err != nil {
				log.Printf("Failed to send booking confirmation email: %v", err)
			}
		}()
	}

	return booking, nil
}

func (s *BookingService) GetUserBookings(userID string) ([]models.Booking, error) {
	return s.bookingRepo.FindByUserID(userID)
}

func (s *BookingService) GetBookingByID(id string) (*models.Booking, error) {
	return s.bookingRepo.FindByID(id)
}

func (s *BookingService) GetBookingByIDWithOwner(id, userID string) (*models.Booking, error) {
	booking, err := s.bookingRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if booking.UserID != userID {
		return nil, ErrNotYourBooking
	}
	return booking, nil
}

func (s *BookingService) CancelBooking(id, userID string) error {
	booking, err := s.bookingRepo.FindByID(id)
	if err != nil {
		return err
	}
	if booking.UserID != userID {
		return ErrNotYourBooking
	}
	if err := s.bookingRepo.Cancel(id); err != nil {
		return err
	}
	s.ticketRepo.IncrementSeats(booking.TicketID, booking.SeatsBooked)
	return nil
}
