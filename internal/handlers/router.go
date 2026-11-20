package handlers

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"strings"

	"alatteknik/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RouterDeps mengelompokkan seluruh handler yang didaftarkan pada router HTTP.
// Kebijakan Role Akses (disiapkan untuk integrasi middleware autentikasi):
// - GET /api/products, /api/categories, /api/brands, /api/customers, /api/suppliers -> admin, gudang, sales
// - POST/PUT/PATCH/DELETE Master Data -> admin, gudang (customer juga diizinkan untuk sales)
type RouterDeps struct {
	StockHandler       *StockHandler
	DashboardHandler   *DashboardHandler
	DiagnosticsHandler *DiagnosticsHandler
	HealthHandler      *HealthHandler
	ProductHandler     *ProductHandler
	CategoryHandler    *CategoryHandler
	BrandHandler       *BrandHandler
	CustomerHandler    *CustomerHandler
	SupplierHandler    *SupplierHandler
	FrontendFS         fs.FS
	AllowedOrigins     []string
}

// NewRouterWithDeps menginisialisasi engine Gin beserta seluruh route Master Data API dan SPA handler.
func NewRouterWithDeps(deps RouterDeps) *gin.Engine {
	router := gin.New()
	_ = router.SetTrustedProxies(nil)
	router.Use(
		gin.Logger(),
		gin.Recovery(),
		middleware.SecurityHeaders(),
		middleware.CORS(deps.AllowedOrigins),
	)

	api := router.Group("/api")
	if deps.StockHandler != nil {
		api.POST("/products/:id/stock-additions", deps.StockHandler.Add)
	}
	if deps.DashboardHandler != nil {
		deps.DashboardHandler.Register(api.Group("/dashboard"))
	}
	if deps.DiagnosticsHandler != nil {
		api.GET("/diagnostics/database", deps.DiagnosticsHandler.Get)
	}
	{
		if deps.HealthHandler != nil {
			api.GET("/health", deps.HealthHandler.GetHealth)
		}

		if deps.ProductHandler != nil {
			api.GET("/products", deps.ProductHandler.GetProducts)
			api.GET("/products/:id", deps.ProductHandler.GetProductByID)
			if photos := deps.ProductHandler.photos; photos != nil {
				api.GET("/products/:id/photo", photos.Get)
				api.PUT("/products/:id/photo", photos.Put)
			}
			api.POST("/products", deps.ProductHandler.CreateProduct)
			api.PUT("/products/:id", deps.ProductHandler.UpdateProduct)
			api.PATCH("/products/:id/status", deps.ProductHandler.UpdateProductStatus)
			api.DELETE("/products/:id", deps.ProductHandler.DeleteProduct)
		}

		if deps.CategoryHandler != nil {
			api.GET("/categories", deps.CategoryHandler.GetCategories)
			api.GET("/categories/:id", deps.CategoryHandler.GetCategoryByID)
			api.POST("/categories", deps.CategoryHandler.CreateCategory)
			api.PUT("/categories/:id", deps.CategoryHandler.UpdateCategory)
			api.DELETE("/categories/:id", deps.CategoryHandler.DeleteCategory)
		}

		if deps.BrandHandler != nil {
			api.GET("/brands", deps.BrandHandler.GetBrands)
			api.GET("/brands/:id", deps.BrandHandler.GetBrandByID)
			api.POST("/brands", deps.BrandHandler.CreateBrand)
			api.PUT("/brands/:id", deps.BrandHandler.UpdateBrand)
			api.DELETE("/brands/:id", deps.BrandHandler.DeleteBrand)
		}

		if deps.CustomerHandler != nil {
			api.GET("/customers", deps.CustomerHandler.GetCustomers)
			api.GET("/customers/:id", deps.CustomerHandler.GetCustomerByID)
			api.POST("/customers", deps.CustomerHandler.CreateCustomer)
			api.PUT("/customers/:id", deps.CustomerHandler.UpdateCustomer)
			api.DELETE("/customers/:id", deps.CustomerHandler.DeleteCustomer)
		}

		if deps.SupplierHandler != nil {
			api.GET("/suppliers", deps.SupplierHandler.GetSuppliers)
			api.GET("/suppliers/:id", deps.SupplierHandler.GetSupplierByID)
			api.POST("/suppliers", deps.SupplierHandler.CreateSupplier)
			api.PUT("/suppliers/:id", deps.SupplierHandler.UpdateSupplier)
			api.DELETE("/suppliers/:id", deps.SupplierHandler.DeleteSupplier)
		}
	}

	router.NoRoute(func(c *gin.Context) {
		reqPath := c.Request.URL.Path

		// Endpoint /api yang tidak dikenal wajib mengembalikan JSON 404
		if reqPath == "/api" || strings.HasPrefix(reqPath, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{
				"status":  "error",
				"message": "Endpoint API tidak ditemukan",
				"path":    reqPath,
			})
			return
		}

		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.JSON(http.StatusMethodNotAllowed, gin.H{
				"status":  "error",
				"message": "Metode HTTP tidak diizinkan",
			})
			return
		}

		// Proteksi terhadap percobaan path traversal
		if strings.Contains(reqPath, "..") || strings.Contains(reqPath, "\\") {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Path URL tidak valid",
			})
			return
		}

		cleanPath := strings.TrimPrefix(path.Clean(reqPath), "/")
		if cleanPath == "" || cleanPath == "." {
			serveIndexHTML(c, deps.FrontendFS)
			return
		}

		// Validasi ekstra sesuai standar io/fs sebelum membuka file embedded
		if fs.ValidPath(cleanPath) {
			file, err := deps.FrontendFS.Open(cleanPath)
			if err == nil {
				defer file.Close()
				stat, statErr := file.Stat()
				if statErr == nil && !stat.IsDir() {
					serveEmbeddedFile(c, cleanPath, stat, file)
					return
				}
			}
		}

		// Jika request meminta file di dalam folder assets/ yang tidak tersedia, kembalikan 404
		if strings.HasPrefix(cleanPath, "assets/") {
			c.Status(http.StatusNotFound)
			return
		}

		// SPA Fallback untuk React Router
		serveIndexHTML(c, deps.FrontendFS)
	})

	return router
}

