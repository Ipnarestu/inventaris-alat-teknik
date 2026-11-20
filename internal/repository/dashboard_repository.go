package repository

import (
	"context"
	"database/sql"

	"alatteknik/internal/models"
)

type DashboardRepository struct{ db *sql.DB }

func NewDashboardRepository(db *sql.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

// DashboardPeriod uses business dates, including From and excluding Until.
type DashboardPeriod struct{ From, Until string }

type DashboardSummary struct {
	Revenue         int64 `json:"revenue"`
	Incoming        int64 `json:"incoming"`
	Outgoing        int64 `json:"outgoing"`
	Completed       int64 `json:"completed"`
	Draft           int64 `json:"draft"`
	Cancelled       int64 `json:"cancelled"`
	BuyingCustomers int64 `json:"buying_customers"`
}

func (r *DashboardRepository) Summary(ctx context.Context, p DashboardPeriod) (DashboardSummary, error) {
	const query = `
        WITH scoped AS (
            SELECT id, transaction_type, status, customer_id FROM transactions
            WHERE transaction_date >= ? AND transaction_date < ?
        )
        SELECT
          (SELECT COALESCE(SUM(i.subtotal),0)
           FROM scoped t JOIN transaction_items i ON i.transaction_id=t.id
           WHERE t.transaction_type='OUT' AND t.status='COMPLETED'),
          COUNT(*) FILTER (WHERE transaction_type='IN'),
          COUNT(*) FILTER (WHERE transaction_type='OUT'),
          COUNT(*) FILTER (WHERE status='COMPLETED'),
          COUNT(*) FILTER (WHERE status='DRAFT'),
          COUNT(*) FILTER (WHERE status='CANCELLED'),
          COUNT(DISTINCT customer_id) FILTER (WHERE transaction_type='OUT' AND status='COMPLETED')
        FROM scoped`
	var result DashboardSummary
	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return result, err
	}
	defer stmt.Close()
	err = stmt.QueryRowContext(ctx, p.From, p.Until).Scan(
		&result.Revenue, &result.Incoming, &result.Outgoing, &result.Completed,
		&result.Draft, &result.Cancelled, &result.BuyingCustomers,
	)
	return result, err
}

type DashboardRevenuePoint struct {
	Date    string `json:"date"`
	Revenue int64  `json:"revenue"`
}

type DashboardMovementPoint struct {
	Date     string          `json:"date"`
	Unit     string          `json:"unit"`
	Incoming models.Quantity `json:"incoming"`
	Outgoing models.Quantity `json:"outgoing"`
}

func dashboardBucket(group string) string {
	switch group {
	case "week":
		return "date(t.transaction_date, '-6 days', 'weekday 1')"
	case "month":
		return "date(t.transaction_date, 'start of month')"
	case "year":
		return "date(t.transaction_date, 'start of year')"
	default:
		return "t.transaction_date"
	}
}

func (r *DashboardRepository) Revenue(ctx context.Context, p DashboardPeriod, group string) ([]DashboardRevenuePoint, error) {
	query := "SELECT " + dashboardBucket(group) + ` AS bucket, SUM(i.subtotal)
        FROM transactions t JOIN transaction_items i ON i.transaction_id=t.id
        WHERE t.transaction_date >= ? AND t.transaction_date < ?
            AND t.transaction_type='OUT' AND t.status='COMPLETED'
        GROUP BY bucket ORDER BY bucket`
	return dashboardRows(ctx, r.db, query, func(rows *sql.Rows, item *DashboardRevenuePoint) error {
		return rows.Scan(&item.Date, &item.Revenue)
	}, p.From, p.Until)
}

func (r *DashboardRepository) Movement(ctx context.Context, p DashboardPeriod, group string) ([]DashboardMovementPoint, error) {
	query := "SELECT " + dashboardBucket(group) + ` AS bucket, UPPER(TRIM(i.unit)) AS unit_key,
        COALESCE(SUM(i.quantity) FILTER (WHERE t.transaction_type='IN'),0),
        COALESCE(SUM(i.quantity) FILTER (WHERE t.transaction_type='OUT'),0)
        FROM transactions t JOIN transaction_items i ON i.transaction_id=t.id
        WHERE t.transaction_date >= ? AND t.transaction_date < ? AND t.status='COMPLETED'
        GROUP BY bucket, unit_key ORDER BY bucket, unit_key`
	return dashboardRows(ctx, r.db, query, func(rows *sql.Rows, item *DashboardMovementPoint) error {
		return rows.Scan(&item.Date, &item.Unit, &item.Incoming, &item.Outgoing)
	}, p.From, p.Until)
}

