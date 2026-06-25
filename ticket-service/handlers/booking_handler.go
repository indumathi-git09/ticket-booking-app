package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/ticket-service/models"
	"github.com/ticketbooking/ticket-service/services"
)

type BookingHandler struct {
	service *services.BookingService
}

func NewBookingHandler(service *services.BookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

func (h *BookingHandler) CreateBooking(c *gin.Context) {
	userID := c.GetString("user_id")
	userEmail := c.GetString("email")
	var req models.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	booking, err := h.service.CreateBooking(userID, req.TicketID, userEmail, req.SeatsBooked)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "not enough available seats" {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, booking)
}

func (h *BookingHandler) ListBookings(c *gin.Context) {
	userID := c.GetString("user_id")
	bookings, err := h.service.GetUserBookings(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, bookings)
}

func (h *BookingHandler) GetBooking(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")

	booking, err := h.service.GetBookingByIDWithOwner(id, userID)
	if err != nil {
		status := http.StatusNotFound
		if err == services.ErrNotYourBooking {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, booking)
}

func (h *BookingHandler) CancelBooking(c *gin.Context) {
	userID := c.GetString("user_id")
	id := c.Param("id")

	err := h.service.CancelBooking(id, userID)
	if err != nil {
		status := http.StatusBadRequest
		if err == services.ErrNotYourBooking {
			status = http.StatusForbidden
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Booking cancelled successfully"})
}
