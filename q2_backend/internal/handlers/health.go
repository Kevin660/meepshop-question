package handlers

import (
	"banking-system/pkg/response"
	"github.com/gin-gonic/gin"
)

// HealthHandler handles health check requests
type HealthHandler struct{}

// NewHealthHandler creates a new health handler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health handles health check
func (h *HealthHandler) Health(c *gin.Context) {
	response.Success(c, gin.H{"status": "healthy"})
}
