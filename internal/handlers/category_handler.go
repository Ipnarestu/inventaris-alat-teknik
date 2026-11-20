package handlers

import (
	"context"
	"net/http"
	"time"

	"alatteknik/internal/models"
	"alatteknik/internal/services"

	"github.com/gin-gonic/gin"
)

// CategoryHandler menangani endpoint HTTP untuk kategori produk.
type CategoryHandler struct {
	service services.CategoryService
}

func NewCategoryHandler(service services.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

func (h *CategoryHandler) GetCategories(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	items, err := h.service.ListCategories(ctx, c.Query("search"))
	if err != nil {
		respondDomainError(c, err, "Gagal memuat daftar kategori")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Daftar kategori berhasil dimuat",
		"data":    items,
	})
}

func (h *CategoryHandler) GetCategoryByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.GetCategoryByID(ctx, id)
	if err != nil {
		respondDomainError(c, err, "Gagal memuat detail kategori")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Detail kategori berhasil dimuat",
		"data":    item,
	})
}

func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req models.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data kategori tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.CreateCategory(ctx, req)
	if err != nil {
		respondDomainError(c, err, "Gagal menyimpan kategori baru")
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "ok",
		"message": "Kategori berhasil ditambahkan",
		"data":    item,
	})
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data kategori tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.UpdateCategory(ctx, id, req)
	if err != nil {
		respondDomainError(c, err, "Gagal memperbarui kategori")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Kategori berhasil diperbarui",
		"data":    item,
	})
}

func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteCategory(ctx, id); err != nil {
		respondDomainError(c, err, "Gagal menghapus kategori")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Kategori berhasil dihapus",
	})
}
