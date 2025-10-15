package container

import (
	"banking-system/internal/handlers"
	"banking-system/internal/services"

	"github.com/gin-gonic/gin"
)

// Container holds all application dependencies
type Container struct {
	BankingService services.BankingServiceInterface
	AccountHandler *handlers.AccountHandler
	HealthHandler  *handlers.HealthHandler
}

// NewContainer creates a new dependency injection container
func NewContainer(bankingService services.BankingServiceInterface) *Container {
	return &Container{
		BankingService: bankingService,
		AccountHandler: handlers.NewAccountHandler(bankingService),
		HealthHandler:  handlers.NewHealthHandler(),
	}
}

// SetupRoutes configures all routes using the container
func (c *Container) SetupRoutes(r *gin.Engine) {
	handlers.SetupRoutes(r, c.BankingService)
}

// NewTestContainer creates a container for testing with mock dependencies
func NewTestContainer(mockService services.BankingServiceInterface) *Container {
	return &Container{
		BankingService: mockService,
		AccountHandler: handlers.NewAccountHandler(mockService),
		HealthHandler:  handlers.NewHealthHandler(),
	}
}

