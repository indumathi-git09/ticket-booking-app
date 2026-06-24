package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/ticketbooking/ticket-service/models"
)

var (
	ErrTicketNotFound    = errors.New("ticket not found")
	ErrInsufficientSeats = errors.New("not enough available seats")
)

type TicketRepositoryInterface interface {
	FindAll() ([]models.Ticket, error)
	FindByID(id string) (*models.Ticket, error)
	Search(req models.SearchRequest) ([]models.Ticket, error)
	DecrementSeats(id string, count int) error
	IncrementSeats(id string, count int) error
	Seed()
}

type TicketRepository struct {
	db *sql.DB
}

func NewPostgresTicketRepository(db *sql.DB) *TicketRepository {
	return &TicketRepository{db: db}
}

func (r *TicketRepository) FindAll() ([]models.Ticket, error) {
	rows, err := r.db.Query("SELECT id, source, destination, travel_date, available_seats, price, ticket_type FROM tickets")
	if err != nil {
		return nil, fmt.Errorf("query tickets: %w", err)
	}
	defer rows.Close()

	var tickets []models.Ticket
	for rows.Next() {
		var t models.Ticket
		if err := rows.Scan(&t.ID, &t.Source, &t.Destination, &t.TravelDate, &t.AvailableSeats, &t.Price, &t.TicketType); err != nil {
			return nil, fmt.Errorf("scan ticket: %w", err)
		}
		tickets = append(tickets, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tickets: %w", err)
	}
	if tickets == nil {
		tickets = []models.Ticket{}
	}
	return tickets, nil
}

func (r *TicketRepository) FindByID(id string) (*models.Ticket, error) {
	var t models.Ticket
	err := r.db.QueryRow(
		"SELECT id, source, destination, travel_date, available_seats, price, ticket_type FROM tickets WHERE id = $1",
		id,
	).Scan(&t.ID, &t.Source, &t.Destination, &t.TravelDate, &t.AvailableSeats, &t.Price, &t.TicketType)
	if err == sql.ErrNoRows {
		return nil, ErrTicketNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query ticket by id: %w", err)
	}
	return &t, nil
}

func (r *TicketRepository) Search(req models.SearchRequest) ([]models.Ticket, error) {
	var conditions []string
	var args []interface{}
	argPos := 1

	base := "SELECT id, source, destination, travel_date, available_seats, price, ticket_type FROM tickets"

	if req.Source != "" {
		conditions = append(conditions, "source = $"+fmt.Sprintf("%d", argPos))
		args = append(args, req.Source)
		argPos++
	}
	if req.Destination != "" {
		conditions = append(conditions, "destination = $"+fmt.Sprintf("%d", argPos))
		args = append(args, req.Destination)
		argPos++
	}
	if req.TravelDate != "" {
		conditions = append(conditions, "travel_date = $"+fmt.Sprintf("%d", argPos))
		args = append(args, req.TravelDate)
		argPos++
	}
	if req.TicketType != "" {
		conditions = append(conditions, "ticket_type = $"+fmt.Sprintf("%d", argPos))
		args = append(args, req.TicketType)
		argPos++
	}

	query := base
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("search tickets: %w", err)
	}
	defer rows.Close()

	var tickets []models.Ticket
	for rows.Next() {
		var t models.Ticket
		if err := rows.Scan(&t.ID, &t.Source, &t.Destination, &t.TravelDate, &t.AvailableSeats, &t.Price, &t.TicketType); err != nil {
			return nil, fmt.Errorf("scan ticket: %w", err)
		}
		tickets = append(tickets, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tickets: %w", err)
	}
	if tickets == nil {
		tickets = []models.Ticket{}
	}
	return tickets, nil
}

func (r *TicketRepository) DecrementSeats(id string, count int) error {
	result, err := r.db.Exec(
		"UPDATE tickets SET available_seats = available_seats - $1 WHERE id = $2 AND available_seats >= $1",
		count, id,
	)
	if err != nil {
		return fmt.Errorf("decrement seats: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrInsufficientSeats
	}
	return nil
}

func (r *TicketRepository) IncrementSeats(id string, count int) error {
	result, err := r.db.Exec(
		"UPDATE tickets SET available_seats = available_seats + $1 WHERE id = $2",
		count, id,
	)
	if err != nil {
		return fmt.Errorf("increment seats: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrTicketNotFound
	}
	return nil
}

func (r *TicketRepository) Seed() {
	// Seed is handled by db.Seed in main.go; no-op for PostgreSQL repo
}
