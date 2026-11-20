package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"alatteknik/internal/models"
)

// SupplierRepository mendefinisikan kontrak akses data untuk pemasok (supplier).
type SupplierRepository interface {
	List(ctx context.Context, filter models.MasterListFilter) ([]models.Supplier, int, error)
	GetByID(ctx context.Context, id int64) (*models.Supplier, error)
	Create(ctx context.Context, req models.SupplierRequest) (*models.Supplier, error)
	Update(ctx context.Context, id int64, req models.SupplierRequest) (*models.Supplier, error)
	Delete(ctx context.Context, id int64) error
}

type sqliteSupplierRepository struct {
	db *sql.DB
}

func NewSupplierRepository(db *sql.DB) SupplierRepository {
	return &sqliteSupplierRepository{db: db}
}

func (r *sqliteSupplierRepository) List(ctx context.Context, filter models.MasterListFilter) ([]models.Supplier, int, error) {
	where := ""
	var args []any

	if s := strings.TrimSpace(filter.Search); s != "" {
		likeVal := "%" + s + "%"
		where = ` WHERE (s.code LIKE ? OR s.name LIKE ? OR s.company_name LIKE ? OR s.city LIKE ? OR s.phone LIKE ? OR s.email LIKE ?) `
		args = append(args, likeVal, likeVal, likeVal, likeVal, likeVal, likeVal)
	}

	var total int
	countQuery := `SELECT COUNT(s.id) FROM suppliers s ` + where
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total supplier: %w", err)
	}

	offset := (filter.Page - 1) * filter.PerPage
	listQuery := `
		SELECT
			s.id,
			s.code,
			s.name,
			s.company_name,
			s.address,
			s.city,
			s.phone,
			s.email,
			s.notes,
			COUNT(t.id) AS transaction_count,
			s.created_at,
			s.updated_at
		FROM suppliers s
		LEFT JOIN transactions t ON t.supplier_id = s.id
	` + where + ` GROUP BY s.id ORDER BY s.name COLLATE NOCASE ASC LIMIT ? OFFSET ?;`

	listArgs := append(append([]any{}, args...), filter.PerPage, offset)
	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar supplier: %w", err)
	}
	defer rows.Close()

	items := []models.Supplier{}
	for rows.Next() {
		var s models.Supplier
		if err := rows.Scan(
			&s.ID,
			&s.Code,
			&s.Name,
			&s.CompanyName,
			&s.Address,
			&s.City,
			&s.Phone,
			&s.Email,
			&s.Notes,
			&s.TransactionCount,
			&s.CreatedAt,
			&s.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("gagal memindai baris supplier: %w", err)
		}
		items = append(items, s)
	}
	return items, total, rows.Err()
}

func (r *sqliteSupplierRepository) GetByID(ctx context.Context, id int64) (*models.Supplier, error) {
	const query = `
		SELECT
			s.id,
			s.code,
			s.name,
			s.company_name,
			s.address,
			s.city,
			s.phone,
			s.email,
			s.notes,
			COUNT(t.id) AS transaction_count,
			s.created_at,
			s.updated_at
		FROM suppliers s
		LEFT JOIN transactions t ON t.supplier_id = s.id
		WHERE s.id = ?
		GROUP BY s.id;
	`
	var s models.Supplier
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&s.ID,
		&s.Code,
		&s.Name,
		&s.CompanyName,
		&s.Address,
		&s.City,
		&s.Phone,
		&s.Email,
		&s.Notes,
		&s.TransactionCount,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.NewNotFoundError("Data pemasok tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal membaca supplier id=%d: %w", id, err)
	}
	return &s, nil
}

func (r *sqliteSupplierRepository) Create(ctx context.Context, req models.SupplierRequest) (*models.Supplier, error) {
	var codeDup int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM suppliers WHERE LOWER(code) = LOWER(?);`, req.Code).Scan(&codeDup); err == nil && codeDup > 0 {
		return nil, models.NewDuplicateError(fmt.Sprintf("Kode pemasok %q sudah terdaftar", req.Code))
	}
	if req.Email != "" {
		var emailDup int
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM suppliers WHERE LOWER(email) = LOWER(?);`, req.Email).Scan(&emailDup); err == nil && emailDup > 0 {
			return nil, models.NewDuplicateError(fmt.Sprintf("Email pemasok %q sudah terdaftar", req.Email))
		}
	}

	const query = `
		INSERT INTO suppliers (code, name, company_name, address, city, phone, email, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?);
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		req.Code,
		req.Name,
		req.CompanyName,
		req.Address,
		req.City,
		req.Phone,
		req.Email,
		req.Notes,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError(fmt.Sprintf("Kode pemasok %q sudah terdaftar", req.Code))
		}
		return nil, fmt.Errorf("gagal menyimpan supplier baru: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil id supplier baru: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *sqliteSupplierRepository) Update(ctx context.Context, id int64, req models.SupplierRequest) (*models.Supplier, error) {
	if _, err := r.GetByID(ctx, id); err != nil {
		return nil, err
	}

	var codeDup int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM suppliers WHERE LOWER(code) = LOWER(?) AND id != ?;`, req.Code, id).Scan(&codeDup); err == nil && codeDup > 0 {
		return nil, models.NewDuplicateError(fmt.Sprintf("Kode pemasok %q sudah terdaftar", req.Code))
	}
	if req.Email != "" {
		var emailDup int
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM suppliers WHERE LOWER(email) = LOWER(?) AND id != ?;`, req.Email, id).Scan(&emailDup); err == nil && emailDup > 0 {
			return nil, models.NewDuplicateError(fmt.Sprintf("Email pemasok %q sudah terdaftar", req.Email))
		}
	}

	const query = `
		UPDATE suppliers
		SET
			code = ?,
			name = ?,
			company_name = ?,
			address = ?,
			city = ?,
			phone = ?,
			email = ?,
			notes = ?,
			updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?;
	`
	if _, err := r.db.ExecContext(
		ctx,
		query,
		req.Code,
		req.Name,
		req.CompanyName,
		req.Address,
		req.City,
		req.Phone,
		req.Email,
		req.Notes,
		id,
	); err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError(fmt.Sprintf("Kode pemasok %q sudah terdaftar", req.Code))
		}
		return nil, fmt.Errorf("gagal memperbarui supplier id=%d: %w", id, err)
	}

	return r.GetByID(ctx, id)
}

func (r *sqliteSupplierRepository) Delete(ctx context.Context, id int64) error {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existing.TransactionCount > 0 {
		return models.NewInUseError(
			fmt.Sprintf("Pemasok %q tidak dapat dihapus karena memiliki %d riwayat transaksi", existing.Name, existing.TransactionCount),
		)
	}

	if _, err := r.db.ExecContext(ctx, `DELETE FROM suppliers WHERE id = ?;`, id); err != nil {
		if isForeignKeyConstraintError(err) {
			return models.NewInUseError("Pemasok tidak dapat dihapus karena masih memiliki riwayat transaksi")
		}
		return fmt.Errorf("gagal menghapus supplier id=%d: %w", id, err)
	}
	return nil
}
