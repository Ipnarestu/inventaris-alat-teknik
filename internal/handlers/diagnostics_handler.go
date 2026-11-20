package handlers

import (
	"alatteknik/internal/services"
	"context"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"time"
)

type DiagnosticsHandler struct{ service *services.DiagnosticsService }

func NewDiagnosticsHandler(service *services.DiagnosticsService) *DiagnosticsHandler {
	return &DiagnosticsHandler{service: service}
}
func (h *DiagnosticsHandler) Get(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	d, err := h.service.Inspect(ctx)
	if err != nil {
		log.Printf("[ERROR] Diagnostik database: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unknown", "message": "Pemeriksaan database gagal"})
		return
	}
	status := "healthy"
	if d.SQLite.ForeignKeys != 1 {
		status = "warning"
	}
	if d.Integrity != "ok" || d.ForeignKeyViolations > 0 {
		status = "error"
	}
	c.JSON(http.StatusOK, gin.H{"status": status, "timestamp": time.Now().Format(time.RFC3339), "data": d})
}
