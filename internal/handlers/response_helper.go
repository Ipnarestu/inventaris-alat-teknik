package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"alatteknik/internal/models"

	"github.com/gin-gonic/gin"
)

func respondDomainError(c *gin.Context, err error, fallbackMsg string) {
	switch {
	case errors.Is(err, models.ErrValidation), errors.Is(err, models.ErrStockReadOnly):
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
	case errors.Is(err, models.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
	case errors.Is(err, models.ErrDuplicate), errors.Is(err, models.ErrInUse):
		c.JSON(http.StatusConflict, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
	case errors.Is(err, models.ErrForeignKey):
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": err.Error(),
		})
	default:
		log.Printf("[ERROR] %s: %v", fallbackMsg, err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": fallbackMsg,
		})
	}
}

func parseIDParam(c *gin.Context, paramName string) (int64, bool) {
	raw := c.Param(paramName)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Parameter ID tidak valid",
		})
		return 0, false
	}
	return id, true
}

func parsePositiveIntQuery(c *gin.Context, key string, defaultVal int) int {
	raw := c.Query(key)
	if raw == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return defaultVal
	}
	return val
}
