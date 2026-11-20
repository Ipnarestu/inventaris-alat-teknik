package services

import (
	"context"
	"strconv"
	"strings"
	"time"

	"alatteknik/internal/models"
	"alatteknik/internal/repository"
)

type DashboardService struct {
	repo *repository.DashboardRepository
}

func NewDashboardService(repo *repository.DashboardRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

type DashboardFilters struct {
	From, To, Group, Unit, Page, Stock string
}

func dashboardPeriod(from, to string) (repository.DashboardPeriod, error) {
	start, startErr := time.Parse(time.DateOnly, from)
	end, endErr := time.Parse(time.DateOnly, to)
	if startErr != nil || endErr != nil || start.Year() < 1 || end.Before(start) || end.Year() >= 9999 {
		return repository.DashboardPeriod{}, models.NewValidationError("Rentang tanggal tidak valid. Gunakan YYYY-MM-DD dan pastikan tanggal akhir tidak mendahului tanggal awal.")
	}
	return repository.DashboardPeriod{From: start.Format(time.DateOnly), Until: end.AddDate(0, 0, 1).Format(time.DateOnly)}, nil
}

func (s *DashboardService) Read(ctx context.Context, resource string, f DashboardFilters) (any, error) {
	page := 1
	if f.Page != "" {
		parsed, err := strconv.ParseInt(f.Page, 10, 32)
		if err != nil || parsed < 1 || parsed > 1000000 {
			return nil, models.NewValidationError("Nomor halaman tidak valid")
		}
		page = int(parsed)
	}

	switch resource {
	case "inventory":
		return s.repo.Inventory(ctx)
	case "stock":
		if f.Stock != "low" && f.Stock != "empty" {
			return nil, models.NewValidationError("Jenis stok harus low atau empty")
		}
		return s.repo.Stock(ctx, f.Stock == "empty", page)
	}

	period, err := dashboardPeriod(f.From, f.To)
	if err != nil {
		return nil, err
	}
	group := f.Group
	switch group {
	case "":
		group = "day"
	case "day", "week", "month", "year":
	default:
		return nil, models.NewValidationError("Pengelompokan tanggal tidak valid")
	}

	switch resource {
	case "summary":
		return s.repo.Summary(ctx, period)
	case "revenue":
		return s.repo.Revenue(ctx, period, group)
	case "movement":
		return s.repo.Movement(ctx, period, group)
	case "top-products":
		units, err := s.repo.SellingUnits(ctx, period)
		if err != nil {
			return nil, err
		}
		unit := strings.ToUpper(strings.TrimSpace(f.Unit))
		if unit == "" && len(units) > 0 {
			unit = units[0]
		}
		products, err := s.repo.TopProducts(ctx, period, unit, page)
		return DashboardTopProducts{DashboardPage: products, Unit: unit, Units: units}, err
	case "transactions":
		return s.repo.Transactions(ctx, period, page)
	default:
		return nil, models.NewNotFoundError("Indikator dashboard tidak ditemukan")
	}
}

type DashboardTopProducts struct {
	repository.DashboardPage[repository.DashboardTopProduct]
	Unit  string   `json:"unit"`
	Units []string `json:"units"`
}
