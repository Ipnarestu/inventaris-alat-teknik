package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"alatteknik/internal/models"
)

// ProductRepository mendefinisikan kontrak akses data untuk katalog produk alat teknik.
type ProductRepository interface {
	List(ctx context.Context, filter models.ProductFilter) ([]models.Product, int, error)
	GetByID(ctx context.Context, id int64) (*models.Product, error)
	Create(ctx context.Context, req models.CreateProductRequest) (*models.Product, error)
	Update(ctx context.Context, id int64, req models.UpdateProductRequest) (*models.Product, error)
	UpdateStatus(ctx context.Context, id int64, isActive bool) (*models.Product, error)
	Delete(ctx context.Context, id int64) error
}

type sqliteProductRepository struct {
	db *sql.DB
}

// NewProductRepository membuat instance repository produk berbasis SQLite.
func NewProductRepository(db *sql.DB) ProductRepository {
	return &sqliteProductRepository{db: db}
}

func (r *sqliteProductRepository) List(ctx context.Context, filter models.ProductFilter) ([]models.Product, int, error) {
	whereClause, args := buildProductWhereClause(filter)

	countQuery := `
		SELECT COUNT(p.id)
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN brands b ON b.id = p.brand_id
	` + whereClause
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total produk: %w", err)
	}

	orderClause := buildProductOrderClause(filter.SortBy, filter.SortDir)
	offset := (filter.Page - 1) * filter.PerPage

	listQuery := `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.category_id,
			COALESCE(c.name, ''),
			p.brand_id,
			COALESCE(b.name, ''),
			p.size,
			p.material,
			p.technical_specs,
			p.unit,
			p.current_stock,
			p.minimum_stock,
			p.selling_price,
			p.is_serialized,
			p.description,
			p.is_active,
			p.created_at,
			p.updated_at
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN brands b ON b.id = p.brand_id
	` + whereClause + orderClause + ` LIMIT ? OFFSET ?;`

	listArgs := append(append([]any{}, args...), filter.PerPage, offset)
	rows, err := r.db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar produk: %w", err)
	}
	defer rows.Close()

	items := []models.Product{}
	for rows.Next() {
		p, scanErr := scanProductRow(rows)
		if scanErr != nil {
			return nil, 0, scanErr
		}
		items = append(items, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterasi daftar produk: %w", err)
	}

	return items, total, nil
}

func (r *sqliteProductRepository) GetByID(ctx context.Context, id int64) (*models.Product, error) {
	const query = `
		SELECT
			p.id,
			p.sku,
			p.name,
			p.category_id,
			COALESCE(c.name, ''),
			p.brand_id,
			COALESCE(b.name, ''),
			p.size,
			p.material,
			p.technical_specs,
			p.unit,
			p.current_stock,
			p.minimum_stock,
			p.selling_price,
			p.is_serialized,
			p.description,
			p.is_active,
			p.created_at,
			p.updated_at
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN brands b ON b.id = p.brand_id
		WHERE p.id = ?;
	`
	row := r.db.QueryRowContext(ctx, query, id)
	p, err := scanProductRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.NewNotFoundError("Produk tidak ditemukan")
		}
		return nil, fmt.Errorf("gagal membaca produk id=%d: %w", id, err)
	}
	return p, nil
}

