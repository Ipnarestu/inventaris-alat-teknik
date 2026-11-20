package handlers

import (
	"context"
	"log"
	"net/http"
	"time"

	"alatteknik/internal/services"

	"github.com/gin-gonic/gin"
)

// HealthHandler menangani request terkait status kesehatan aplikasi.
type HealthHandler struct {
	service services.HealthService
}

// NewHealthHandler membuat instance HealthHandler.
func NewHealthHandler(service services.HealthService) *HealthHandler {
	return &HealthHandler{service: service}
}

// GetHealth menangani GET /api/health.
func (h *HealthHandler) GetHealth(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	res, err := h.service.CheckHealth(ctx)
	if err != nil {
		log.Printf("[ERROR] Pemeriksaan kesehatan database gagal: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "error",
			"message": "Database tidak dapat dijangkau pada saat ini",
			"data":    res,
		})
		return
	}

	c.JSON(http.StatusOK, res)
}
