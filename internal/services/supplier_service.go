package services

import (
	"context"
	"net/mail"
	"strings"

	"alatteknik/internal/models"
	"alatteknik/internal/repository"
)

// SupplierService mendefinisikan logika bisnis untuk pengelolaan pemasok.
type SupplierService interface {
	ListSuppliers(ctx context.Context, filter models.MasterListFilter) (*models.PaginatedResponse[models.Supplier], error)
	GetSupplierByID(ctx context.Context, id int64) (*models.Supplier, error)
	CreateSupplier(ctx context.Context, req models.SupplierRequest) (*models.Supplier, error)
	UpdateSupplier(ctx context.Context, id int64, req models.SupplierRequest) (*models.Supplier, error)
	DeleteSupplier(ctx context.Context, id int64) error
}

type supplierService struct {
	repo repository.SupplierRepository
}

func NewSupplierService(repo repository.SupplierRepository) SupplierService {
	return &supplierService{repo: repo}
}

func (s *supplierService) ListSuppliers(ctx context.Context, filter models.MasterListFilter) (*models.PaginatedResponse[models.Supplier], error) {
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

	return &models.PaginatedResponse[models.Supplier]{
		Status:  "ok",
		Message: "Daftar pemasok berhasil dimuat",
		Meta: models.ListMeta{
			Total:       total,
			Page:        filter.Page,
			PerPage:     filter.PerPage,
			TotalPages:  totalPages,
			ModuleState: "active",
			DatabaseOK:  true,
		},
		Data: items,
	}, nil
}

func (s *supplierService) GetSupplierByID(ctx context.Context, id int64) (*models.Supplier, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID pemasok tidak valid")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *supplierService) CreateSupplier(ctx context.Context, req models.SupplierRequest) (*models.Supplier, error) {
	normalizeSupplierRequest(&req)
	if err := validateSupplierRequest(req); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req)
}

func (s *supplierService) UpdateSupplier(ctx context.Context, id int64, req models.SupplierRequest) (*models.Supplier, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID pemasok tidak valid")
	}
	normalizeSupplierRequest(&req)
	if err := validateSupplierRequest(req); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, req)
}

func (s *supplierService) DeleteSupplier(ctx context.Context, id int64) error {
	if id <= 0 {
		return models.NewValidationError("ID pemasok tidak valid")
	}
	return s.repo.Delete(ctx, id)
}

func normalizeSupplierRequest(req *models.SupplierRequest) {
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	req.Name = strings.TrimSpace(req.Name)
	req.CompanyName = strings.TrimSpace(req.CompanyName)
	req.Address = strings.TrimSpace(req.Address)
	req.City = strings.TrimSpace(req.City)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Notes = strings.TrimSpace(req.Notes)
}

func validateSupplierRequest(req models.SupplierRequest) error {
	if req.Code == "" {
		return models.NewValidationError("Kode pemasok wajib diisi")
	}
	if req.Name == "" {
		return models.NewValidationError("Nama pemasok wajib diisi")
	}
	if req.Email != "" {
		if _, err := mail.ParseAddress(req.Email); err != nil {
			return models.NewValidationError("Format alamat email pemasok tidak valid")
		}
	}
	return nil
}
