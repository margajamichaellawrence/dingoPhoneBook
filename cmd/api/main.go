package main

import (
	"log"

	"phonebook/di/dic/dic"
	"phonebook/internal/api"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v2"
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
