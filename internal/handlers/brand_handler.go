package handlers

import (
	"context"
	"net/http"
	"time"

	"alatteknik/internal/models"
	"alatteknik/internal/services"

	"github.com/gin-gonic/gin"
)

// BrandHandler menangani endpoint HTTP untuk merek produk.
type BrandHandler struct {
	service services.BrandService
}

func NewBrandHandler(service services.BrandService) *BrandHandler {
	return &BrandHandler{service: service}
}

func (h *BrandHandler) GetBrands(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	items, err := h.service.ListBrands(ctx, c.Query("search"))
	if err != nil {
		respondDomainError(c, err, "Gagal memuat daftar merek")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Daftar merek berhasil dimuat",
		"data":    items,
	})
}

func (h *BrandHandler) GetBrandByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.GetBrandByID(ctx, id)
	if err != nil {
		respondDomainError(c, err, "Gagal memuat detail merek")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Detail merek berhasil dimuat",
		"data":    item,
	})
}

func (h *BrandHandler) CreateBrand(c *gin.Context) {
	var req models.BrandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data merek tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.CreateBrand(ctx, req)
	if err != nil {
		respondDomainError(c, err, "Gagal menyimpan merek baru")
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "ok",
		"message": "Merek berhasil ditambahkan",
		"data":    item,
	})
}

func (h *BrandHandler) UpdateBrand(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.BrandRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data merek tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.UpdateBrand(ctx, id, req)
	if err != nil {
		respondDomainError(c, err, "Gagal memperbarui merek")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Merek berhasil diperbarui",
		"data":    item,
	})
}

func (h *BrandHandler) DeleteBrand(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteBrand(ctx, id); err != nil {
		respondDomainError(c, err, "Gagal menghapus merek")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Merek berhasil dihapus",
	})
}
