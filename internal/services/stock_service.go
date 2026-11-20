package services

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"alatteknik/internal/models"
	"alatteknik/internal/repository"
)

type StockService struct{ db *sql.DB }

func NewStockService(db *sql.DB) *StockService {
	return &StockService{db: db}
}

var stockRequestID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func (s *StockService) Add(ctx context.Context, id int64, quantity models.Quantity, requestID string, serials []string) (*models.StockLog, error) {
	if !stockRequestID.MatchString(requestID) {
		return nil, models.NewValidationError("ID penambahan stok tidak valid")
	}
	if len(serials) > 500 {
		return nil, models.NewValidationError("Maksimal 500 nomor seri per penambahan stok")
	}
	seen := make(map[string]struct{}, len(serials))
	for i, serial := range serials {
		serial = strings.TrimSpace(serial)
		if serial == "" || len(serial) > 120 || strings.IndexFunc(serial, unicode.IsControl) >= 0 {
			return nil, models.NewValidationError("Nomor seri wajib diisi, maksimal 120 byte, dan tidak boleh berisi karakter kontrol")
		}
		if _, duplicate := seen[serial]; duplicate {
			return nil, models.NewValidationError("Nomor seri tidak boleh berulang")
		}
		seen[serial] = struct{}{}
		serials[i] = serial
	}
	sort.Strings(serials)
	log, err := repository.AddManualStock(ctx, s.db, id, quantity, requestID, serials)
	switch {
	case errors.Is(err, repository.ErrStockProductNotFound):
		return nil, models.NewNotFoundError(err.Error())
	case errors.Is(err, repository.ErrInvalidQuantity),
		errors.Is(err, repository.ErrManualSerializedStock),
		errors.Is(err, repository.ErrSerialsOnRegularStock),
		errors.Is(err, repository.ErrSerializedFractionNotOK),
		errors.Is(err, models.ErrQuantityOverflow):
		return nil, models.NewValidationError(err.Error())
	case errors.Is(err, repository.ErrStockRequestConflict), errors.Is(err, repository.ErrDuplicateStockSerial):
		return nil, models.NewDuplicateError(err.Error())
	}
	return log, err
}
