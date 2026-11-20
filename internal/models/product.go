package models

import "encoding/json"

// Product merepresentasikan entitas tabel products pada master inventaris alat teknik.
// CurrentStock dan MinimumStock menggunakan Quantity (fixed-point integer skala 1.000).
type Product struct {
	ID             int64    `json:"id"`
	SKU            string   `json:"sku"`
	Name           string   `json:"name"`
	CategoryID     *int64   `json:"category_id"`
	CategoryName   string   `json:"category_name"`
	BrandID        *int64   `json:"brand_id"`
	BrandName      string   `json:"brand_name"`
	Size           string   `json:"size"`
	Material       string   `json:"material"`
	TechnicalSpecs string   `json:"technical_specs"`
	Unit           string   `json:"unit"`
	CurrentStock   Quantity `json:"current_stock"`
	MinimumStock   Quantity `json:"minimum_stock"`
	SellingPrice   int64    `json:"selling_price"`
	IsSerialized   bool     `json:"is_serialized"`
	Description    string   `json:"description"`
	IsActive       bool     `json:"is_active"`
	IsLowStock     bool     `json:"is_low_stock"`
	CreatedAt      string   `json:"created_at"`
	UpdatedAt      string   `json:"updated_at"`
}

// ProductFilter menyimpan parameter pencarian, filter, pengurutan, dan paginasi katalog produk.
type ProductFilter struct {
	Search     string
	CategoryID *int64
	BrandID    *int64
	Status     string // "active", "inactive", "all"
	LowStock   bool
	SortBy     string // "sku", "name", "current_stock", "selling_price", "created_at", "updated_at"
	SortDir    string // "asc", "desc"
	Page       int
	PerPage    int
}

// CreateProductRequest merepresentasikan payload pembuatan produk baru.
// Field CurrentStock ditangkap sebagai RawMessage untuk menolak segala upaya manipulasi stok langsung.
type CreateProductRequest struct {
	SKU            string           `json:"sku"`
	Name           string           `json:"name"`
	CategoryID     *int64           `json:"category_id"`
	BrandID        *int64           `json:"brand_id"`
	Size           string           `json:"size"`
	Material       string           `json:"material"`
	TechnicalSpecs string           `json:"technical_specs"`
	Unit           string           `json:"unit"`
	MinimumStock   Quantity         `json:"minimum_stock"`
	SellingPrice   int64            `json:"selling_price"`
	IsSerialized   bool             `json:"is_serialized"`
	Description    string           `json:"description"`
	IsActive       *bool            `json:"is_active"`
	CurrentStock   *json.RawMessage `json:"current_stock,omitempty"`
}

// UpdateProductRequest merepresentasikan payload perubahan master produk.
// Field CurrentStock ditangkap sebagai RawMessage untuk menolak segala upaya manipulasi stok langsung.
type UpdateProductRequest struct {
	SKU            string           `json:"sku"`
	Name           string           `json:"name"`
	CategoryID     *int64           `json:"category_id"`
	BrandID        *int64           `json:"brand_id"`
	Size           string           `json:"size"`
	Material       string           `json:"material"`
	TechnicalSpecs string           `json:"technical_specs"`
	Unit           string           `json:"unit"`
	MinimumStock   Quantity         `json:"minimum_stock"`
	SellingPrice   int64            `json:"selling_price"`
	IsSerialized   bool             `json:"is_serialized"`
	Description    string           `json:"description"`
	IsActive       *bool            `json:"is_active"`
	CurrentStock   *json.RawMessage `json:"current_stock,omitempty"`
}

// UpdateProductStatusRequest merepresentasikan payload pengaktifan/penonaktifan produk.
type UpdateProductStatusRequest struct {
	IsActive *bool `json:"is_active"`
}

// ProductListResponse merepresentasikan respons terstruktur untuk daftar produk.
type ProductListResponse struct {
	Status  string    `json:"status"`
	Message string    `json:"message"`
	Meta    ListMeta  `json:"meta"`
	Data    []Product `json:"data"`
}

// ListMeta menyimpan metadata paginasi daftar dan kesiapan modul.
type ListMeta struct {
	Total       int    `json:"total"`
	Page        int    `json:"page"`
	PerPage     int    `json:"per_page"`
	TotalPages  int    `json:"total_pages"`
	ModuleState string `json:"module_state"`
	DatabaseOK  bool   `json:"database_ok"`
}
