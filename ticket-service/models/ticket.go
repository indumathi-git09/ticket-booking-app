package models

type Ticket struct {
	ID             string  `json:"id"`
	Source         string  `json:"source"`
	Destination    string  `json:"destination"`
	TravelDate     string  `json:"travel_date"`
	AvailableSeats int     `json:"available_seats"`
	Price          float64 `json:"price"`
	TicketType     string  `json:"ticket_type"`
}

type SearchRequest struct {
	Source      string `form:"source"`
	Destination string `form:"destination"`
	TravelDate  string `form:"travel_date"`
	TicketType  string `form:"ticket_type"`
}
