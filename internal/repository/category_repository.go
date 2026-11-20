package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"alatteknik/internal/models"
)

// CategoryRepository mendefinisikan kontrak akses data untuk kategori produk.
type CategoryRepository interface {
	List(ctx context.Context, search string) ([]models.Category, error)
	GetByID(ctx context.Context, id int64) (*models.Category, error)
	Create(ctx context.Context, req models.CategoryRequest) (*models.Category, error)
	Update(ctx context.Context, id int64, req models.CategoryRequest) (*models.Category, error)
	Delete(ctx context.Context, id int64) error
}

type sqliteCategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return &sqliteCategoryRepository{db: db}
}

func (r *sqliteCategoryRepository) List(ctx context.Context, search string) ([]models.Category, error) {
	query := `
		SELECT
			c.id,
			c.name,
			c.description,
			COUNT(p.id) AS product_count,
			c.created_at,
			c.updated_at
		FROM categories c
		LEFT JOIN products p ON p.category_id = c.id
	`
	var args []any
	trimmed := strings.TrimSpace(search)
	if trimmed != "" {
		query += ` WHERE c.name LIKE ? OR c.description LIKE ? `
		likeVal := "%" + trimmed + "%"
		args = append(args, likeVal, likeVal)
	}
	query += ` GROUP BY c.id ORDER BY c.name COLLATE NOCASE ASC;`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar kategori: %w", err)
	}
	defer rows.Close()

	items := []models.Category{}
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.Description,
			&c.ProductCount,
			&c.CreatedAt,
			&c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("gagal memindai baris kategori: %w", err)
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (r *sqliteCategoryRepository) GetByID(ctx context.Context, id int64) (*models.Category, error) {
	const query = `
		SELECT
			c.id,
			c.name,
			c.description,
			COUNT(p.id) AS product_count,
			c.created_at,
			c.updated_at
		FROM categories c
		LEFT JOIN products p ON p.category_id = c.id
		WHERE c.id = ?
		GROUP BY c.id;
	`
	var c models.Category
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID,
		&c.Name,
		&c.Description,
		&c.ProductCount,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.NewNotFoundError("Kategori tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal membaca kategori id=%d: %w", id, err)
	}
	return &c, nil
}

func (r *sqliteCategoryRepository) Create(ctx context.Context, req models.CategoryRequest) (*models.Category, error) {
	var dupCount int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM categories WHERE LOWER(name) = LOWER(?);`, req.Name).Scan(&dupCount); err == nil && dupCount > 0 {
		return nil, models.NewDuplicateError("Nama kategori sudah digunakan")
	}

	const query = `
		INSERT INTO categories (name, description)
		VALUES (?, ?);
	`
	res, err := r.db.ExecContext(ctx, query, req.Name, req.Description)
	if err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError("Nama kategori sudah digunakan")
		}
		return nil, fmt.Errorf("gagal menyimpan kategori baru: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil id kategori baru: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *sqliteCategoryRepository) Update(ctx context.Context, id int64, req models.CategoryRequest) (*models.Category, error) {
	if _, err := r.GetByID(ctx, id); err != nil {
		return nil, err
	}

	var dupCount int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM categories WHERE LOWER(name) = LOWER(?) AND id != ?;`, req.Name, id).Scan(&dupCount); err == nil && dupCount > 0 {
		return nil, models.NewDuplicateError("Nama kategori sudah digunakan")
	}

	const query = `
		UPDATE categories
		SET name = ?, description = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?;
	`
	if _, err := r.db.ExecContext(ctx, query, req.Name, req.Description, id); err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError("Nama kategori sudah digunakan")
		}
		return nil, fmt.Errorf("gagal memperbarui kategori id=%d: %w", id, err)
	}

	return r.GetByID(ctx, id)
}

func (r *sqliteCategoryRepository) Delete(ctx context.Context, id int64) error {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existing.ProductCount > 0 {
		return models.NewInUseError(
			fmt.Sprintf("Kategori %q tidak dapat dihapus karena sedang digunakan oleh %d produk", existing.Name, existing.ProductCount),
		)
	}

	if _, err := r.db.ExecContext(ctx, `DELETE FROM categories WHERE id = ?;`, id); err != nil {
		if isForeignKeyConstraintError(err) {
			return models.NewInUseError("Kategori tidak dapat dihapus karena masih digunakan oleh produk")
		}
		return fmt.Errorf("gagal menghapus kategori id=%d: %w", id, err)
	}
	return nil
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed")
}

func isForeignKeyConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "foreign key constraint failed")
}
