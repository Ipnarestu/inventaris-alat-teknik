package models

// Konstanta Role Pengguna
const (
	RoleAdmin  = "admin"
	RoleGudang = "gudang"
	RoleSales  = "sales"
)

// Konstanta Status Nomor Seri Produk
const (
	SerialStatusAvailable = "AVAILABLE"
	SerialStatusReserved  = "RESERVED"
	SerialStatusSold      = "SOLD"
	SerialStatusReturned  = "RETURNED"
	SerialStatusDamaged   = "DAMAGED"
)

// Konstanta Jenis Transaksi
const (
	TransactionTypeIn  = "IN"
	TransactionTypeOut = "OUT"
)

// Konstanta Status Transaksi
const (
	TransactionStatusDraft     = "DRAFT"
	TransactionStatusCompleted = "COMPLETED"
	TransactionStatusCancelled = "CANCELLED"
)

// Konstanta Jenis Pergerakan Stok (Movement Type)
const (
	MovementTypeIn         = "IN"
	MovementTypeOut        = "OUT"
	MovementTypeAdjustment = "ADJUSTMENT"
	MovementTypeReturn     = "RETURN"
)

// User merepresentasikan entitas tabel users.
type User struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
	IsActive     bool   `json:"is_active"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// Category merepresentasikan entitas tabel categories beserta jumlah produk terkait.
type Category struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	ProductCount int    `json:"product_count"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// CategoryRequest merepresentasikan payload tambah/ubah kategori.
type CategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Brand merepresentasikan entitas tabel brands beserta jumlah produk terkait.
type Brand struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	ProductCount int    `json:"product_count"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// BrandRequest merepresentasikan payload tambah/ubah merek.
type BrandRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ProductSerialNumber merepresentasikan entitas tabel product_serial_numbers.
// SerialNumber wajib unik secara global di seluruh tabel.
type ProductSerialNumber struct {
	ID                int64  `json:"id"`
	ProductID         int64  `json:"product_id"`
	SerialNumber      string `json:"serial_number"`
	Status            string `json:"status"`
	TransactionItemID *int64 `json:"transaction_item_id,omitempty"`
	Notes             string `json:"notes"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

// Customer merepresentasikan entitas tabel customers.
type Customer struct {
	ID               int64  `json:"id"`
	Code             string `json:"code"`
	Name             string `json:"name"`
	CompanyName      string `json:"company_name"`
	Address          string `json:"address"`
	City             string `json:"city"`
	Phone            string `json:"phone"`
	Email            string `json:"email"`
	TaxNumber        string `json:"tax_number"`
	Notes            string `json:"notes"`
	TransactionCount int    `json:"transaction_count"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// CustomerRequest merepresentasikan payload tambah/ubah pelanggan.
type CustomerRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	CompanyName string `json:"company_name"`
	Address     string `json:"address"`
	City        string `json:"city"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	TaxNumber   string `json:"tax_number"`
	Notes       string `json:"notes"`
}

// Supplier merepresentasikan entitas tabel suppliers.
type Supplier struct {
	ID               int64  `json:"id"`
	Code             string `json:"code"`
	Name             string `json:"name"`
	CompanyName      string `json:"company_name"`
	Address          string `json:"address"`
	City             string `json:"city"`
	Phone            string `json:"phone"`
	Email            string `json:"email"`
	Notes            string `json:"notes"`
	TransactionCount int    `json:"transaction_count"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// SupplierRequest merepresentasikan payload tambah/ubah pemasok.
type SupplierRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	CompanyName string `json:"company_name"`
	Address     string `json:"address"`
	City        string `json:"city"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Notes       string `json:"notes"`
}

// MasterListFilter menyimpan filter pencarian dan paginasi untuk master data.
type MasterListFilter struct {
	Search  string
	Page    int
	PerPage int
}

// PaginatedResponse adalah struktur respons daftar terpaginasi yang konsisten.
type PaginatedResponse[T any] struct {
	Status  string   `json:"status"`
	Message string   `json:"message"`
	Meta    ListMeta `json:"meta"`
	Data    []T      `json:"data"`
}

// Transaction merepresentasikan entitas tabel transactions.
type Transaction struct {
	ID                int64             `json:"id"`
	TransactionNumber string            `json:"transaction_number"`
	TransactionType   string            `json:"transaction_type"`
	TransactionDate   string            `json:"transaction_date"`
	Status            string            `json:"status"`
	CustomerID        *int64            `json:"customer_id,omitempty"`
	SupplierID        *int64            `json:"supplier_id,omitempty"`
	ReferenceNumber   string            `json:"reference_number"`
	Notes             string            `json:"notes"`
	CreatedBy         int64             `json:"created_by"`
	CompletedAt       *string           `json:"completed_at,omitempty"`
	CreatedAt         string            `json:"created_at"`
	UpdatedAt         string            `json:"updated_at"`
	Items             []TransactionItem `json:"items,omitempty"`
}

// TransactionItem merepresentasikan entitas tabel transaction_items beserta snapshot produk.
// Quantity menggunakan fixed-point integer (skala 1.000).
type TransactionItem struct {
	ID            int64    `json:"id"`
	TransactionID int64    `json:"transaction_id"`
	ProductID     int64    `json:"product_id"`
	ProductSKU    string   `json:"product_sku"`
	ProductName   string   `json:"product_name"`
	ProductSize   string   `json:"product_size"`
	ProductBrand  string   `json:"product_brand"`
	Quantity      Quantity `json:"quantity"`
	Unit          string   `json:"unit"`
	UnitPrice     int64    `json:"unit_price"`
	Subtotal      int64    `json:"subtotal"`
	Notes         string   `json:"notes"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
}

// StockLog merepresentasikan entitas tabel stock_logs (immutable audit log).
// Quantity, StockBefore, dan StockAfter menggunakan fixed-point integer (skala 1.000).
type StockLog struct {
	ID                int64    `json:"id"`
	ProductID         int64    `json:"product_id"`
	TransactionID     *int64   `json:"transaction_id,omitempty"`
	TransactionItemID *int64   `json:"transaction_item_id,omitempty"`
	MovementType      string   `json:"movement_type"`
	Quantity          Quantity `json:"quantity"`
	StockBefore       Quantity `json:"stock_before"`
	StockAfter        Quantity `json:"stock_after"`
	Notes             string   `json:"notes"`
	CreatedBy         int64    `json:"created_by"`
	CreatedAt         string   `json:"created_at"`
}