type DashboardCategory struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}
type DashboardInventory struct {
	ActiveProducts int64               `json:"active_products"`
	Categories     int64               `json:"categories"`
	Brands         int64               `json:"brands"`
	LowStock       int64               `json:"low_stock"`
	OutOfStock     int64               `json:"out_of_stock"`
	Customers      int64               `json:"customers"`
	Suppliers      int64               `json:"suppliers"`
	Distribution   []DashboardCategory `json:"distribution"`
}

const lowStockCondition = "p.is_active=1 AND p.current_stock>0 AND p.current_stock<=p.minimum_stock"
const outOfStockCondition = "p.is_active=1 AND p.current_stock<=0"

func (r *DashboardRepository) Inventory(ctx context.Context) (DashboardInventory, error) {
	const query = `SELECT
        COUNT(*) FILTER (WHERE p.is_active=1),
        (SELECT COUNT(*) FROM categories), (SELECT COUNT(*) FROM brands),
        COUNT(*) FILTER (WHERE ` + lowStockCondition + `),
        COUNT(*) FILTER (WHERE ` + outOfStockCondition + `),
        (SELECT COUNT(*) FROM customers), (SELECT COUNT(*) FROM suppliers)
        FROM products p`
	var result DashboardInventory
	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return result, err
	}
	defer stmt.Close()
	err = stmt.QueryRowContext(ctx).Scan(&result.ActiveProducts, &result.Categories,
		&result.Brands, &result.LowStock, &result.OutOfStock, &result.Customers, &result.Suppliers)
	if err != nil {
		return result, err
	}
	result.Distribution, err = dashboardRows(ctx, r.db, `
        SELECT COALESCE(c.name,'Tanpa kategori'), COUNT(*)
        FROM products p LEFT JOIN categories c ON p.category_id=c.id
        WHERE p.is_active=1 GROUP BY c.id, c.name ORDER BY COUNT(*) DESC, c.name, c.id`,
		func(rows *sql.Rows, item *DashboardCategory) error { return rows.Scan(&item.Name, &item.Count) })
	return result, err
}

type DashboardPage[T any] struct {
	Items   []T  `json:"items"`
	HasNext bool `json:"has_next"`
}

const DashboardPageSize = 8

type DashboardTopProduct struct {
	ID       int64           `json:"id"`
	SKU      string          `json:"sku"`
	Name     string          `json:"name"`
	Category string          `json:"category"`
	Unit     string          `json:"unit"`
	Quantity models.Quantity `json:"quantity"`
}

// A ranking is scoped to one unit because quantities in different units are not comparable.
func (r *DashboardRepository) TopProducts(ctx context.Context, p DashboardPeriod, unit string, page int) (DashboardPage[DashboardTopProduct], error) {
	const query = `
        SELECT p.id, p.sku, p.name, COALESCE(c.name,''), UPPER(TRIM(i.unit)), SUM(i.quantity)
        FROM transactions t JOIN transaction_items i ON t.id=i.transaction_id
        JOIN products p ON p.id=i.product_id LEFT JOIN categories c ON c.id=p.category_id
        WHERE t.transaction_date>=? AND t.transaction_date<? AND t.status='COMPLETED'
            AND t.transaction_type='OUT' AND UPPER(TRIM(i.unit))=?
        GROUP BY p.id, UPPER(TRIM(i.unit))
        ORDER BY SUM(i.quantity) DESC, p.id LIMIT ? OFFSET ?`
	items, err := dashboardRows(ctx, r.db, query, func(rows *sql.Rows, item *DashboardTopProduct) error {
		return rows.Scan(&item.ID, &item.SKU, &item.Name, &item.Category, &item.Unit, &item.Quantity)
	}, p.From, p.Until, unit, DashboardPageSize+1, (page-1)*DashboardPageSize)
	return dashboardPage(items), err
}

