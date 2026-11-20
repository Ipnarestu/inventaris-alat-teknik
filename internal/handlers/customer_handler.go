package handlers

import (
	"context"
	"net/http"
	"time"

	"alatteknik/internal/models"
	"alatteknik/internal/services"

	"github.com/gin-gonic/gin"
)

// CustomerHandler menangani endpoint HTTP untuk pengelolaan pelanggan (customer).
type CustomerHandler struct {
	service services.CustomerService
}

func NewCustomerHandler(service services.CustomerService) *CustomerHandler {
	return &CustomerHandler{service: service}
}

func (h *CustomerHandler) GetCustomers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	filter := models.MasterListFilter{
		Search:  c.Query("search"),
		Page:    parsePositiveIntQuery(c, "page", 1),
		PerPage: parsePositiveIntQuery(c, "per_page", 10),
	}

	res, err := h.service.ListCustomers(ctx, filter)
	if err != nil {
		respondDomainError(c, err, "Gagal memuat daftar pelanggan")
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *CustomerHandler) GetCustomerByID(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.GetCustomerByID(ctx, id)
	if err != nil {
		respondDomainError(c, err, "Gagal memuat detail pelanggan")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Detail pelanggan berhasil dimuat",
		"data":    item,
	})
}

func (h *CustomerHandler) CreateCustomer(c *gin.Context) {
	var req models.CustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data pelanggan tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.CreateCustomer(ctx, req)
	if err != nil {
		respondDomainError(c, err, "Gagal menyimpan pelanggan baru")
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "ok",
		"message": "Pelanggan berhasil ditambahkan",
		"data":    item,
	})
}

func (h *CustomerHandler) UpdateCustomer(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req models.CustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format data pelanggan tidak valid",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	item, err := h.service.UpdateCustomer(ctx, id, req)
	if err != nil {
		respondDomainError(c, err, "Gagal memperbarui data pelanggan")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Data pelanggan berhasil diperbarui",
		"data":    item,
	})
}

func (h *CustomerHandler) DeleteCustomer(c *gin.Context) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteCustomer(ctx, id); err != nil {
		respondDomainError(c, err, "Gagal menghapus data pelanggan")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Data pelanggan berhasil dihapus",
	})
}