// Create menyimpan produk baru dengan current_stock selalu dimulai dari 0.
func (r *sqliteProductRepository) Create(ctx context.Context, req models.CreateProductRequest) (*models.Product, error) {
	isActiveInt := 1
	if req.IsActive != nil && !*req.IsActive {
		isActiveInt = 0
	}
	isSerializedInt := 0
	if req.IsSerialized {
		isSerializedInt = 1
	}

	// ATURAN STOK WAJIB: current_stock selalu diinisialisasi ke 0 saat produk dibuat.
	const query = `
		INSERT INTO products (
			sku, name, category_id, brand_id, size, material, technical_specs,
			unit, current_stock, minimum_stock, selling_price, is_serialized,
			description, is_active
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?);
	`
	res, err := r.db.ExecContext(
		ctx,
		query,
		req.SKU,
		req.Name,
		req.CategoryID,
		req.BrandID,
		req.Size,
		req.Material,
		req.TechnicalSpecs,
		req.Unit,
		req.MinimumStock,
		req.SellingPrice,
		isSerializedInt,
		req.Description,
		isActiveInt,
	)
	if err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError(fmt.Sprintf("SKU %q sudah terdaftar pada produk lain", req.SKU))
		}
		if isForeignKeyConstraintError(err) {
			return nil, models.NewForeignKeyError("Kategori atau merek yang dipilih tidak valid")
		}
		return nil, fmt.Errorf("gagal menyimpan produk baru: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil id produk baru: %w", err)
	}
	return r.GetByID(ctx, id)
}

// Update memperbarui informasi katalog produk TANPA mengubah current_stock.
func (r *sqliteProductRepository) Update(ctx context.Context, id int64, req models.UpdateProductRequest) (*models.Product, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	isActive := existing.IsActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	isActiveInt := 0
	if isActive {
		isActiveInt = 1
	}

	isSerializedInt := 0
	if req.IsSerialized {
		isSerializedInt = 1
	}

	// ATURAN STOK WAJIB: current_stock tidak pernah disertakan pada klausa SET UPDATE produk.
	const query = `
		UPDATE products
		SET
			sku = ?,
			name = ?,
			category_id = ?,
			brand_id = ?,
			size = ?,
			material = ?,
			technical_specs = ?,
			unit = ?,
			minimum_stock = ?,
			selling_price = ?,
			is_serialized = ?,
			description = ?,
			is_active = ?,
			updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?;
	`
	if _, err := r.db.ExecContext(
		ctx,
		query,
		req.SKU,
		req.Name,
		req.CategoryID,
		req.BrandID,
		req.Size,
		req.Material,
		req.TechnicalSpecs,
		req.Unit,
		req.MinimumStock,
		req.SellingPrice,
		isSerializedInt,
		req.Description,
		isActiveInt,
		id,
	); err != nil {
		if isUniqueConstraintError(err) {
			return nil, models.NewDuplicateError(fmt.Sprintf("SKU %q sudah terdaftar pada produk lain", req.SKU))
		}
		if isForeignKeyConstraintError(err) {
			return nil, models.NewForeignKeyError("Kategori atau merek yang dipilih tidak valid")
		}
		return nil, fmt.Errorf("gagal memperbarui produk id=%d: %w", id, err)
	}

	return r.GetByID(ctx, id)
}

func (r *sqliteProductRepository) UpdateStatus(ctx context.Context, id int64, isActive bool) (*models.Product, error) {
	if _, err := r.GetByID(ctx, id); err != nil {
		return nil, err
	}

	isActiveInt := 0
	if isActive {
		isActiveInt = 1
	}

	const query = `
		UPDATE products
		SET is_active = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		WHERE id = ?;
	`
	if _, err := r.db.ExecContext(ctx, query, isActiveInt, id); err != nil {
		return nil, fmt.Errorf("gagal mengubah status produk id=%d: %w", id, err)
	}

	return r.GetByID(ctx, id)
}

