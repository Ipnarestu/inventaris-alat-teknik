-- Migration 007: Tabel transaction_items dengan snapshot data produk untuk integritas dokumen historis
CREATE TABLE IF NOT EXISTS transaction_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    transaction_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    product_sku TEXT NOT NULL DEFAULT '',
    product_name TEXT NOT NULL DEFAULT '',
    product_size TEXT NOT NULL DEFAULT '',
    product_brand TEXT NOT NULL DEFAULT '',
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit TEXT NOT NULL DEFAULT 'UNIT' CHECK (length(trim(unit)) > 0),
    unit_price INTEGER NOT NULL DEFAULT 0 CHECK (unit_price >= 0),
    subtotal INTEGER NOT NULL DEFAULT 0 CHECK (subtotal >= 0),
    notes TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE RESTRICT ON UPDATE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_transaction_items_transaction_id ON transaction_items(transaction_id);
CREATE INDEX IF NOT EXISTS idx_transaction_items_product_id ON transaction_items(product_id);

-- Trigger untuk mengisi otomatis kolom snapshot produk apabila tidak dikirim secara eksplisit saat INSERT
CREATE TRIGGER IF NOT EXISTS trg_transaction_items_snapshot
AFTER INSERT ON transaction_items
FOR EACH ROW
WHEN NEW.product_sku = '' OR NEW.product_name = ''
BEGIN
    UPDATE transaction_items
    SET
        product_sku = CASE WHEN NEW.product_sku = '' THEN COALESCE((SELECT sku FROM products WHERE id = NEW.product_id), '') ELSE NEW.product_sku END,
        product_name = CASE WHEN NEW.product_name = '' THEN COALESCE((SELECT name FROM products WHERE id = NEW.product_id), '') ELSE NEW.product_name END,
        product_size = CASE WHEN NEW.product_size = '' THEN COALESCE((SELECT size FROM products WHERE id = NEW.product_id), '') ELSE NEW.product_size END,
        product_brand = CASE WHEN NEW.product_brand = '' THEN COALESCE((SELECT b.name FROM products p LEFT JOIN brands b ON b.id = p.brand_id WHERE p.id = NEW.product_id), '') ELSE NEW.product_brand END
    WHERE id = NEW.id;
END;
