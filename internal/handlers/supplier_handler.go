package handlers

import (
	"context"
	"net/http"
	"time"

	"alatteknik/internal/models"
	"alatteknik/internal/services"

	"github.com/gin-gonic/gin"
)

// SupplierHandler menangani endpoint HTTP untuk pengelolaan pemasok (supplier).
type SupplierHandler struct {
	service services.SupplierService
}

func NewSupplierHandler(service services.SupplierService) *SupplierHandler {
	return &SupplierHandler{service: service}
}

func (h *SupplierHandler) GetSuppliers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	filter := models.MasterListFilter{
		Search:  c.Query("search"),
		Page:    parsePositiveIntQuery(c, "page", 1),
		PerPage: parsePositiveIntQuery(c, "per_page", 10),
	}

	res, err := h.service.ListSuppliers(ctx, filter)
	if err != nil {
		respondDomainError(c, err, "Gagal memuat daftar pemasok")
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *SupplierHandler) GetSupplierByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.GetSupplierByID(ctx, id)
	if err != nil {
		respondDomainError(c, err, "Gagal memuat detail pemasok")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Detail pemasok berhasil dimuat",
		"data":    item,
	})
}

func (h *SupplierHandler) CreateSupplier(c *gin.Context) {
	var req models.SupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data pemasok tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.CreateSupplier(ctx, req)
	if err != nil {
		respondDomainError(c, err, "Gagal menyimpan pemasok baru")
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "ok",
		"message": "Pemasok berhasil ditambahkan",
		"data":    item,
	})
}

func (h *SupplierHandler) UpdateSupplier(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.SupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data pemasok tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.UpdateSupplier(ctx, id, req)
	if err != nil {
		respondDomainError(c, err, "Gagal memperbarui data pemasok")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Data pemasok berhasil diperbarui",
		"data":    item,
	})
}

func (h *SupplierHandler) DeleteSupplier(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteSupplier(ctx, id); err != nil {
		respondDomainError(c, err, "Gagal menghapus data pemasok")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Data pemasok berhasil dihapus",
	})
}
