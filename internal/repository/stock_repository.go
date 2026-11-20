package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"alatteknik/internal/database"
	"alatteknik/internal/models"
)

var (
	ErrStockProductNotFound    = errors.New("produk tidak ditemukan")
	ErrManualSerializedStock   = errors.New("jumlah nomor seri harus sama dengan jumlah unit yang ditambahkan")
	ErrSerialsOnRegularStock   = errors.New("nomor seri hanya dapat ditambahkan pada produk bernomor seri")
	ErrDuplicateStockSerial    = errors.New("salah satu nomor seri sudah terdaftar")
	ErrStockRequestConflict    = errors.New("permintaan ini sudah dipakai untuk data stok lain")
	ErrInsufficientStock       = errors.New("stok produk tidak mencukupi untuk pengeluaran barang")
	ErrInvalidQuantity         = errors.New("kuantitas perubahan stok harus lebih besar dari nol")
	ErrSerializedFractionNotOK = errors.New("produk bernomor seri (is_serialized) tidak boleh menggunakan kuantitas pecahan")
)

// StockMovementInput merepresentasikan parameter untuk mutasi stok atomik berbasis fixed-point Quantity.
type StockMovementInput struct {
	ProductID         int64
	TransactionID     *int64
	TransactionItemID *int64
	MovementType      string
	Quantity          models.Quantity
	Notes             string
	CreatedBy         int64
}

// RecordAtomicStockMovement mengubah current_stock pada tabel products sekaligus mencatat
// baris stock_logs di dalam satu transaksi database SQLite yang atomik tanpa menggunakan float64.
func RecordAtomicStockMovement(ctx context.Context, db *sql.DB, input StockMovementInput) (*models.StockLog, error) {
	return recordStockMovement(ctx, db, input, "", nil)
}

func AddManualStock(ctx context.Context, db *sql.DB, id int64, quantity models.Quantity, requestID string, serials []string) (*models.StockLog, error) {
	marker := "Penambahan stok manual [" + requestID + "]"
	notes := marker
	if len(serials) > 0 {
		encoded, err := json.Marshal(serials)
		if err != nil {
			return nil, err
		}
		notes = fmt.Sprintf("%s %x", marker, sha256.Sum256(encoded))
	}
	return recordStockMovement(ctx, db, StockMovementInput{
		ProductID:    id,
		MovementType: models.MovementTypeAdjustment,
		Quantity:     quantity,
		Notes:        notes,
	}, marker, serials)
}

