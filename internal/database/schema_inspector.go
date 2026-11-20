package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RequiredTables adalah daftar seluruh tabel wajib pada skema inventaris alat teknik.
var RequiredTables = []string{
	"schema_migrations",
	"users",
	"categories",
	"brands",
	"products",
	"customers",
	"suppliers",
	"transactions",
	"transaction_items",
	"stock_logs",
	"product_serial_numbers",
}

// RequiredIndexes adalah daftar seluruh index wajib yang harus tersedia di database.
var RequiredIndexes = []string{
	"idx_users_username",
	"idx_users_role",
	"idx_categories_name",
	"idx_brands_name",
	"idx_products_sku",
	"idx_products_name",
	"idx_products_category_id",
	"idx_products_brand_id",
	"idx_customers_code",
	"idx_suppliers_code",
	"idx_transactions_transaction_number",
	"idx_transactions_transaction_date",
	"idx_transactions_transaction_type",
	"idx_transactions_status",
	"idx_transaction_items_transaction_id",
	"idx_transaction_items_product_id",
	"idx_stock_logs_product_id",
	"idx_stock_logs_created_at",
	"idx_product_serial_numbers_serial_number",
	"idx_product_serial_numbers_product_id",
	"idx_product_serial_numbers_status",
}

// RequiredTriggers adalah daftar trigger wajib pada database.
var RequiredTriggers = []string{
	"trg_transaction_items_snapshot",
}

// SchemaVerificationReport merangkum hasil pemeriksaan integritas skema database.
type SchemaVerificationReport struct {
	IntegrityResult         string   `json:"integrity_result"`
	ForeignKeysActive       bool     `json:"foreign_keys_active"`
	GlobalUniqueSerialCheck bool     `json:"global_unique_serial_check"`
	CurrentVersion          int      `json:"current_version"`
	TablesFound             []string `json:"tables_found"`
	MissingTables           []string `json:"missing_tables,omitempty"`
	IndexesFound            []string `json:"indexes_found"`
	MissingIndexes          []string `json:"missing_indexes,omitempty"`
	TriggersFound           []string `json:"triggers_found"`
	MissingTriggers         []string `json:"missing_triggers,omitempty"`
}

// CheckIntegrity menjalankan PRAGMA integrity_check dan PRAGMA foreign_key_check.
func CheckIntegrity(ctx context.Context, db *sql.DB) error {
	var integrityResult string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check;").Scan(&integrityResult); err != nil {
		return fmt.Errorf("gagal menjalankan PRAGMA integrity_check: %w", err)
	}
	if !strings.EqualFold(integrityResult, "ok") {
		return fmt.Errorf("integritas database bermasalah: %s", integrityResult)
	}

	rows, err := db.QueryContext(ctx, "PRAGMA foreign_key_check;")
	if err != nil {
		return fmt.Errorf("gagal menjalankan PRAGMA foreign_key_check: %w", err)
	}
	defer rows.Close()

	if rows.Next() {
		var table, parent string
		var rowid, fkid sql.NullInt64
		_ = rows.Scan(&table, &rowid, &parent, &fkid)
		return fmt.Errorf("ditemukan pelanggaran foreign key pada tabel %q terhadap %q", table, parent)
	}

	return rows.Err()
}

// CheckForeignKeysEnabled memeriksa apakah PRAGMA foreign_keys bernilai 1 (ON).
func CheckForeignKeysEnabled(ctx context.Context, db *sql.DB) (bool, error) {
	var fk int
	if err := db.QueryRowContext(ctx, "PRAGMA foreign_keys;").Scan(&fk); err != nil {
		return false, fmt.Errorf("gagal memeriksa PRAGMA foreign_keys: %w", err)
	}
	return fk == 1, nil
}

// VerifyGlobalUniqueSerialConstraint memastikan tabel product_serial_numbers memiliki
// constraint UNIQUE secara global pada kolom tunggal serial_number (bukan komposit).
func VerifyGlobalUniqueSerialConstraint(ctx context.Context, db *sql.DB) (bool, error) {
	rows, err := db.QueryContext(ctx, "PRAGMA index_list('product_serial_numbers');")
	if err != nil {
		return false, fmt.Errorf("gagal memeriksa index_list product_serial_numbers: %w", err)
	}
	defer rows.Close()

	var uniqueIndexNames []string
	for rows.Next() {
		var seq, unique, partial int
		var name, origin string
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			return false, err
		}
		if unique == 1 {
			uniqueIndexNames = append(uniqueIndexNames, name)
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}

	for _, idxName := range uniqueIndexNames {
		cols, err := getIndexColumns(ctx, db, idxName)
		if err != nil {
			return false, err
		}
		if len(cols) == 1 && cols[0] == "serial_number" {
			return true, nil
		}
	}

	return false, nil
}

