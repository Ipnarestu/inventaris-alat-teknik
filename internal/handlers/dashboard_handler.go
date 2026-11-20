package handlers

import (
	"context"
	"net/http"
	"time"

	"alatteknik/internal/services"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct{ service *services.DashboardService }

func NewDashboardHandler(service *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{service: service}
}

func (h *DashboardHandler) Register(group *gin.RouterGroup) {
	for _, resource := range []string{"summary", "revenue", "movement", "inventory", "top-products", "stock", "transactions"} {
		group.GET("/"+resource, func(c *gin.Context) {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
			defer cancel()
			data, err := h.service.Read(ctx, resource, services.DashboardFilters{
				From: c.Query("from"), To: c.Query("to"), Group: c.Query("group"),
				Unit: c.Query("unit"), Page: c.Query("page"), Stock: c.Query("status"),
			})
			if err != nil {
				respondDomainError(c, err, "Gagal memuat data dashboard")
				return
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok", "data": data, "updated_at": time.Now().UTC().Format(time.RFC3339)})
		})
	}
}
