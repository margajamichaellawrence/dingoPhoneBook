package repository

import (
	"context"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/margajamichaellawrence/dingoPhoneBook/internal/db/models"
)

type ContactRepository interface {
	CreateContact(ctx context.Context, name string, phone string) (*models.Contact, error)
	GetAllContacts(ctx context.Context) ([]*models.Contact, error)
}

type contactRepository struct {
	db boil.ContextExecutor
}

func NewContactRepository(db boil.ContextExecutor) ContactRepository {
	return &contactRepository{db: db}
}

func (r *contactRepository) CreateContact(ctx context.Context, name string, phone string) (*models.Contact, error) {
	contact := &models.Contact{
		Name:        name,
		PhoneNumber: phone,
	}

	err := contact.Insert(ctx, r.db, boil.Infer())
	return contact, err
}

func (r *contactRepository) GetAllContacts(ctx context.Context) ([]*models.Contact, error) {
	contacts, err := models.Contacts().All(ctx, r.db)
	return contacts, err
}
