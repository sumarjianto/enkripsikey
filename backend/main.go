package main

import (
	"log"
	"os"

	"github.com/enkripsikey/backend/database"
	"github.com/enkripsikey/backend/vault"
	"github.com/enkripsikey/backend/routes"
	"github.com/enkripsikey/backend/scheduler"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Try to load .env file if it exists
	_ = godotenv.Load()

	// Initialize connections
	database.Connect()
	vault.Connect()

	// Setup Gin router
	r := gin.Default()

	// Start Background Tasks
	scheduler.Start()

	// Setup API routes
	routes.SetupRoutes(r)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	log.Printf("Starting server on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