// NewRouter dipertahankan untuk kompatibilitas mundur pengujian fondasi.
func NewRouter(
	healthHandler *HealthHandler,
	productHandler *ProductHandler,
	frontendFS fs.FS,
	allowedOrigins []string,
) *gin.Engine {
	return NewRouterWithDeps(RouterDeps{
		HealthHandler:  healthHandler,
		ProductHandler: productHandler,
		FrontendFS:     frontendFS,
		AllowedOrigins: allowedOrigins,
	})
}

func serveEmbeddedFile(c *gin.Context, filePath string, stat fs.FileInfo, file fs.File) {
	ext := filepath.Ext(filePath)
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		switch ext {
		case ".js", ".mjs":
			contentType = "application/javascript; charset=utf-8"
		case ".css":
			contentType = "text/css; charset=utf-8"
		case ".svg":
			contentType = "image/svg+xml"
		case ".json":
			contentType = "application/json; charset=utf-8"
		default:
			contentType = "application/octet-stream"
		}
	}

	if strings.HasPrefix(filePath, "assets/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	}

	if rs, ok := file.(io.ReadSeeker); ok {
		http.ServeContent(c.Writer, c.Request, stat.Name(), stat.ModTime(), rs)
		return
	}

	data, err := io.ReadAll(file)
	if err != nil {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Data(http.StatusOK, contentType, data)
}

func serveIndexHTML(c *gin.Context, frontendFS fs.FS) {
	data, err := fs.ReadFile(frontendFS, "index.html")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "File index.html frontend tidak ditemukan",
		})
		return
	}

	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}
