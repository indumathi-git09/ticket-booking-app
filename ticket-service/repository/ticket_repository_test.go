package repository

import (
	"testing"

	"github.com/ticketbooking/ticket-service/models"
)

func newTestTicketRepo() *InMemoryTicketRepository {
	repo := NewTicketRepository()
	repo.Seed()
	return repo
}

func TestFindAllTickets(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, err := repo.FindAll()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(tickets) == 0 {
		t.Error("expected seeded tickets")
	}
}

func TestFindByID(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, _ := repo.FindAll()
	ticket, err := repo.FindByID(tickets[0].ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if ticket.ID != tickets[0].ID {
		t.Errorf("expected %s, got %s", tickets[0].ID, ticket.ID)
	}
}

func TestFindByIDNotFound(t *testing.T) {
	repo := newTestTicketRepo()
	_, err := repo.FindByID("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent ticket")
	}
}

func TestSearchBySource(t *testing.T) {
	repo := newTestTicketRepo()
	results, _ := repo.Search(models.SearchRequest{Source: "New York"})
	if len(results) == 0 {
		t.Error("expected tickets from New York")
	}
}

func TestDecrementSeats(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, _ := repo.FindAll()
	originalSeats := tickets[0].AvailableSeats
	err := repo.DecrementSeats(tickets[0].ID, 2)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	updated, _ := repo.FindByID(tickets[0].ID)
	if updated.AvailableSeats != originalSeats-2 {
		t.Errorf("expected %d seats, got %d", originalSeats-2, updated.AvailableSeats)
	}
}

func TestDecrementSeatsInsufficient(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, _ := repo.FindAll()
	err := repo.DecrementSeats(tickets[0].ID, 999)
	if err == nil {
		t.Fatal("expected error for insufficient seats")
	}
}

func TestIncrementSeats(t *testing.T) {
	repo := newTestTicketRepo()
	tickets, _ := repo.FindAll()
	originalSeats := tickets[0].AvailableSeats
	repo.DecrementSeats(tickets[0].ID, 2)
	repo.IncrementSeats(tickets[0].ID, 1)
	updated, _ := repo.FindByID(tickets[0].ID)
	if updated.AvailableSeats != originalSeats-1 {
		t.Errorf("expected %d seats, got %d", originalSeats-1, updated.AvailableSeats)
	}
}
