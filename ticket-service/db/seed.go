package db

import "database/sql"

func seedTickets(db *sql.DB) {
	tickets := []struct {
		ID             string
		Source         string
		Destination    string
		TravelDate     string
		AvailableSeats int
		Price          float64
		TicketType     string
	}{
		{"ticket-1", "New York", "Boston", "2026-07-15", 50, 89.99, "Economy"},
		{"ticket-2", "New York", "Washington DC", "2026-07-16", 30, 59.99, "Economy"},
		{"ticket-3", "New York", "Boston", "2026-07-17", 10, 129.99, "Business"},
		{"ticket-4", "Boston", "New York", "2026-07-15", 45, 89.99, "Economy"},
		{"ticket-5", "Chicago", "Detroit", "2026-07-18", 25, 49.99, "Economy"},
		{"ticket-6", "Los Angeles", "San Francisco", "2026-07-20", 60, 39.99, "Economy"},
		{"ticket-7", "Los Angeles", "San Francisco", "2026-07-20", 15, 99.99, "Business"},
		{"ticket-8", "New York", "Chicago", "2026-07-22", 40, 109.99, "Economy"},
	}

	for _, t := range tickets {
		_, _ = db.Exec(`
			INSERT INTO tickets (id, source, destination, travel_date, available_seats, price, ticket_type)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (id) DO NOTHING`,
			t.ID, t.Source, t.Destination, t.TravelDate, t.AvailableSeats, t.Price, t.TicketType,
		)
	}
}
