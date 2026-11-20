package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"alatteknik/internal/models"
)

// BrandRepository mendefinisikan kontrak akses data untuk merek produk.
type BrandRepository interface {
	List(ctx context.Context, search string) ([]models.Brand, error)
	GetByID(ctx context.Context, id int64) (*models.Brand, error)
	Create(ctx context.Context, req models.BrandRequest) (*models.Brand, error)
	Update(ctx context.Context, id int64, req models.BrandRequest) (*models.Brand, error)
	Delete(ctx context.Context, id int64) error
}

type sqliteBrandRepository struct {
	db *sql.DB
}

func NewBrandRepository(db *sql.DB) BrandRepository {
	return &sqliteBrandRepository{db: db}
}

func (r *sqliteBrandRepository) List(ctx context.Context, search string) ([]models.Brand, error) {
	query := `
		SELECT
			b.id,
			b.name,
			b.description,
			COUNT(p.id) AS product_count,
			b.created_at,
			b.updated_at
		FROM brands b
		LEFT JOIN products p ON p.brand_id = b.id
	`
	var args []any
	trimmed := strings.TrimSpace(search)
	if trimmed != "" {
		query += ` WHERE b.name LIKE ? OR b.description LIKE ? `
		likeVal := "%" + trimmed + "%"
		args = append(args, likeVal, likeVal)
	}
	query += ` GROUP BY b.id ORDER BY b.name COLLATE NOCASE ASC;`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar merek: %w", err)
	}
	defer rows.Close()

	items := []models.Brand{}
	for rows.Next() {
		var b models.Brand
		if err := rows.Scan(
			&b.ID,
			&b.Name,
			&b.Description,
			&b.ProductCount,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("gagal memindai baris merek: %w", err)
		}
		items = append(items, b)
	}
	return items, rows.Err()
}

func (r *sqliteBrandRepository) GetByID(ctx context.Context, id int64) (*models.Brand, error) {
	const query = `
		SELECT
			b.id,
			b.name,
			b.description,
			COUNT(p.id) AS product_count,
			b.created_at,
			b.updated_at
		FROM brands b
		LEFT JOIN products p ON p.brand_id = b.id
		WHERE b.id = ?
		GROUP BY b.id;
	`
	var b models.Brand
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&b.ID,
		&b.Name,
		&b.Description,
		&b.ProductCount,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.NewNotFoundError("Merek tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal membaca merek id=%d: %w", id, err)
	}
	return &b, nil
}

func (r *sqliteBrandRepository) Create(ctx context.Context, req models.BrandRequest) (*models.Brand, error) {
	var dupCount int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM brands WHERE LOWER(name) = LOWER(?);`, req.Name).Scan(&dupCount); err == nil && dupCount > 0 {
		return nil, models.NewDuplicateError("Nama merek sudah digunakan")
	}

	const query = `
		INSERT INTO brands (name, description)
		VALUES (?, ?);
	`
	res, err := r.db.ExecContext(ctx, query, req.Name, req.Description)
	if err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError("Nama merek sudah digunakan")
		}
		return nil, fmt.Errorf("gagal menyimpan merek baru: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil id merek baru: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *sqliteBrandRepository) Update(ctx context.Context, id int64, req models.BrandRequest) (*models.Brand, error) {
	if _, err := r.GetByID(ctx, id); err != nil {
		return nil, err
	}

	var dupCount int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM brands WHERE LOWER(name) = LOWER(?) AND id != ?;`, req.Name, id).Scan(&dupCount); err == nil && dupCount > 0 {
		return nil, models.NewDuplicateError("Nama merek sudah digunakan")
	}

	const query = `
		UPDATE brands
		SET name = ?, description = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?;
	`
	if _, err := r.db.ExecContext(ctx, query, req.Name, req.Description, id); err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError("Nama merek sudah digunakan")
		}
		return nil, fmt.Errorf("gagal memperbarui merek id=%d: %w", id, err)
	}

	return r.GetByID(ctx, id)
}

func (r *sqliteBrandRepository) Delete(ctx context.Context, id int64) error {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existing.ProductCount > 0 {
		return models.NewInUseError(
			fmt.Sprintf("Merek %q tidak dapat dihapus karena sedang digunakan oleh %d produk", existing.Name, existing.ProductCount),
		)
	}

	if _, err := r.db.ExecContext(ctx, `DELETE FROM brands WHERE id = ?;`, id); err != nil {
		if isForeignKeyConstraintError(err) {
			return models.NewInUseError("Merek tidak dapat dihapus karena masih digunakan oleh produk")
		}
		return fmt.Errorf("gagal menghapus merek id=%d: %w", id, err)
	}
	return nil
}
