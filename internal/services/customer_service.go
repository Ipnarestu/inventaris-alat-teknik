package services

import (
	"context"
	"net/mail"
	"strings"

	"alatteknik/internal/models"
	"alatteknik/internal/repository"
)

// CustomerService mendefinisikan logika bisnis untuk pengelolaan pelanggan.
type CustomerService interface {
	ListCustomers(ctx context.Context, filter models.MasterListFilter) (*models.PaginatedResponse[models.Customer], error)
	GetCustomerByID(ctx context.Context, id int64) (*models.Customer, error)
	CreateCustomer(ctx context.Context, req models.CustomerRequest) (*models.Customer, error)
	UpdateCustomer(ctx context.Context, id int64, req models.CustomerRequest) (*models.Customer, error)
	DeleteCustomer(ctx context.Context, id int64) error
}

type customerService struct {
	repo repository.CustomerRepository
}

func NewCustomerService(repo repository.CustomerRepository) CustomerService {
	return &customerService{repo: repo}
}

func (s *customerService) ListCustomers(ctx context.Context, filter models.MasterListFilter) (*models.PaginatedResponse[models.Customer], error) {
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

	return &models.PaginatedResponse[models.Customer]{
		Status:  "ok",
		Message: "Daftar pelanggan berhasil dimuat",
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

func (s *customerService) GetCustomerByID(ctx context.Context, id int64) (*models.Customer, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID pelanggan tidak valid")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *customerService) CreateCustomer(ctx context.Context, req models.CustomerRequest) (*models.Customer, error) {
	normalizeCustomerRequest(&req)
	if err := validateCustomerRequest(req); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req)
}

func (s *customerService) UpdateCustomer(ctx context.Context, id int64, req models.CustomerRequest) (*models.Customer, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID pelanggan tidak valid")
	}
	normalizeCustomerRequest(&req)
	if err := validateCustomerRequest(req); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, req)
}

func (s *customerService) DeleteCustomer(ctx context.Context, id int64) error {
	if id <= 0 {
		return models.NewValidationError("ID pelanggan tidak valid")
	}
	return s.repo.Delete(ctx, id)
}

func normalizeCustomerRequest(req *models.CustomerRequest) {
	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	req.Name = strings.TrimSpace(req.Name)
	req.CompanyName = strings.TrimSpace(req.CompanyName)
	req.Address = strings.TrimSpace(req.Address)
	req.City = strings.TrimSpace(req.City)
	req.Phone = strings.TrimSpace(req.Phone)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.TaxNumber = strings.TrimSpace(req.TaxNumber)
	req.Notes = strings.TrimSpace(req.Notes)
}

func validateCustomerRequest(req models.CustomerRequest) error {
	if req.Code == "" {
		return models.NewValidationError("Kode pelanggan wajib diisi")
	}
	if req.Name == "" {
		return models.NewValidationError("Nama pelanggan wajib diisi")
	}
	if req.Email != "" {
		if _, err := mail.ParseAddress(req.Email); err != nil {
			return models.NewValidationError("Format alamat email pelanggan tidak valid")
		}
	}
	return nil
}
