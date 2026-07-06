package config

import "os"

type Config struct {
	Port                 string
	JWTSecret            string
	DatabaseURL          string
	SMTPHost             string
	SMTPPort             string
	SMTPUsername         string
	SMTPPassword         string
	SMTPFrom             string
	BaseURL              string // Public URL for actionable message callbacks (e.g., https://ticket.example.com)
	ActionToken          string // Secret token for actionable message callback auth
	ActionableOriginator string // Microsoft developer dashboard GUID for actionable messages
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:root@localhost:5432/ticketbooking_tickets?sslmode=disable"
	}
	smtpHost := os.Getenv("SMTP_HOST")
	if smtpHost == "" {
		smtpHost = "smtp.office365.com"
	}
	smtpPort := os.Getenv("SMTP_PORT")
	if smtpPort == "" {
		smtpPort = "587"
	}
	smtpUsername := os.Getenv("SMTP_USERNAME")
	if smtpUsername == "" {
		smtpUsername = "indumathi@neelitech.com"
	}
	smtpPassword := os.Getenv("SMTP_PASSWORD")
	if smtpPassword == "" {
		smtpPassword = "L@kchintu1"
	}
	smtpFrom := os.Getenv("SMTP_FROM")
	if smtpFrom == "" {
		smtpFrom = "indumathi@neelitech.com"
	}
	return &Config{
		Port:                 port,
		JWTSecret:            secret,
		DatabaseURL:          dbURL,
		SMTPHost:             smtpHost,
		SMTPPort:             smtpPort,
		SMTPUsername:         smtpUsername,
		SMTPPassword:         smtpPassword,
		SMTPFrom:             smtpFrom,
		BaseURL:              os.Getenv("BASE_URL"),
		ActionToken:          os.Getenv("ACTION_TOKEN"),
		ActionableOriginator: os.Getenv("ACTIONABLE_ORIGINATOR"),
	}
}