func (r *DashboardRepository) SellingUnits(ctx context.Context, p DashboardPeriod) ([]string, error) {
	const query = `SELECT DISTINCT UPPER(TRIM(i.unit)) AS unit_key
        FROM transactions t JOIN transaction_items i ON i.transaction_id=t.id
        WHERE t.transaction_date>=? AND t.transaction_date<? AND t.status='COMPLETED'
            AND t.transaction_type='OUT' ORDER BY unit_key`
	return dashboardRows(ctx, r.db, query, func(rows *sql.Rows, unit *string) error {
		return rows.Scan(unit)
	}, p.From, p.Until)
}

type DashboardStockProduct struct {
	ID      int64           `json:"id"`
	SKU     string          `json:"sku"`
	Name    string          `json:"name"`
	Current models.Quantity `json:"current"`
	Minimum models.Quantity `json:"minimum"`
	Unit    string          `json:"unit"`
}

func (r *DashboardRepository) Stock(ctx context.Context, empty bool, page int) (DashboardPage[DashboardStockProduct], error) {
	condition := lowStockCondition
	if empty {
		condition = outOfStockCondition
	}
	query := `SELECT p.id, p.sku, p.name, p.current_stock, p.minimum_stock, p.unit
        FROM products p WHERE ` + condition + `
        ORDER BY p.current_stock, p.id LIMIT ? OFFSET ?`
	items, err := dashboardRows(ctx, r.db, query, func(rows *sql.Rows, item *DashboardStockProduct) error {
		return rows.Scan(&item.ID, &item.SKU, &item.Name, &item.Current, &item.Minimum, &item.Unit)
	}, DashboardPageSize+1, (page-1)*DashboardPageSize)
	return dashboardPage(items), err
}

type DashboardTransaction struct {
	ID      int64  `json:"id"`
	Number  string `json:"number"`
	Date    string `json:"date"`
	Type    string `json:"type"`
	Partner string `json:"partner"`
	Items   int64  `json:"items"`
	Total   int64  `json:"total"`
	Status  string `json:"status"`
}

func (r *DashboardRepository) Transactions(ctx context.Context, p DashboardPeriod, page int) (DashboardPage[DashboardTransaction], error) {
	const query = `
        WITH recent AS (
            SELECT * FROM transactions WHERE transaction_date>=? AND transaction_date<?
            ORDER BY transaction_date DESC, id DESC LIMIT ? OFFSET ?
        )
        SELECT t.id, t.transaction_number, t.transaction_date, t.transaction_type,
            CASE WHEN t.transaction_type='IN' THEN COALESCE(NULLIF(s.company_name,''),s.name,'')
                 ELSE COALESCE(NULLIF(c.company_name,''),c.name,'') END,
            COUNT(i.id), COALESCE(SUM(i.subtotal),0), t.status
        FROM recent t LEFT JOIN customers c ON t.customer_id=c.id
        LEFT JOIN suppliers s ON t.supplier_id=s.id LEFT JOIN transaction_items i ON t.id=i.transaction_id
        GROUP BY t.id ORDER BY t.transaction_date DESC, t.id DESC`
	items, err := dashboardRows(ctx, r.db, query, func(rows *sql.Rows, item *DashboardTransaction) error {
		return rows.Scan(&item.ID, &item.Number, &item.Date, &item.Type, &item.Partner, &item.Items, &item.Total, &item.Status)
	}, p.From, p.Until, DashboardPageSize+1, (page-1)*DashboardPageSize)
	return dashboardPage(items), err
}

func dashboardRows[T any](ctx context.Context, db *sql.DB, query string, scan func(*sql.Rows, *T) error, args ...any) ([]T, error) {
	stmt, err := db.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	rows, err := stmt.QueryContext(ctx, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]T, 0)
	for rows.Next() {
		var item T
		if err := scan(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func dashboardPage[T any](items []T) DashboardPage[T] {
	result := DashboardPage[T]{Items: items, HasNext: len(items) > DashboardPageSize}
	if result.HasNext {
		result.Items = items[:DashboardPageSize]
	}
	return result
}
