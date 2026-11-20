package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"alatteknik/internal/models"
)

// CustomerRepository mendefinisikan kontrak akses data untuk pelanggan (customer).
type CustomerRepository interface {
	List(ctx context.Context, filter models.MasterListFilter) ([]models.Customer, int, error)
	GetByID(ctx context.Context, id int64) (*models.Customer, error)
	Create(ctx context.Context, req models.CustomerRequest) (*models.Customer, error)
	Update(ctx context.Context, id int64, req models.CustomerRequest) (*models.Customer, error)
	Delete(ctx context.Context, id int64) error
}

type sqliteCustomerRepository struct {
	db *sql.DB
}

func NewCustomerRepository(db *sql.DB) CustomerRepository {
	return &sqliteCustomerRepository{db: db}
}

func (r *sqliteCustomerRepository) List(ctx context.Context, filter models.MasterListFilter) ([]models.Customer, int, error) {
	where := ""
	var args []any

	if s := strings.TrimSpace(filter.Search); s != "" {
		likeVal := "%" + s + "%"
		where = ` WHERE (c.code LIKE ? OR c.name LIKE ? OR c.company_name LIKE ? OR c.city LIKE ? OR c.phone LIKE ? OR c.email LIKE ?) `
		args = append(args, likeVal, likeVal, likeVal, likeVal, likeVal, likeVal)
	}

	var total int
	countQuery := `SELECT COUNT(c.id) FROM customers c ` + where
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total customer: %w", err)
	}

	offset := (filter.Page - 1) * filter.PerPage
	listQuery := `
		SELECT
			c.id,
			c.code,
			c.name,
			c.company_name,
			c.address,
			c.city,
			c.phone,
			c.email,
			c.tax_number,
			c.notes,
			COUNT(t.id) AS transaction_count,
			c.created_at,
			c.updated_at
		FROM customers c
		LEFT JOIN transactions t ON t.customer_id = c.id
	` + where + ` GROUP BY c.id ORDER BY c.name COLLATE NOCASE ASC LIMIT ? OFFSET ?;`

	listArgs := append(append([]any{}, args...), filter.PerPage, offset)
	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar customer: %w", err)
	}
	defer rows.Close()

	items := []models.Customer{}
	for rows.Next() {
		var c models.Customer
		if err := rows.Scan(
			&c.ID,
			&c.Code,
			&c.Name,
			&c.CompanyName,
			&c.Address,
			&c.City,
			&c.Phone,
			&c.Email,
			&c.TaxNumber,
			&c.Notes,
			&c.TransactionCount,
			&c.CreatedAt,
			&c.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("gagal memindai baris customer: %w", err)
		}
		items = append(items, c)
	}
	return items, total, rows.Err()
}

func (r *sqliteCustomerRepository) GetByID(ctx context.Context, id int64) (*models.Customer, error) {
	const query = `
		SELECT
			c.id,
			c.code,
			c.name,
			c.company_name,
			c.address,
			c.city,
			c.phone,
			c.email,
			c.tax_number,
			c.notes,
			COUNT(t.id) AS transaction_count,
			c.created_at,
			c.updated_at
		FROM customers c
		LEFT JOIN transactions t ON t.customer_id = c.id
		WHERE c.id = ?
		GROUP BY c.id;
	`
	var c models.Customer
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID,
		&c.Code,
		&c.Name,
		&c.CompanyName,
		&c.Address,
		&c.City,
		&c.Phone,
		&c.Email,
		&c.TaxNumber,
		&c.Notes,
		&c.TransactionCount,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.NewNotFoundError("Data pelanggan tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal membaca customer id=%d: %w", id, err)
	}
	return &c, nil
}

func (r *sqliteCustomerRepository) Create(ctx context.Context, req models.CustomerRequest) (*models.Customer, error) {
	var codeDup int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM customers WHERE LOWER(code) = LOWER(?);`, req.Code).Scan(&codeDup); err == nil && codeDup > 0 {
		return nil, models.NewDuplicateError(fmt.Sprintf("Kode pelanggan %q sudah terdaftar", req.Code))
	}
	if req.Email != "" {
		var emailDup int
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM customers WHERE LOWER(email) = LOWER(?);`, req.Email).Scan(&emailDup); err == nil && emailDup > 0 {
			return nil, models.NewDuplicateError(fmt.Sprintf("Email pelanggan %q sudah terdaftar", req.Email))
		}
	}

	const query = `
		INSERT INTO customers (code, name, company_name, address, city, phone, email, tax_number, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);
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
		req.TaxNumber,
		req.Notes,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError(fmt.Sprintf("Kode pelanggan %q sudah terdaftar", req.Code))
		}
		return nil, fmt.Errorf("gagal menyimpan customer baru: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil id customer baru: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *sqliteCustomerRepository) Update(ctx context.Context, id int64, req models.CustomerRequest) (*models.Customer, error) {
	if _, err := r.GetByID(ctx, id); err != nil {
		return nil, err
	}

	var codeDup int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM customers WHERE LOWER(code) = LOWER(?) AND id != ?;`, req.Code, id).Scan(&codeDup); err == nil && codeDup > 0 {
		return nil, models.NewDuplicateError(fmt.Sprintf("Kode pelanggan %q sudah terdaftar", req.Code))
	}
	if req.Email != "" {
		var emailDup int
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM customers WHERE LOWER(email) = LOWER(?) AND id != ?;`, req.Email, id).Scan(&emailDup); err == nil && emailDup > 0 {
			return nil, models.NewDuplicateError(fmt.Sprintf("Email pelanggan %q sudah terdaftar", req.Email))
		}
	}

	const query = `
		UPDATE customers
		SET
			code = ?,
			name = ?,
			company_name = ?,
			address = ?,
			city = ?,
			phone = ?,
			email = ?,
			tax_number = ?,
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
		req.TaxNumber,
		req.Notes,
		id,
	); err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError(fmt.Sprintf("Kode pelanggan %q sudah terdaftar", req.Code))
		}
		return nil, fmt.Errorf("gagal memperbarui customer id=%d: %w", id, err)
	}

	return r.GetByID(ctx, id)
}

func (r *sqliteCustomerRepository) Delete(ctx context.Context, id int64) error {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existing.TransactionCount > 0 {
		return models.NewInUseError(
			fmt.Sprintf("Pelanggan %q tidak dapat dihapus karena memiliki %d riwayat transaksi", existing.Name, existing.TransactionCount),
		)
	}

	if _, err := r.db.ExecContext(ctx, `DELETE FROM customers WHERE id = ?;`, id); err != nil {
		if isForeignKeyConstraintError(err) {
			return models.NewInUseError("Pelanggan tidak dapat dihapus karena masih memiliki riwayat transaksi")
		}
		return fmt.Errorf("gagal menghapus customer id=%d: %w", id, err)
	}
	return nil
}
