package services

import (
	"alatteknik/internal/repository"
	"context"
)

type DiagnosticsService struct {
	repo *repository.DiagnosticsRepository
}

func NewDiagnosticsService(repo *repository.DiagnosticsRepository) *DiagnosticsService {
	return &DiagnosticsService{repo: repo}
}
func (s *DiagnosticsService) Inspect(ctx context.Context) (*repository.Diagnostics, error) {
	return s.repo.Inspect(ctx)
}
