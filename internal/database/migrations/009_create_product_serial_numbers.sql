-- Migration 009: Tabel product_serial_numbers untuk penelusuran nomor seri unit instrumentasi/valve bernilai tinggi
CREATE TABLE IF NOT EXISTS product_serial_numbers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    product_id INTEGER NOT NULL,
    serial_number TEXT NOT NULL UNIQUE CHECK (length(trim(serial_number)) > 0),
    status TEXT NOT NULL DEFAULT 'AVAILABLE' CHECK (status IN ('AVAILABLE', 'RESERVED', 'SOLD', 'RETURNED', 'DAMAGED')),
    transaction_item_id INTEGER NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    FOREIGN KEY (transaction_item_id) REFERENCES transaction_items(id) ON DELETE SET NULL ON UPDATE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_product_serial_numbers_serial_number ON product_serial_numbers(serial_number);
CREATE INDEX IF NOT EXISTS idx_product_serial_numbers_product_id ON product_serial_numbers(product_id);
CREATE INDEX IF NOT EXISTS idx_product_serial_numbers_status ON product_serial_numbers(status);
CREATE INDEX IF NOT EXISTS idx_product_serial_numbers_transaction_item_id ON product_serial_numbers(transaction_item_id);