func (r *sqliteProductRepository) Delete(ctx context.Context, id int64) error {
	if _, err := r.GetByID(ctx, id); err != nil {
		return err
	}

	var usageCount int
	const checkQuery = `
		SELECT
			(SELECT COUNT(1) FROM transaction_items WHERE product_id = ?) +
			(SELECT COUNT(1) FROM stock_logs WHERE product_id = ?) +
			(SELECT COUNT(1) FROM product_serial_numbers WHERE product_id = ?);
	`
	if err := r.db.QueryRowContext(ctx, checkQuery, id, id, id).Scan(&usageCount); err != nil {
		return fmt.Errorf("gagal memeriksa penggunaan produk id=%d: %w", id, err)
	}

	if usageCount > 0 {
		return models.NewInUseError(
			"Produk tidak dapat dihapus karena sudah memiliki riwayat transaksi, mutasi stok, atau nomor seri. Gunakan fitur Nonaktifkan produk.",
		)
	}

	if _, err := r.db.ExecContext(ctx, `DELETE FROM products WHERE id = ?;`, id); err != nil {
		if isForeignKeyConstraintError(err) {
			return models.NewInUseError("Produk tidak dapat dihapus karena masih memiliki relasi histori transaksi")
		}
		return fmt.Errorf("gagal menghapus produk id=%d: %w", id, err)
	}

	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProductRow(s rowScanner) (*models.Product, error) {
	var p models.Product
	var catID, brandID sql.NullInt64
	var isSerialized, isActive int

	err := s.Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&catID,
		&p.CategoryName,
		&brandID,
		&p.BrandName,
		&p.Size,
		&p.Material,
		&p.TechnicalSpecs,
		&p.Unit,
		&p.CurrentStock,
		&p.MinimumStock,
		&p.SellingPrice,
		&isSerialized,
		&p.Description,
		&isActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if catID.Valid {
		val := catID.Int64
		p.CategoryID = &val
	}
	if brandID.Valid {
		val := brandID.Int64
		p.BrandID = &val
	}
	p.IsSerialized = isSerialized == 1
	p.IsActive = isActive == 1
	p.IsLowStock = p.MinimumStock > 0 && p.CurrentStock < p.MinimumStock

	return &p, nil
}

func buildProductWhereClause(filter models.ProductFilter) (string, []any) {
	var conditions []string
	var args []any

	if search := strings.TrimSpace(filter.Search); search != "" {
		likeVal := "%" + search + "%"
		conditions = append(
			conditions,
			`(p.sku LIKE ? OR p.name LIKE ? OR p.size LIKE ? OR p.material LIKE ? OR p.technical_specs LIKE ? OR COALESCE(c.name, '') LIKE ? OR COALESCE(b.name, '') LIKE ?)`,
		)
		args = append(args, likeVal, likeVal, likeVal, likeVal, likeVal, likeVal, likeVal)
	}

	if filter.CategoryID != nil && *filter.CategoryID > 0 {
		conditions = append(conditions, `p.category_id = ?`)
		args = append(args, *filter.CategoryID)
	}

	if filter.BrandID != nil && *filter.BrandID > 0 {
		conditions = append(conditions, `p.brand_id = ?`)
		args = append(args, *filter.BrandID)
	}

	switch strings.ToLower(strings.TrimSpace(filter.Status)) {
	case "active":
		conditions = append(conditions, `p.is_active = 1`)
	case "inactive":
		conditions = append(conditions, `p.is_active = 0`)
	}

	if filter.LowStock {
		conditions = append(conditions, `(p.minimum_stock > 0 AND p.current_stock < p.minimum_stock)`)
	}

	if len(conditions) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conditions, " AND ") + " ", args
}

func buildProductOrderClause(sortBy, sortDir string) string {
	dir := "ASC"
	if strings.EqualFold(sortDir, "desc") {
		dir = "DESC"
	}

	switch strings.ToLower(strings.TrimSpace(sortBy)) {
	case "sku":
		return fmt.Sprintf(" ORDER BY p.sku COLLATE NOCASE %s, p.id DESC ", dir)
	case "name":
		return fmt.Sprintf(" ORDER BY p.name COLLATE NOCASE %s, p.id DESC ", dir)
	case "current_stock", "stock":
		return fmt.Sprintf(" ORDER BY p.current_stock %s, p.id DESC ", dir)
	case "selling_price", "price":
		return fmt.Sprintf(" ORDER BY p.selling_price %s, p.id DESC ", dir)
	case "updated_at":
		return fmt.Sprintf(" ORDER BY p.updated_at %s, p.id DESC ", dir)
	default:
		return " ORDER BY p.id DESC "
	}
}
