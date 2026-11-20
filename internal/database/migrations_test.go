package database_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"alatteknik/internal/database"
	"alatteknik/internal/models"
	"alatteknik/internal/repository"
)

func TestDatabaseMigrationsAndIntegrity(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "data", "inventory_test.db")

	// 1. Database baru berhasil dibuat
	db, err := database.NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("[Skenario 1] Gagal membuat database baru: %v", err)
	}
	defer func() {
		if closeErr := database.Close(db); closeErr != nil {
			t.Errorf("Gagal menutup database: %v", closeErr)
		}
	}()

	// 2. Seluruh migration berhasil dijalankan
	if err := database.RunMigrations(ctx, db); err != nil {
		t.Fatalf("[Skenario 2] Gagal menjalankan migration pertama kali: %v", err)
	}

	// 3. Migration kedua kali tidak membuat duplikasi (idempoten)
	if err := database.RunMigrations(ctx, db); err != nil {
		t.Fatalf("[Skenario 3] Gagal menjalankan migration kedua kali: %v", err)
	}

	// 4. Versi migration tercatat dengan benar (10 migrasi: 001 s.d. 010)
	version, records, err := database.GetCurrentMigrationVersion(ctx, db)
	if err != nil {
		t.Fatalf("[Skenario 4] Gagal membaca versi migration: %v", err)
	}
	if version != 10 || len(records) != 10 {
		t.Fatalf("[Skenario 4] Diharapkan versi 10 dan 10 record migrasi, aktual version=%d len=%d", version, len(records))
	}

	// 5, 6, 7. Seluruh tabel, index, trigger, foreign key, dan global UNIQUE(serial_number) aktif
	report, err := database.VerifySchemaObjects(ctx, db)
	if err != nil {
		t.Fatalf("[Skenario 5-7] Verifikasi skema gagal: %v (Report: %+v)", err, report)
	}
	if !report.ForeignKeysActive {
		t.Fatal("[Skenario 6] Foreign keys tidak aktif")
	}
	if !report.GlobalUniqueSerialCheck {
		t.Fatal("[Skenario Serial] Constraint global UNIQUE(serial_number) tidak terdeteksi")
	}

	// Persiapan data master dasar
	resUser, err := db.ExecContext(
		ctx,
		`INSERT INTO users (name, username, password_hash, role) VALUES ('Administrator', 'admin_utama', '$2a$12$hash_aman_contoh', 'admin');`,
	)
	if err != nil {
		t.Fatalf("Gagal membuat user awal: %v", err)
	}
	userID, _ := resUser.LastInsertId()

	resCat, err := db.ExecContext(
		ctx,
		`INSERT INTO categories (name, description) VALUES ('Flowmeter & Piping', 'Alat ukur aliran dan perpipaan');`,
	)
	if err != nil {
		t.Fatalf("Gagal membuat kategori awal: %v", err)
	}
	catID, _ := resCat.LastInsertId()

	resBrand, err := db.ExecContext(
		ctx,
		`INSERT INTO brands (name, description) VALUES ('Tokico', 'Merek instrumentasi flowmeter');`,
	)
	if err != nil {
		t.Fatalf("Gagal membuat brand awal: %v", err)
	}
	brandID, _ := resBrand.LastInsertId()

	// Produk 1: Flowmeter (Serialized, stok awal 10 unit = 10000)
	resProd1, err := db.ExecContext(
		ctx,
		`INSERT INTO products (
			sku, name, category_id, brand_id, size, material, technical_specs,
			unit, current_stock, minimum_stock, selling_price, is_serialized
		) VALUES (
			'FLW-TKC-DN50', 'Flowmeter Gear Tokico 2 Inch', ?, ?, 'DN50 (2")', 'Cast Iron',
			'JIS 10K, Max 10 Bar', 'UNIT', 10000, 2000, 12500000, 1
		);`,
		catID, brandID,
	)
	if err != nil {
		t.Fatalf("Gagal membuat produk 1: %v", err)
	}
	product1ID, _ := resProd1.LastInsertId()

	// Produk 2: Pipa Stainless (Non-serialized, mendukung desimal meter, stok awal 10.000 = 10 meter)
	resProd2, err := db.ExecContext(
		ctx,
		`INSERT INTO products (
			sku, name, category_id, brand_id, size, material, technical_specs,
			unit, current_stock, minimum_stock, selling_price, is_serialized
		) VALUES (
			'PIP-SS304-DN25', 'Pipa Seamless SS304 1 Inch', ?, ?, 'DN25 (1")', 'SS304',
			'SCH 40 ASME B36.19', 'METER', 10000, 2500, 185000, 0
		);`,
		catID, brandID,
	)
	if err != nil {
		t.Fatalf("Gagal membuat produk 2: %v", err)
	}
	product2ID, _ := resProd2.LastInsertId()

	// 8. SKU duplikat ditolak
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO products (sku, name, unit, selling_price) VALUES ('FLW-TKC-DN50', 'Produk Duplikat', 'UNIT', 100000);`,
	)
	if err == nil {
		t.Fatal("[Skenario 8] SKU duplikat seharusnya ditolak oleh UNIQUE constraint")
	}

	// 9. Username duplikat ditolak
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO users (name, username, password_hash, role) VALUES ('User Lain', 'admin_utama', '$2a$12$hash_lain', 'gudang');`,
	)
	if err == nil {
		t.Fatal("[Skenario 9] Username duplikat seharusnya ditolak oleh UNIQUE constraint")
	}

	// 10. Pengujian Serial Number (Unik Global)
	// 10a. Serial number unik diterima
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO product_serial_numbers (product_id, serial_number, status) VALUES (?, 'SN-TKC-2026-0001', 'AVAILABLE');`,
		product1ID,
	)
	if err != nil {
		t.Fatalf("[Skenario 10a] Gagal memasukkan serial number unik: %v", err)
	}

	// 10b. Duplikasi serial number pada product_id yang sama ditolak
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO product_serial_numbers (product_id, serial_number, status) VALUES (?, 'SN-TKC-2026-0001', 'AVAILABLE');`,
		product1ID,
	)
	if err == nil {
		t.Fatal("[Skenario 10b] Serial number duplikat pada produk yang sama seharusnya ditolak")
	}

	// 10c. Duplikasi serial number pada product_id BERBEDA juga ditolak (Global UNIQUE)
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO product_serial_numbers (product_id, serial_number, status) VALUES (?, 'SN-TKC-2026-0001', 'AVAILABLE');`,
		product2ID,
	)
	if err == nil {
		t.Fatal("[Skenario 10c] Serial number duplikat pada product_id berbeda seharusnya ditolak oleh global UNIQUE(serial_number)")
	}

	// 10d. Serial number kosong atau spasi ditolak
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO product_serial_numbers (product_id, serial_number, status) VALUES (?, '   ', 'AVAILABLE');`,
		product1ID,
	)
	if err == nil {
		t.Fatal("[Skenario 10d] Serial number berisi spasi kosong seharusnya ditolak")
	}

	// 11. Harga negatif ditolak
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO products (sku, name, unit, selling_price) VALUES ('VLV-NEG-01', 'Valve Harga Negatif', 'UNIT', -50000);`,
	)
	if err == nil {
		t.Fatal("[Skenario 11] Harga negatif pada products seharusnya ditolak oleh CHECK constraint")
	}

	// Buat transaksi valid
	resTx, err := db.ExecContext(
		ctx,
		`INSERT INTO transactions (transaction_number, transaction_type, status, created_by)
		 VALUES ('TRX-IN-202611-0001', 'IN', 'COMPLETED', ?);`,
		userID,
	)
	if err != nil {
		t.Fatalf("Gagal membuat transaksi: %v", err)
	}
	txID, _ := resTx.LastInsertId()

	// 12. Quantity nol atau negatif ditolak
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO transaction_items (transaction_id, product_id, quantity, unit, unit_price, subtotal)
		 VALUES (?, ?, 0, 'METER', 185000, 0);`,
		txID, product2ID,
	)
	if err == nil {
		t.Fatal("[Skenario 12a] Quantity 0 pada transaction_items seharusnya ditolak")
	}
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO transaction_items (transaction_id, product_id, quantity, unit, unit_price, subtotal)
		 VALUES (?, ?, -2500, 'METER', 185000, 0);`,
		txID, product2ID,
	)
	if err == nil {
		t.Fatal("[Skenario 12b] Quantity negatif pada transaction_items seharusnya ditolak")
	}

	// 13. Foreign key invalid ditolak
	_, err = db.ExecContext(
		ctx,
		`INSERT INTO products (sku, name, category_id, unit, selling_price)
		 VALUES ('INV-FK-01', 'Produk Kategori Invalid', 999999, 'UNIT', 100000);`,
	)
	if err == nil {
		t.Fatal("[Skenario 13] Foreign key category_id yang tidak ada seharusnya ditolak")
	}

	// Masukkan transaction_item dengan kuantitas desimal 2.5 meter (2500)
	qtyIn, _ := models.ParseQuantity("2.5")
	resItem, err := db.ExecContext(
		ctx,
		`INSERT INTO transaction_items (transaction_id, product_id, quantity, unit, unit_price, subtotal)
		 VALUES (?, ?, ?, 'METER', 185000, 462500);`,
		txID, product2ID, qtyIn,
	)
	if err != nil {
		t.Fatalf("Gagal memasukkan transaction_item desimal valid: %v", err)
	}
	itemID, _ := resItem.LastInsertId()

	// 14. Penghapusan produk yang memiliki histori transaksi ditolak
	_, err = db.ExecContext(ctx, `DELETE FROM products WHERE id = ?;`, product2ID)
	if err == nil {
		t.Fatal("[Skenario 14] Penghapusan produk yang sudah memiliki histori transaksi seharusnya ditolak")
	}

	// Pengujian Mutasi Stok Desimal Fixed-Point (Bagian 5 & 8)
	// Stok awal product2ID = 10.000 (10000)
	// Barang masuk = 2.500 (2500) -> Stok akhir harus 12.500 (12500)
	logIn, err := repository.RecordAtomicStockMovement(ctx, db, repository.StockMovementInput{
		ProductID:         product2ID,
		TransactionID:     &txID,
		TransactionItemID: &itemID,
		MovementType:      models.MovementTypeIn,
		Quantity:          qtyIn, // 2500 (2.5m)
		Notes:             "Barang masuk pipa 2.5 meter",
		CreatedBy:         userID,
	})
	if err != nil {
		t.Fatalf("Mutasi IN desimal gagal: %v", err)
	}
	if logIn.StockBefore != 10000 || logIn.StockAfter != 12500 || logIn.StockAfter.String() != "12.5" {
		t.Fatalf("Stok setelah IN 2.5 salah: before=%d after=%d (%s)", logIn.StockBefore, logIn.StockAfter, logIn.StockAfter.String())
	}

	// Barang keluar = 3.750 (3750) -> Stok akhir harus 8.750 (8750 = "8.75")
	qtyOut, _ := models.ParseQuantity("3.75")
	logOut, err := repository.RecordAtomicStockMovement(ctx, db, repository.StockMovementInput{
		ProductID:    product2ID,
		MovementType: models.MovementTypeOut,
		Quantity:     qtyOut, // 3750 (3.75m)
		Notes:        "Barang keluar pipa 3.75 meter",
		CreatedBy:    userID,
	})
	if err != nil {
		t.Fatalf("Mutasi OUT desimal gagal: %v", err)
	}
	if logOut.StockBefore != 12500 || logOut.StockAfter != 8750 || logOut.StockAfter.String() != "8.75" {
		t.Fatalf("Stok setelah OUT 3.75 salah: before=%d after=%d (%s)", logOut.StockBefore, logOut.StockAfter, logOut.StockAfter.String())
	}

	// OUT melebihi stok tersedia (stok 8.75, minta 9.0) -> ditolak dan rollback
	qtyExcess, _ := models.ParseQuantity("9")
	_, err = repository.RecordAtomicStockMovement(ctx, db, repository.StockMovementInput{
		ProductID:    product2ID,
		MovementType: models.MovementTypeOut,
		Quantity:     qtyExcess,
		Notes:        "Percobaan pengeluaran melebihi stok",
		CreatedBy:    userID,
	})
	if err == nil {
		t.Fatal("Pengeluaran melebihi stok tersedia seharusnya ditolak")
	}

	// Verifikasi stok produk di tabel products tetap 8750 ("8.75")
	var currentStock models.Quantity
	if err := db.QueryRowContext(ctx, `SELECT current_stock FROM products WHERE id = ?;`, product2ID).Scan(&currentStock); err != nil {
		t.Fatalf("Gagal membaca current_stock: %v", err)
	}
	if currentStock != 8750 {
		t.Fatalf("Stok berubah setelah transaksi gagal! Diharapkan 8750, aktual %d", currentStock)
	}

	// Pengujian perhitungan berulang (50 kali +0.125 dan -0.125) tanpa kehilangan presisi
	stepQty, _ := models.ParseQuantity("0.125") // 125
	for i := 0; i < 50; i++ {
		if _, err := repository.RecordAtomicStockMovement(ctx, db, repository.StockMovementInput{
			ProductID:    product2ID,
			MovementType: models.MovementTypeIn,
			Quantity:     stepQty,
			Notes:        "Iterasi tambah 0.125",
			CreatedBy:    userID,
		}); err != nil {
			t.Fatalf("Gagal pada iterasi IN ke-%d: %v", i, err)
		}
		if _, err := repository.RecordAtomicStockMovement(ctx, db, repository.StockMovementInput{
			ProductID:    product2ID,
			MovementType: models.MovementTypeOut,
			Quantity:     stepQty,
			Notes:        "Iterasi kurang 0.125",
			CreatedBy:    userID,
		}); err != nil {
			t.Fatalf("Gagal pada iterasi OUT ke-%d: %v", i, err)
		}
	}

	if err := db.QueryRowContext(ctx, `SELECT current_stock FROM products WHERE id = ?;`, product2ID).Scan(&currentStock); err != nil {
		t.Fatalf("Gagal membaca current_stock pasca iterasi: %v", err)
	}
	if currentStock != 8750 || currentStock.String() != "8.75" {
		t.Fatalf("Kehilangan presisi pada perhitungan berulang! Diharapkan 8750 (8.75), aktual %d (%s)", currentStock, currentStock.String())
	}
}

func TestLegacyDataProportionalConversionAndBackup(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "data", "legacy_v9.db")
	backupPath := filepath.Join(tempDir, "backup", "legacy_v9_backup.db")

	db, err := database.NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("Gagal membuka database: %v", err)
	}
	defer func() { _ = database.Close(db) }()

	// Siapkan database pada kondisi versi 009 (sebelum migration 010) dengan membaca file 001..009
	migrationsDir := "migrations"
	subFS := fstest.MapFS{}
	names := []string{
		"001_create_users.sql",
		"002_create_categories.sql",
		"003_create_brands.sql",
		"004_create_products.sql",
		"005_create_customers_suppliers.sql",
		"006_create_transactions.sql",
		"007_create_transaction_items.sql",
		"008_create_stock_logs.sql",
		"009_create_product_serial_numbers.sql",
	}
	for _, name := range names {
		raw, readErr := os.ReadFile(filepath.Join("migrations", name))
		if readErr != nil {
			t.Fatalf("Gagal membaca file migrasi %s: %v", name, readErr)
		}
		subFS[migrationsDir+"/"+name] = &fstest.MapFile{Data: raw}
	}

	if err := database.RunMigrationsFromFS(ctx, db, subFS, migrationsDir); err != nil {
		t.Fatalf("Gagal menjalankan migrasi 001..009: %v", err)
	}

	// Masukkan data lama (belum dikali 1000): stok = 10, minimum_stock = 2, item quantity = 4
	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, name, username, password_hash, role) VALUES (1, 'Admin Lama', 'admin_v9', '$2a$12$hash', 'admin');
		INSERT INTO products (id, sku, name, unit, current_stock, minimum_stock, selling_price)
		VALUES (1, 'VLV-BALL-1IN', 'Ball Valve 1 Inch SS316', 'UNIT', 10, 2, 350000);
		INSERT INTO transactions (id, transaction_number, transaction_type, status, created_by)
		VALUES (1, 'TRX-OLD-001', 'IN', 'COMPLETED', 1);
		INSERT INTO transaction_items (id, transaction_id, product_id, quantity, unit, unit_price, subtotal)
		VALUES (1, 1, 1, 4, 'UNIT', 350000, 1400000);
		INSERT INTO stock_logs (id, product_id, transaction_id, transaction_item_id, movement_type, quantity, stock_before, stock_after, created_by)
		VALUES (1, 1, 1, 1, 'IN', 4, 6, 10, 1);
	`)
	if err != nil {
		t.Fatalf("Gagal menyiapkan data lama v9: %v", err)
	}

	// Buat backup terverifikasi menggunakan VACUUM INTO sebelum menjalankan migration 010
	if err := database.CreateVerifiedBackup(ctx, db, backupPath); err != nil {
		t.Fatalf("Gagal membuat backup terverifikasi: %v", err)
	}

	// Jalankan seluruh migrasi (termasuk 010_scale_quantities_fixed_point.sql)
	if err := database.RunMigrations(ctx, db); err != nil {
		t.Fatalf("Gagal menjalankan migrasi 010 pada database lama: %v", err)
	}

	// Pastikan nilai data lama telah dikonversi proporsional (old_value * 1000)
	var curStock, minStock models.Quantity
	if err := db.QueryRowContext(ctx, `SELECT current_stock, minimum_stock FROM products WHERE id = 1;`).Scan(&curStock, &minStock); err != nil {
		t.Fatalf("Gagal membaca produk setelah migrasi 010: %v", err)
	}
	if curStock != 10000 || minStock != 2000 {
		t.Fatalf("Konversi products gagal: diharapkan current_stock=10000 min_stock=2000, aktual %d dan %d", curStock, minStock)
	}

	var itemQty models.Quantity
	if err := db.QueryRowContext(ctx, `SELECT quantity FROM transaction_items WHERE id = 1;`).Scan(&itemQty); err != nil {
		t.Fatalf("Gagal membaca transaction_items setelah migrasi 010: %v", err)
	}
	if itemQty != 4000 {
		t.Fatalf("Konversi transaction_items.quantity gagal: diharapkan 4000, aktual %d", itemQty)
	}

	var logQty, logBefore, logAfter models.Quantity
	if err := db.QueryRowContext(ctx, `SELECT quantity, stock_before, stock_after FROM stock_logs WHERE id = 1;`).Scan(&logQty, &logBefore, &logAfter); err != nil {
		t.Fatalf("Gagal membaca stock_logs setelah migrasi 010: %v", err)
	}
	if logQty != 4000 || logBefore != 6000 || logAfter != 10000 {
		t.Fatalf("Konversi stock_logs gagal: diharapkan 4000/6000/10000, aktual %d/%d/%d", logQty, logBefore, logAfter)
	}

	// Pastikan menjalankan RunMigrations lagi tidak menggandakan nilai (tetap 10000, bukan 10000000)
	if err := database.RunMigrations(ctx, db); err != nil {
		t.Fatalf("RunMigrations ulang gagal: %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT current_stock FROM products WHERE id = 1;`).Scan(&curStock); err != nil {
		t.Fatal(err)
	}
	if curStock != 10000 {
		t.Fatalf("Migrasi 010 berjalan lebih dari sekali! current_stock menjadi %d", curStock)
	}
}

