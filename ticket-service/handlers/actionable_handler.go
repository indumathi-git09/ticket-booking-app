package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/ticket-service/email"
	"github.com/ticketbooking/ticket-service/repository"
	"github.com/ticketbooking/ticket-service/services"
)

// ActionableHandler handles Outlook Actionable Message callbacks.
type ActionableHandler struct {
	bookingService *services.BookingService
	ticketRepo     repository.TicketRepositoryInterface
	token          string
}

func NewActionableHandler(bookingService *services.BookingService, ticketRepo repository.TicketRepositoryInterface, token string) *ActionableHandler {
	return &ActionableHandler{
		bookingService: bookingService,
		ticketRepo:     ticketRepo,
		token:          token,
	}
}

// CancelRequest is the JSON body sent by Outlook when the Cancel button is clicked.
type CancelRequest struct {
	BookingID string `json:"bookingId"`
	UserEmail string `json:"userEmail"`
}

// Cancel handles POST /api/v1/actionable/cancel — the Outlook Actionable Message callback.
// It always returns HTTP 200 (Outlook only renders card updates on 200) and uses
// the CARD-UPDATE-IN-BODY header to replace the card in-place.
func (h *ActionableHandler) Cancel(c *gin.Context) {
	// Validate token (skip if empty for local dev)
	if h.token != "" && c.Query("token") != h.token {
		h.writeCardUpdate(c, email.BuildErrorCard("Invalid or missing authentication token."))
		return
	}

	var req CancelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.writeCardUpdate(c, email.BuildErrorCard("Invalid request. Please try again."))
		return
	}

	// Look up the booking
	booking, err := h.bookingService.GetBookingByID(req.BookingID)
	if err != nil {
		h.writeCardUpdate(c, email.BuildErrorCard("Booking not found. It may have been removed."))
		return
	}

	// Verify the requester is the booking owner
	if booking.UserID != req.UserEmail {
		h.writeCardUpdate(c, email.BuildErrorCard("You can only cancel your own bookings."))
		return
	}

	// Check if already cancelled
	if booking.BookingStatus == "Cancelled" {
		h.writeCardUpdate(c, email.BuildErrorCard("This booking is already cancelled."))
		return
	}

	// Cancel the booking
	err = h.bookingService.CancelBooking(req.BookingID, req.UserEmail)
	if err != nil {
		log.Printf("[actionable] Failed to cancel booking %s: %v", req.BookingID, err)
		h.writeCardUpdate(c, email.BuildErrorCard("Something went wrong. Please try again or visit the booking portal."))
		return
	}

	log.Printf("[actionable] Booking %s cancelled via actionable message by %s", req.BookingID, req.UserEmail)

	// Build cancelled card with ticket details
	ticket, err := h.ticketRepo.FindByID(booking.TicketID)
	if err != nil {
		// Return a simple cancelled card without ticket details
		h.writeCardUpdate(c, email.BuildCancelledCard(booking.ID, "", "", "", "", booking.SeatsBooked, booking.TotalPrice))
		return
	}

	cancelledCard := email.BuildCancelledCard(
		booking.ID,
		ticket.Source,
		ticket.Destination,
		ticket.TravelDate,
		ticket.TicketType,
		booking.SeatsBooked,
		booking.TotalPrice,
	)
	h.writeCardUpdate(c, cancelledCard)
}

// writeCardUpdate sends an Adaptive Card JSON response with the CARD-UPDATE-IN-BODY header.
// Outlook reads this header to replace the card in-place without reloading the email.
func (h *ActionableHandler) writeCardUpdate(c *gin.Context, cardJSON string) {
	c.Header("CARD-UPDATE-IN-BODY", "true")
	c.Data(http.StatusOK, "application/json", []byte(cardJSON))
}
