package services

import (
	"context"
	"strings"

	"alatteknik/internal/models"
	"alatteknik/internal/repository"
)

// ProductService mendefinisikan logika bisnis untuk domain katalog produk.
type ProductService interface {
	ListProducts(ctx context.Context, filter models.ProductFilter) (*models.ProductListResponse, error)
	GetProductByID(ctx context.Context, id int64) (*models.Product, error)
	CreateProduct(ctx context.Context, req models.CreateProductRequest) (*models.Product, error)
	UpdateProduct(ctx context.Context, id int64, req models.UpdateProductRequest) (*models.Product, error)
	UpdateProductStatus(ctx context.Context, id int64, isActive bool) (*models.Product, error)
	DeleteProduct(ctx context.Context, id int64) error
}

type productService struct {
	repo repository.ProductRepository
}

// NewProductService membuat instance service produk baru.
func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) ListProducts(ctx context.Context, filter models.ProductFilter) (*models.ProductListResponse, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PerPage <= 0 {
		filter.PerPage = 10
	}
	if filter.PerPage > 100 {
		filter.PerPage = 100
	}

	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := 1
	if total > 0 {
		totalPages = (total + filter.PerPage - 1) / filter.PerPage
	}

	return &models.ProductListResponse{
		Status:  "ok",
		Message: "Daftar produk berhasil dimuat",
		Meta: models.ListMeta{
			Total:       total,
			Page:        filter.Page,
			PerPage:     filter.PerPage,
			TotalPages:  totalPages,
			ModuleState: "catalog_active",
			DatabaseOK:  true,
		},
		Data: items,
	}, nil
}

func (s *productService) GetProductByID(ctx context.Context, id int64) (*models.Product, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID produk tidak valid")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *productService) CreateProduct(ctx context.Context, req models.CreateProductRequest) (*models.Product, error) {
	// ATURAN STOK WAJIB: Tolak segala upaya mengirim current_stock pada pembuatan produk
	if req.CurrentStock != nil {
		return nil, &models.DomainError{
			Kind:    models.ErrStockReadOnly,
			Message: models.ErrStockReadOnly.Error(),
		}
	}

	req.SKU = strings.ToUpper(strings.TrimSpace(req.SKU))
	req.Name = strings.TrimSpace(req.Name)
	req.Size = strings.TrimSpace(req.Size)
	req.Material = strings.TrimSpace(req.Material)
	req.TechnicalSpecs = strings.TrimSpace(req.TechnicalSpecs)
	req.Unit = strings.ToUpper(strings.TrimSpace(req.Unit))
	req.Description = strings.TrimSpace(req.Description)

	if err := validateProductFields(
		req.SKU,
		req.Name,
		req.Unit,
		req.SellingPrice,
		req.MinimumStock,
		req.CategoryID,
		req.BrandID,
	); err != nil {
		return nil, err
	}

	return s.repo.Create(ctx, req)
}

func (s *productService) UpdateProduct(ctx context.Context, id int64, req models.UpdateProductRequest) (*models.Product, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID produk tidak valid")
	}

	// ATURAN STOK WAJIB: Tolak segala upaya mengubah current_stock melalui update produk
	if req.CurrentStock != nil {
		return nil, &models.DomainError{
			Kind:    models.ErrStockReadOnly,
			Message: models.ErrStockReadOnly.Error(),
		}
	}

	req.SKU = strings.ToUpper(strings.TrimSpace(req.SKU))
	req.Name = strings.TrimSpace(req.Name)
	req.Size = strings.TrimSpace(req.Size)
	req.Material = strings.TrimSpace(req.Material)
	req.TechnicalSpecs = strings.TrimSpace(req.TechnicalSpecs)
	req.Unit = strings.ToUpper(strings.TrimSpace(req.Unit))
	req.Description = strings.TrimSpace(req.Description)

	if err := validateProductFields(
		req.SKU,
		req.Name,
		req.Unit,
		req.SellingPrice,
		req.MinimumStock,
		req.CategoryID,
		req.BrandID,
	); err != nil {
		return nil, err
	}

	return s.repo.Update(ctx, id, req)
}

func (s *productService) UpdateProductStatus(ctx context.Context, id int64, isActive bool) (*models.Product, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID produk tidak valid")
	}
	return s.repo.UpdateStatus(ctx, id, isActive)
}

func (s *productService) DeleteProduct(ctx context.Context, id int64) error {
	if id <= 0 {
		return models.NewValidationError("ID produk tidak valid")
	}
	return s.repo.Delete(ctx, id)
}

func validateProductFields(
	sku, name, unit string,
	sellingPrice int64,
	minimumStock models.Quantity,
	categoryID, brandID *int64,
) error {
	if sku == "" {
		return models.NewValidationError("SKU produk wajib diisi")
	}
	if name == "" {
		return models.NewValidationError("Nama produk wajib diisi")
	}
	if unit == "" {
		return models.NewValidationError("Satuan produk (Unit) wajib diisi")
	}
	if sellingPrice < 0 {
		return models.NewValidationError("Harga jual tidak boleh bernilai negatif")
	}
	if err := models.ValidateStockBalance(minimumStock); err != nil {
		return models.NewValidationError("Minimum stok tidak boleh bernilai negatif")
	}
	if categoryID != nil && *categoryID <= 0 {
		return models.NewForeignKeyError("ID kategori tidak valid")
	}
	if brandID != nil && *brandID <= 0 {
		return models.NewForeignKeyError("ID merek tidak valid")
	}
	return nil
}
