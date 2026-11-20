package services

import (
	"context"
	"strings"

	"alatteknik/internal/models"
	"alatteknik/internal/repository"
)

// BrandService mendefinisikan logika bisnis untuk domain merek produk.
type BrandService interface {
	ListBrands(ctx context.Context, search string) ([]models.Brand, error)
	GetBrandByID(ctx context.Context, id int64) (*models.Brand, error)
	CreateBrand(ctx context.Context, req models.BrandRequest) (*models.Brand, error)
	UpdateBrand(ctx context.Context, id int64, req models.BrandRequest) (*models.Brand, error)
	DeleteBrand(ctx context.Context, id int64) error
}

type brandService struct {
	repo repository.BrandRepository
}

func NewBrandService(repo repository.BrandRepository) BrandService {
	return &brandService{repo: repo}
}

func (s *brandService) ListBrands(ctx context.Context, search string) ([]models.Brand, error) {
	return s.repo.List(ctx, search)
}

func (s *brandService) GetBrandByID(ctx context.Context, id int64) (*models.Brand, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID merek tidak valid")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *brandService) CreateBrand(ctx context.Context, req models.BrandRequest) (*models.Brand, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	if req.Name == "" {
		return nil, models.NewValidationError("Nama merek wajib diisi")
	}
	return s.repo.Create(ctx, req)
}

func (s *brandService) UpdateBrand(ctx context.Context, id int64, req models.BrandRequest) (*models.Brand, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID merek tidak valid")
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	if req.Name == "" {
		return nil, models.NewValidationError("Nama merek wajib diisi")
	}
	return s.repo.Update(ctx, id, req)
}

func (s *brandService) DeleteBrand(ctx context.Context, id int64) error {
	if id <= 0 {
		return models.NewValidationError("ID merek tidak valid")
	}
	return s.repo.Delete(ctx, id)
}
