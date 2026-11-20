package handlers

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"alatteknik/internal/services"

	"github.com/gin-gonic/gin"
)

const maxProductPhotoSize = 1 << 20

type ProductPhotoHandler struct {
	products  services.ProductService
	directory string
	mu        sync.Mutex
}

func NewProductPhotoHandler(products services.ProductService, dbPath string) *ProductPhotoHandler {
	return &ProductPhotoHandler{products: products, directory: dbPath + ".product-photos"}
}

func (h *ProductPhotoHandler) photoPath(c *gin.Context) (string, bool) {
	id, ok := parseIDParam(c, "id")
	if !ok {
		return "", false
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if _, err := h.products.GetProductByID(ctx, id); err != nil {
		respondDomainError(c, err, "Gagal memuat produk untuk foto")
		return "", false
	}
	return filepath.Join(h.directory, fmt.Sprintf("%d", id)), true
}

func (h *ProductPhotoHandler) Get(c *gin.Context) {
	path, ok := h.photoPath(c)
	if !ok {
		return
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Foto produk belum tersedia"})
		return
	}
	if err != nil {
		respondDomainError(c, err, "Gagal membaca foto produk")
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, http.DetectContentType(data), data)
}

func (h *ProductPhotoHandler) Put(c *gin.Context) {
	data, err := io.ReadAll(io.LimitReader(c.Request.Body, maxProductPhotoSize+1))
	if err != nil || len(data) > maxProductPhotoSize {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"status": "error", "message": "Foto harus berukuran maksimal 1 MB"})
		return
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") ||
		config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Gunakan foto JPG atau PNG dengan dimensi maksimal 4096 ? 4096 piksel"})
		return
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "File foto tidak dapat dibaca"})
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	path, ok := h.photoPath(c)
	if !ok {
		return
	}
	if err := h.save(path, data); err != nil {
		respondDomainError(c, err, "Gagal menyimpan foto produk")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Foto produk berhasil disimpan"})
}

func (h *ProductPhotoHandler) save(path string, data []byte) error {
	if err := os.MkdirAll(h.directory, 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(h.directory, ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

func (h *ProductPhotoHandler) remove(id int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	path := filepath.Join(h.directory, fmt.Sprintf("%d", id))
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		log.Printf("Gagal menghapus foto produk %d: %v", id, err)
	}
}
