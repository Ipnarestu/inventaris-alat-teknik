-- Migration 010: Konversi seluruh kolom kuantitas ke representasi Fixed-Point INTEGER (Skala 1.000)
-- Contoh: 1 unit = 1000, 2.5 meter = 2500, 3.75 meter = 3750, 0.125 = 125.
-- Mempertahankan seluruh foreign key, index, CHECK constraint, trigger snapshot,
-- serta mempertahankan aturan global UNIQUE(serial_number) pada product_serial_numbers.

-- 1. Pemeriksaan Pra-Migrasi terhadap potensi overflow int64 (batas maksimum sebelum dikali 1000: 9223372036854775)
CREATE TEMP TABLE _migration_010_guard (id INTEGER PRIMARY KEY);

CREATE TEMP TRIGGER _trg_migration_010_overflow_guard
BEFORE INSERT ON _migration_010_guard
BEGIN
    SELECT CASE
        WHEN EXISTS (
            SELECT 1 FROM products
            WHERE current_stock > 9223372036854775 OR minimum_stock > 9223372036854775
               OR current_stock < 0 OR minimum_stock < 0
        ) THEN RAISE(ABORT, 'migration 010 gagal: potensi overflow atau nilai negatif pada kuantitas tabel products')
        WHEN EXISTS (
            SELECT 1 FROM transaction_items
            WHERE quantity > 9223372036854775 OR quantity <= 0
        ) THEN RAISE(ABORT, 'migration 010 gagal: potensi overflow atau nilai tidak valid pada kuantitas tabel transaction_items')
        WHEN EXISTS (
            SELECT 1 FROM stock_logs
            WHERE quantity > 9223372036854775
               OR stock_before > 9223372036854775
               OR stock_after > 9223372036854775
               OR quantity <= 0
               OR stock_before < 0
               OR stock_after < 0
        ) THEN RAISE(ABORT, 'migration 010 gagal: potensi overflow atau nilai tidak valid pada kuantitas tabel stock_logs')
    END;
END;

INSERT INTO _migration_010_guard DEFAULT VALUES;

DROP TRIGGER _trg_migration_010_overflow_guard;
DROP TABLE _migration_010_guard;

-- 2. Konversi proporsional data lama (new_value = old_value * 1000)
UPDATE products
SET
    current_stock = current_stock * 1000,
    minimum_stock = minimum_stock * 1000;

UPDATE transaction_items
SET
    quantity = quantity * 1000;

UPDATE stock_logs
SET
    quantity = quantity * 1000,
    stock_before = stock_before * 1000,
    stock_after = stock_after * 1000;
