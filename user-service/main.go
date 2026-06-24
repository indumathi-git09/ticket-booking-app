package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ticketbooking/user-service/config"
	"github.com/ticketbooking/user-service/db"
	"github.com/ticketbooking/user-service/handlers"
	"github.com/ticketbooking/user-service/middleware"
	"github.com/ticketbooking/user-service/repository"
	"github.com/ticketbooking/user-service/services"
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

	userRepo := repository.NewPostgresUserRepository(database)
	userService := services.NewUserService(userRepo, cfg.JWTSecret)
	userHandler := handlers.NewUserHandler(userService)

	r := gin.Default()

	r.POST("/api/users/register", userHandler.Register)
	r.POST("/api/users/login", userHandler.Login)

	auth := r.Group("/api/users")
	auth.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		auth.GET("/profile", userHandler.GetProfile)
		auth.PUT("/profile", userHandler.UpdateProfile)
		auth.POST("/change-password", userHandler.ChangePassword)
	}

	log.Printf("User Service starting on port %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
