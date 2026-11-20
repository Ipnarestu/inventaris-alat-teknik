package services

import (
	"context"
	"strings"

	"alatteknik/internal/models"
	"alatteknik/internal/repository"
)

// CategoryService mendefinisikan logika bisnis untuk domain kategori produk.
type CategoryService interface {
	ListCategories(ctx context.Context, search string) ([]models.Category, error)
	GetCategoryByID(ctx context.Context, id int64) (*models.Category, error)
	CreateCategory(ctx context.Context, req models.CategoryRequest) (*models.Category, error)
	UpdateCategory(ctx context.Context, id int64, req models.CategoryRequest) (*models.Category, error)
	DeleteCategory(ctx context.Context, id int64) error
}

type categoryService struct {
	repo repository.CategoryRepository
}

func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{repo: repo}
}

func (s *categoryService) ListCategories(ctx context.Context, search string) ([]models.Category, error) {
	return s.repo.List(ctx, search)
}

func (s *categoryService) GetCategoryByID(ctx context.Context, id int64) (*models.Category, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID kategori tidak valid")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *categoryService) CreateCategory(ctx context.Context, req models.CategoryRequest) (*models.Category, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	if req.Name == "" {
		return nil, models.NewValidationError("Nama kategori wajib diisi")
	}
	return s.repo.Create(ctx, req)
}

func (s *categoryService) UpdateCategory(ctx context.Context, id int64, req models.CategoryRequest) (*models.Category, error) {
	if id <= 0 {
		return nil, models.NewValidationError("ID kategori tidak valid")
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	if req.Name == "" {
		return nil, models.NewValidationError("Nama kategori wajib diisi")
	}
	return s.repo.Update(ctx, id, req)
}

func (s *categoryService) DeleteCategory(ctx context.Context, id int64) error {
	if id <= 0 {
		return models.NewValidationError("ID kategori tidak valid")
	}
	return s.repo.Delete(ctx, id)
}
