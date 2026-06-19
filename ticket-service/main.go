package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/ticket-service/config"
	"github.com/ticketbooking/ticket-service/handlers"
	"github.com/ticketbooking/ticket-service/middleware"
	"github.com/ticketbooking/ticket-service/repository"
	"github.com/ticketbooking/ticket-service/services"
)

func main() {
	cfg := config.Load()

	ticketRepo := repository.NewTicketRepository()
	ticketRepo.Seed()
	bookingRepo := repository.NewBookingRepository()

	ticketService := services.NewTicketService(ticketRepo)
	bookingService := services.NewBookingService(bookingRepo, ticketRepo)

	ticketHandler := handlers.NewTicketHandler(ticketService)
	bookingHandler := handlers.NewBookingHandler(bookingService)

	r := gin.Default()

	r.GET("/api/tickets/search", ticketHandler.Search)

	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		protected.GET("/api/tickets/:id", ticketHandler.GetByID)
		protected.POST("/api/bookings", bookingHandler.CreateBooking)
		protected.GET("/api/bookings", bookingHandler.ListBookings)
		protected.GET("/api/bookings/:id", bookingHandler.GetBooking)
		protected.PUT("/api/bookings/:id/cancel", bookingHandler.CancelBooking)
	}

	log.Printf("Ticket Service starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
