package services

import (
	"context"
	"database/sql"
	"time"

	"alatteknik/internal/database"
)

// HealthResponse merepresentasikan informasi kesehatan sistem dan database.
type HealthResponse struct {
	Status      string                 `json:"status"`
	Service     string                 `json:"service"`
	Environment string                 `json:"environment"`
	Timestamp   string                 `json:"timestamp"`
	Database    string                 `json:"database"`
	SQLite      *database.PragmaStatus `json:"sqlite,omitempty"`
}

// HealthService mendefinisikan layanan pemeriksaan kesehatan sistem.
type HealthService interface {
	CheckHealth(ctx context.Context) (*HealthResponse, error)
}

type healthService struct {
	db  *sql.DB
	env string
}

// NewHealthService membuat instance HealthService baru.
func NewHealthService(db *sql.DB, env string) HealthService {
	return &healthService{
		db:  db,
		env: env,
	}
}

// CheckHealth memeriksa status server dan konfigurasi aktif SQLite.
func (s *healthService) CheckHealth(ctx context.Context) (*HealthResponse, error) {
	pragmaStatus, err := database.CheckStatus(ctx, s.db)
	if err != nil {
		return &HealthResponse{
			Status:      "degraded",
			Service:     "inventory-teknik-api",
			Environment: s.env,
			Timestamp:   time.Now().Format(time.RFC3339),
			Database:    "disconnected",
		}, err
	}

	return &HealthResponse{
		Status:      "ok",
		Service:     "inventory-teknik-api",
		Environment: s.env,
		Timestamp:   time.Now().Format(time.RFC3339),
		Database:    "connected",
		SQLite:      pragmaStatus,
	}, nil
}
