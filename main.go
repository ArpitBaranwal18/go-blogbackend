package main

import (
	"log"
	"os"

	"github.com/ArpitBaranwal18/blogbackend/database"
	"github.com/ArpitBaranwal18/blogbackend/routes"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Load env first
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Connect to database
	database.Connect()

	// Get PORT
	port := os.Getenv("PORT")

	// Create Fiber app
	app := fiber.New()

	// Setup routes
	routes.Setup(app)

	// Start server
	log.Println("Server is running on port", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}
