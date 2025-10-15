package handlers

import (
	"banking-system/internal/middleware"
	"banking-system/internal/services"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all routes for the application
func SetupRoutes(r *gin.Engine, bankingService services.BankingServiceInterface) {
	// Middleware
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	// Initialize handlers
	accountHandler := NewAccountHandler(bankingService)
	healthHandler := NewHealthHandler()

	// Health check endpoint
	r.GET("/health", healthHandler.Health)

	// API routes
	api := r.Group("/api/v1")
	{
		// Account management
		api.POST("/accounts", accountHandler.CreateAccount)
		api.GET("/accounts", accountHandler.GetAllAccounts)
		api.GET("/accounts/:id", accountHandler.GetAccount)

		// Account operations
		api.POST("/accounts/:id/deposit", accountHandler.Deposit)
		api.POST("/accounts/:id/withdraw", accountHandler.Withdraw)
		api.POST("/accounts/:id/transfer", accountHandler.Transfer)

		// Transaction history
		api.GET("/accounts/:id/transactions", accountHandler.GetTransactions)
	}
}
