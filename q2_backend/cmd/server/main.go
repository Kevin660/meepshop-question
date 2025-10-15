package main

import (
	"log"

	"banking-system/internal/config"
	"banking-system/internal/handlers"
	"banking-system/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	// Initialize services
	bankingService := services.NewBankingService()

	// Initialize router
	r := gin.Default()

	// Setup routes
	handlers.SetupRoutes(r, bankingService)

	// Start server
	serverAddr := cfg.Server.Host + ":" + cfg.Server.Port
	log.Printf("Banking API server starting on %s", serverAddr)
	log.Fatal(r.Run(serverAddr))
}