func TestFailedMigrationRollbackAtomicity(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "data", "rollback_test.db")

	db, err := database.NewSQLite(dbPath)
	if err != nil {
		t.Fatalf("Gagal membuat database: %v", err)
	}
	defer func() { _ = database.Close(db) }()

	brokenFS := fstest.MapFS{
		"migrations/001_valid_table.sql": &fstest.MapFile{
			Data: []byte(`CREATE TABLE valid_table (id INTEGER PRIMARY KEY, name TEXT NOT NULL);`),
		},
		"migrations/002_broken_migration.sql": &fstest.MapFile{
			Data: []byte(`
				CREATE TABLE half_baked_table (id INTEGER PRIMARY KEY);
				THIS IS INVALID SQL SYNTAX THAT MUST FAIL AND ROLLBACK;
			`),
		},
	}

	err = database.RunMigrationsFromFS(ctx, db, brokenFS, "migrations")
	if err == nil {
		t.Fatal("[Skenario 16] Migrasi yang rusak seharusnya gagal dan mengembalikan error")
	}

	version, records, err := database.GetCurrentMigrationVersion(ctx, db)
	if err != nil {
		t.Fatalf("Gagal membaca versi migrasi setelah rollback: %v", err)
	}
	if version != 1 || len(records) != 1 {
		t.Fatalf("[Skenario 16] Diharapkan versi tetap 1 setelah rollback, aktual version=%d len=%d", version, len(records))
	}

	var tableCount int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'half_baked_table';`,
	).Scan(&tableCount); err != nil {
		t.Fatalf("Gagal memeriksa sqlite_master: %v", err)
	}
	if tableCount != 0 {
		t.Fatal("[Skenario 16] Tabel half_baked_table seharusnya ikut ter-rollback dan tidak tertinggal di skema")
	}
}
