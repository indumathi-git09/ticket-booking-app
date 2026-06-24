package services

import (
	"github.com/ticketbooking/ticket-service/models"
	"github.com/ticketbooking/ticket-service/repository"
)

type TicketService struct {
	repo repository.TicketRepositoryInterface
}

func NewTicketService(repo repository.TicketRepositoryInterface) *TicketService {
	return &TicketService{repo: repo}
}

func (s *TicketService) Search(req models.SearchRequest) ([]models.Ticket, error) {
	return s.repo.Search(req)
}

func (s *TicketService) GetByID(id string) (*models.Ticket, error) {
	return s.repo.FindByID(id)
}