func getIndexColumns(ctx context.Context, db *sql.DB, indexName string) ([]string, error) {
	// indexName berasal dari sqlite_master / pragma internal
	escaped := strings.ReplaceAll(indexName, "'", "''")
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA index_info('%s');", escaped))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cols []string
	for rows.Next() {
		var seqno, cid int
		var name string
		if err := rows.Scan(&seqno, &cid, &name); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

// VerifySchemaObjects memeriksa keberadaan seluruh tabel, index, trigger, constraint UNIQUE(serial_number),
// foreign key, dan integritas database.
func VerifySchemaObjects(ctx context.Context, db *sql.DB) (*SchemaVerificationReport, error) {
	if err := CheckIntegrity(ctx, db); err != nil {
		return nil, err
	}

	fkActive, err := CheckForeignKeysEnabled(ctx, db)
	if err != nil {
		return nil, err
	}
	if !fkActive {
		return nil, fmt.Errorf("PRAGMA foreign_keys tidak aktif")
	}

	version, _, err := GetCurrentMigrationVersion(ctx, db)
	if err != nil {
		return nil, err
	}

	existingTables, err := listSqliteMasterNames(ctx, db, "table")
	if err != nil {
		return nil, err
	}

	existingIndexes, err := listSqliteMasterNames(ctx, db, "index")
	if err != nil {
		return nil, err
	}

	existingTriggers, err := listSqliteMasterNames(ctx, db, "trigger")
	if err != nil {
		return nil, err
	}

	globalUniqueSerial, err := VerifyGlobalUniqueSerialConstraint(ctx, db)
	if err != nil {
		return nil, err
	}

	report := &SchemaVerificationReport{
		IntegrityResult:         "ok",
		ForeignKeysActive:       fkActive,
		GlobalUniqueSerialCheck: globalUniqueSerial,
		CurrentVersion:          version,
	}

	for _, reqTable := range RequiredTables {
		if existingTables[reqTable] {
			report.TablesFound = append(report.TablesFound, reqTable)
		} else {
			report.MissingTables = append(report.MissingTables, reqTable)
		}
	}

	for _, reqIndex := range RequiredIndexes {
		if existingIndexes[reqIndex] {
			report.IndexesFound = append(report.IndexesFound, reqIndex)
		} else {
			report.MissingIndexes = append(report.MissingIndexes, reqIndex)
		}
	}

	for _, reqTrigger := range RequiredTriggers {
		if existingTriggers[reqTrigger] {
			report.TriggersFound = append(report.TriggersFound, reqTrigger)
		} else {
			report.MissingTriggers = append(report.MissingTriggers, reqTrigger)
		}
	}

	if len(report.MissingTables) > 0 {
		return report, fmt.Errorf("tabel wajib belum tersedia: %s", strings.Join(report.MissingTables, ", "))
	}
	if len(report.MissingIndexes) > 0 {
		return report, fmt.Errorf("index wajib belum tersedia: %s", strings.Join(report.MissingIndexes, ", "))
	}
	if len(report.MissingTriggers) > 0 {
		return report, fmt.Errorf("trigger wajib belum tersedia: %s", strings.Join(report.MissingTriggers, ", "))
	}
	if !report.GlobalUniqueSerialCheck {
		return report, fmt.Errorf("constraint global UNIQUE(serial_number) pada product_serial_numbers tidak ditemukan")
	}

	return report, nil
}

// CreateVerifiedBackup membuat salinan backup database yang aman saat WAL aktif menggunakan
// mekanisme SQLite `VACUUM INTO` dan memverifikasi integritas file hasil backup.
func CreateVerifiedBackup(ctx context.Context, db *sql.DB, backupPath string) error {
	if strings.TrimSpace(backupPath) == "" {
		return fmt.Errorf("path backup tidak boleh kosong")
	}

	absPath, err := filepath.Abs(backupPath)
	if err != nil {
		return fmt.Errorf("gagal meresolusi path backup: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori backup: %w", err)
	}

	// Jika file tujuan sudah ada dari proses gagal sebelumnya, hapus terlebih dahulu
	_ = os.Remove(absPath)

	escapedPath := strings.ReplaceAll(filepath.ToSlash(absPath), "'", "''")
	if _, err := db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s';", escapedPath)); err != nil {
		return fmt.Errorf("VACUUM INTO gagal: %w", err)
	}

	// Buka file backup dan verifikasi integritasnya
	backupDB, err := NewSQLite(absPath)
	if err != nil {
		return fmt.Errorf("gagal membuka file backup untuk verifikasi: %w", err)
	}
	defer func() {
		_ = Close(backupDB)
	}()

	if err := CheckIntegrity(ctx, backupDB); err != nil {
		return fmt.Errorf("verifikasi integritas file backup gagal: %w", err)
	}

	return nil
}

func listSqliteMasterNames(ctx context.Context, db *sql.DB, objType string) (map[string]bool, error) {
	rows, err := db.QueryContext(
		ctx,
		`SELECT name FROM sqlite_master WHERE type = ?;`,
		objType,
	)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca sqlite_master untuk tipe %s: %w", objType, err)
	}
	defer rows.Close()

	result := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		result[name] = true
	}
	return result, rows.Err()
}
