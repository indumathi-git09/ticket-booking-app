package models

import "time"

type Booking struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	TicketID      string    `json:"ticket_id"`
	SeatsBooked   int       `json:"seats_booked"`
	BookingStatus string    `json:"booking_status"`
	BookingDate   time.Time `json:"booking_date"`
	TotalPrice    float64   `json:"total_price"`
}

type CreateBookingRequest struct {
	TicketID    string `json:"ticket_id" binding:"required"`
	SeatsBooked int    `json:"seats_booked" binding:"required,min=1"`
}