func recordStockMovement(ctx context.Context, db *sql.DB, input StockMovementInput, requestMarker string, serials []string) (*models.StockLog, error) {
	manual := requestMarker != ""
	if err := models.ValidateQuantity(input.Quantity); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidQuantity, err)
	}

	var resultLog *models.StockLog

	err := database.WithTransaction(ctx, db, func(tx *sql.Tx) error {
		if manual {
			var previous models.StockLog
			err := tx.QueryRowContext(ctx, `
                SELECT id, quantity, stock_before, stock_after, created_by, notes
                FROM stock_logs
                WHERE product_id = ? AND movement_type = 'ADJUSTMENT' AND substr(notes, 1, ?) = ?
            `, input.ProductID, len(requestMarker), requestMarker).Scan(&previous.ID, &previous.Quantity,
				&previous.StockBefore, &previous.StockAfter, &previous.CreatedBy, &previous.Notes)
			if err == nil {
				if previous.Quantity != input.Quantity || previous.Notes != input.Notes {
					return ErrStockRequestConflict
				}
				previous.ProductID = input.ProductID
				previous.MovementType = input.MovementType
				previous.Notes = input.Notes
				resultLog = &previous
				return nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}

		var stockBefore models.Quantity
		var isSerialized int
		err := tx.QueryRowContext(
			ctx,
			`SELECT current_stock, is_serialized FROM products WHERE id = ?;`,
			input.ProductID,
		).Scan(&stockBefore, &isSerialized)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrStockProductNotFound
		}
		if err != nil {
			return fmt.Errorf("gagal membaca stok produk id=%d: %w", input.ProductID, err)
		}

		if manual && isSerialized == 1 && input.Quantity != models.Quantity(int64(len(serials))*models.QuantityScale) {
			return ErrManualSerializedStock
		}
		if manual && isSerialized == 0 && len(serials) > 0 {
			return ErrSerialsOnRegularStock
		}
		if isSerialized == 1 && !input.Quantity.IsWholeUnit() {
			return ErrSerializedFractionNotOK
		}

		var stockAfter models.Quantity
		switch input.MovementType {
		case models.MovementTypeIn, models.MovementTypeReturn, models.MovementTypeAdjustment:
			added, addErr := models.AddQuantity(stockBefore, input.Quantity)
			if addErr != nil {
				return addErr
			}
			stockAfter = added
		case models.MovementTypeOut:
			subtracted, subErr := models.SubtractQuantity(stockBefore, input.Quantity)
			if subErr != nil {
				if errors.Is(subErr, models.ErrQuantityInsufficient) {
					return ErrInsufficientStock
				}
				return subErr
			}
			stockAfter = subtracted
		default:
			return fmt.Errorf("movement_type tidak valid: %s", input.MovementType)
		}

		if err := models.ValidateStockBalance(stockAfter); err != nil {
			return err
		}

		if _, err := tx.ExecContext(
			ctx,
			`UPDATE products SET current_stock = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?;`,
			stockAfter,
			input.ProductID,
		); err != nil {
			return fmt.Errorf("gagal memperbarui current_stock produk: %w", err)
		}

		if manual {
			// A disabled system identity satisfies the existing audit foreign key
			// without attributing the operation to a human user.
			const username = "system:manual-stock"
			if _, err := tx.ExecContext(ctx, `
                INSERT INTO users (name, username, password_hash, role, is_active)
                VALUES ('Sistem Penambahan Stok', ?, '!', 'gudang', 0)
                ON CONFLICT(username) DO NOTHING
            `, username); err != nil {
				return err
			}
			if err := tx.QueryRowContext(ctx, `
                SELECT id FROM users WHERE username = ? AND password_hash = '!' AND is_active = 0
            `, username).Scan(&input.CreatedBy); err != nil {
				return err
			}
		}

		if len(serials) > 0 {
			stmt, err := tx.PrepareContext(ctx, `
                INSERT INTO product_serial_numbers (product_id, serial_number, notes)
                VALUES (?, ?, 'Penambahan stok manual')
            `)
			if err != nil {
				return err
			}
			defer stmt.Close()
			for _, serial := range serials {
				if _, err := stmt.ExecContext(ctx, input.ProductID, serial); err != nil {
					if isUniqueConstraintError(err) {
						return ErrDuplicateStockSerial
					}
					return err
				}
			}
		}

		res, err := tx.ExecContext(
			ctx,
			`INSERT INTO stock_logs (
				product_id, transaction_id, transaction_item_id,
				movement_type, quantity, stock_before, stock_after,
				notes, created_by
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);`,
			input.ProductID,
			input.TransactionID,
			input.TransactionItemID,
			input.MovementType,
			input.Quantity,
			stockBefore,
			stockAfter,
			input.Notes,
			input.CreatedBy,
		)
		if err != nil {
			return fmt.Errorf("gagal mencatat stock_logs: %w", err)
		}

		logID, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("gagal mengambil id stock_logs: %w", err)
		}

		resultLog = &models.StockLog{
			ID:                logID,
			ProductID:         input.ProductID,
			TransactionID:     input.TransactionID,
			TransactionItemID: input.TransactionItemID,
			MovementType:      input.MovementType,
			Quantity:          input.Quantity,
			StockBefore:       stockBefore,
			StockAfter:        stockAfter,
			Notes:             input.Notes,
			CreatedBy:         input.CreatedBy,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return resultLog, nil
}
