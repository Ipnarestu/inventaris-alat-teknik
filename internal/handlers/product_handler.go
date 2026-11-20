package handlers

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"alatteknik/internal/models"
	"alatteknik/internal/services"

	"github.com/gin-gonic/gin"
)

// ProductHandler menangani endpoint HTTP untuk domain katalog produk alat teknik.
type ProductHandler struct {
	service services.ProductService
	photos  *ProductPhotoHandler
}

// NewProductHandler membuat instance ProductHandler.
func NewProductHandler(service services.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

// WithPhotos configures optional photo storage alongside the active database.
func (h *ProductHandler) WithPhotos(dbPath string) *ProductHandler {
	h.photos = NewProductPhotoHandler(h.service, dbPath)
	return h
}

// GetProducts menangani GET /api/products dengan pencarian, filter, sorting, dan paginasi.
func (h *ProductHandler) GetProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var catID *int64
	if rawCat := strings.TrimSpace(c.Query("category_id")); rawCat != "" {
		if parsed, err := strconv.ParseInt(rawCat, 10, 64); err == nil && parsed > 0 {
			catID = &parsed
		}
	}

	var brandID *int64
	if rawBrand := strings.TrimSpace(c.Query("brand_id")); rawBrand != "" {
		if parsed, err := strconv.ParseInt(rawBrand, 10, 64); err == nil && parsed > 0 {
			brandID = &parsed
		}
	}

	lowStock := false
	if rawLow := strings.ToLower(strings.TrimSpace(c.Query("low_stock"))); rawLow == "true" || rawLow == "1" {
		lowStock = true
	}

	filter := models.ProductFilter{
		Search:     c.Query("search"),
		CategoryID: catID,
		BrandID:    brandID,
		Status:     c.Query("status"),
		LowStock:   lowStock,
		SortBy:     c.Query("sort_by"),
		SortDir:    c.Query("sort_dir"),
		Page:       parsePositiveIntQuery(c, "page", 1),
		PerPage:    parsePositiveIntQuery(c, "per_page", 10),
	}

	res, err := h.service.ListProducts(ctx, filter)
	if err != nil {
		respondDomainError(c, err, "Terjadi kesalahan internal saat memuat daftar produk")
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetProductByID menangani GET /api/products/:id.
func (h *ProductHandler) GetProductByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	product, err := h.service.GetProductByID(ctx, id)
	if err != nil {
		respondDomainError(c, err, "Gagal memuat detail produk")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Detail produk berhasil dimuat",
		"data":    product,
	})
}

// CreateProduct menangani POST /api/products.
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req models.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data produk tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	product, err := h.service.CreateProduct(ctx, req)
	if err != nil {
		respondDomainError(c, err, "Gagal menyimpan produk baru")
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "ok",
		"message": "Produk baru berhasil ditambahkan",
		"data":    product,
	})
}

// UpdateProduct menangani PUT /api/products/:id.
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data pembaruan produk tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	product, err := h.service.UpdateProduct(ctx, id, req)
	if err != nil {
		respondDomainError(c, err, "Gagal memperbarui data produk")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Data produk berhasil diperbarui",
		"data":    product,
	})
}

// UpdateProductStatus menangani PATCH /api/products/:id/status.
func (h *ProductHandler) UpdateProductStatus(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.UpdateProductStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.IsActive == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Field is_active wajib dikirim sebagai boolean",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	product, err := h.service.UpdateProductStatus(ctx, id, *req.IsActive)
	if err != nil {
		respondDomainError(c, err, "Gagal mengubah status aktif produk")
		return
	}

	msg := "Produk berhasil dinonaktifkan"
	if product.IsActive {
		msg = "Produk berhasil diaktifkan kembali"
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": msg,
		"data":    product,
	})
}

// DeleteProduct menangani DELETE /api/products/:id.
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteProduct(ctx, id); err != nil {
		respondDomainError(c, err, "Gagal menghapus produk")
		return
	}

	if h.photos != nil {
		h.photos.remove(id)
	}
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Produk berhasil dihapus",
	})
}
