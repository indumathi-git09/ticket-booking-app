package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/ticket-service/config"
	"github.com/ticketbooking/ticket-service/db"
	"github.com/ticketbooking/ticket-service/email"
	"github.com/ticketbooking/ticket-service/handlers"
	"github.com/ticketbooking/ticket-service/middleware"
	"github.com/ticketbooking/ticket-service/repository"
	"github.com/ticketbooking/ticket-service/services"
)

func main() {
	cfg := config.Load()

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()
	log.Println("Database connected successfully")

	if err := db.Schema(database); err != nil {
		log.Fatalf("Failed to create schema: %v", err)
	}

	db.Seed(database)

	ticketRepo := repository.NewPostgresTicketRepository(database)
	bookingRepo := repository.NewPostgresBookingRepository(database)

	ticketService := services.NewTicketService(ticketRepo)

	emailSender := email.NewSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom, cfg.SMTPUsername, cfg.BaseURL, cfg.ActionableOriginator)
	bookingService := services.NewBookingService(bookingRepo, ticketRepo, emailSender)

	ticketHandler := handlers.NewTicketHandler(ticketService)
	bookingHandler := handlers.NewBookingHandler(bookingService)
	actionableHandler := handlers.NewActionableHandler(bookingService, ticketRepo, cfg.ActionToken)

	r := gin.Default()

	r.GET("/api/tickets/search", ticketHandler.Search)

	// Unauthenticated — callable from Outlook Actionable Message
	actionable := r.Group("/api/v1/actionable")
	{
		actionable.POST("/cancel", actionableHandler.Cancel)
	}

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
