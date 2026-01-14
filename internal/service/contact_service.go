package service

import (
	"context"

	"github.com/margajamichaellawrence/dingoPhoneBook/internal/db/models"
	"github.com/margajamichaellawrence/dingoPhoneBook/internal/repository"
)

type ContactService interface {
	CreateContact(ctx context.Context, contact models.Contact) (*models.Contact, error)
	GetAllContacts(ctx context.Context) ([]*models.Contact, error)
}

type contactService struct {
	repo repository.ContactRepository
}

func NewContactService(repo repository.ContactRepository) ContactService {
	return &contactService{repo: repo}
}

func (s *contactService) CreateContact(ctx context.Context, contact models.Contact) (*models.Contact, error) {
	// Use the repository’s method to insert contact
	newContact, err := s.repo.CreateContact(ctx, contact.Name, contact.PhoneNumber)
	if err != nil {
		return nil, err
	}
	return newContact, nil
}

func (s *contactService) GetAllContacts(ctx context.Context) ([]*models.Contact, error) {
	return s.repo.GetAllContacts(ctx)
}
