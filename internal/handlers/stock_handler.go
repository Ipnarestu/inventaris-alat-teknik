package handlers

import (
	"context"
	"net/http"
	"time"

	"alatteknik/internal/models"
	"alatteknik/internal/services"

	"github.com/gin-gonic/gin"
)

type StockHandler struct{ service *services.StockService }

func NewStockHandler(service *services.StockService) *StockHandler {
	return &StockHandler{service: service}
}

func (h *StockHandler) Add(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var request struct {
		Quantity  models.Quantity `json:"quantity"`
		RequestID string          `json:"request_id"`
		Serials   []string        `json:"serial_numbers"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		respondDomainError(c, models.NewValidationError("Kuantitas tidak valid. Gunakan maksimal 3 angka desimal."), "Gagal membaca permintaan")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	movement, err := h.service.Add(ctx, id, request.Quantity, request.RequestID, request.Serials)
	if err != nil {
		respondDomainError(c, err, "Gagal menambahkan stok")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Stok berhasil ditambahkan", "data": movement})
}
