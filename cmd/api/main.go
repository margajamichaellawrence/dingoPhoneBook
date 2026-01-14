package main

import (
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
	"github.com/margajamichaellawrence/dingoPhoneBook/di/dic/dic"
	"github.com/margajamichaellawrence/dingoPhoneBook/internal/api"
)

func main() {
	builder, err := dic.NewBuilder()
	if err != nil {
		log.Fatalf("Error initializing Dingo builder: %v", err)
	}

	ctn := builder.Build()
	defer ctn.Delete()

	handler, err := ctn.SafeGet("contact_handler")
	if err != nil {
		log.Fatalf("Failed to get contact_handler: %v", err)
	}

	app := fiber.New()

	// Register routes
	handler.(*api.ContactHandler).RegisterRoutes(app)

	log.Println("🚀 Server running on :8080")
	if err := app.Listen(":8080"); err != nil {
		log.Fatal(err)
	}
}
