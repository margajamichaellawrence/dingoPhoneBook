package api

import (
	"context"
	"github.com/gofiber/fiber/v2"
	"github.com/margajamichaellawrence/dingoPhoneBook/internal/db/models"
	"github.com/margajamichaellawrence/dingoPhoneBook/internal/service"
)

type ContactHandler struct {
	service service.ContactService
}

func NewContactHandler(service service.ContactService) *ContactHandler {
	return &ContactHandler{service: service}
}

func (h *ContactHandler) RegisterRoutes(app *fiber.App) {
	app.Post("/contact", h.CreateContact)
	app.Get("/contacts", h.GetAllContacts)
}

func (h *ContactHandler) CreateContact(c *fiber.Ctx) error {
	var body struct {
		Name  string `json:"name" binding:"required"`
		Phone string `json:"phone" binding:"required"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	contact := models.Contact{
		Name:        body.Name,
		PhoneNumber: body.Phone,
	}

	newContact, err := h.service.CreateContact(context.Background(), contact)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(newContact)
}

func (h *ContactHandler) GetAllContacts(c *fiber.Ctx) error {
	contacts, err := h.service.GetAllContacts(context.Background())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(contacts)
}
