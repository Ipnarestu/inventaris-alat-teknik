package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// PragmaStatus merepresentasikan status konfigurasi SQLite yang aktif.
type PragmaStatus struct {
	JournalMode string `json:"journal_mode"`
	ForeignKeys int    `json:"foreign_keys"`
	BusyTimeout int    `json:"busy_timeout"`
	Synchronous int    `json:"synchronous"`
}

// NewSQLite membuat, mengonfigurasi, dan memverifikasi koneksi database SQLite (tanpa CGO).
func NewSQLite(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("gagal membuat direktori database %s: %w", dir, err)
		}
	}

	// Parameter _pragma pada DSN memastikan setiap koneksi baru di dalam pool
	// otomatis mewarisi konfigurasi WAL, foreign_keys, busy_timeout, dan synchronous.
	// _txlock=immediate memastikan transaksi tulis langsung mengunci writer dengan aman
	// dan berkoordinasi melalui busy_timeout (5000ms).
	dsn := fmt.Sprintf(
		"file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_txlock=immediate",
		filepath.ToSlash(dbPath),
	)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi sqlite: %w", err)
	}

	// Dalam mode WAL, SQLite mendukung beberapa pembaca secara bersamaan (concurrent readers)
	// dengan satu writer terkoordinasi melalui _txlock=immediate dan busy_timeout.
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(10 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("gagal melakukan ping ke sqlite: %w", err)
	}

	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA synchronous = NORMAL;",
	}

	for _, pragma := range pragmas {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("gagal menerapkan %q: %w", pragma, err)
		}
	}

	// Verifikasi bahwa seluruh PRAGMA wajib benar-benar aktif
	status, err := CheckStatus(ctx, db)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("gagal memverifikasi status pragma sqlite: %w", err)
	}
	if !strings.EqualFold(status.JournalMode, "wal") {
		_ = db.Close()
		return nil, fmt.Errorf("journal_mode tidak sesuai: diharapkan WAL, aktual %s", status.JournalMode)
	}
	if status.ForeignKeys != 1 {
		_ = db.Close()
		return nil, fmt.Errorf("foreign_keys tidak aktif: nilai aktual %d", status.ForeignKeys)
	}
	if status.BusyTimeout < 5000 {
		_ = db.Close()
		return nil, fmt.Errorf("busy_timeout kurang dari 5000ms: nilai aktual %d", status.BusyTimeout)
	}
	// Pada SQLite, synchronous = NORMAL direpresentasikan dengan kode integer 1
	if status.Synchronous != 1 {
		_ = db.Close()
		return nil, fmt.Errorf("synchronous bukan NORMAL (1): nilai aktual %d", status.Synchronous)
	}

	return db, nil
}

// CheckStatus memeriksa kesehatan koneksi dan membaca nilai PRAGMA aktif dari database.
func CheckStatus(ctx context.Context, db *sql.DB) (*PragmaStatus, error) {
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("database ping gagal: %w", err)
	}

	status := &PragmaStatus{}
	if err := db.QueryRowContext(ctx, "PRAGMA journal_mode;").Scan(&status.JournalMode); err != nil {
		return nil, fmt.Errorf("gagal membaca journal_mode: %w", err)
	}
	if err := db.QueryRowContext(ctx, "PRAGMA foreign_keys;").Scan(&status.ForeignKeys); err != nil {
		return nil, fmt.Errorf("gagal membaca foreign_keys: %w", err)
	}
	if err := db.QueryRowContext(ctx, "PRAGMA busy_timeout;").Scan(&status.BusyTimeout); err != nil {
		return nil, fmt.Errorf("gagal membaca busy_timeout: %w", err)
	}
	if err := db.QueryRowContext(ctx, "PRAGMA synchronous;").Scan(&status.Synchronous); err != nil {
		return nil, fmt.Errorf("gagal membaca synchronous: %w", err)
	}

	return status, nil
}

// WithTransaction menjalankan operasi penulisan database di dalam transaksi yang terkoordinasi.
// Jika fn mengembalikan error atau panic, transaksi di-rollback secara otomatis.
func WithTransaction(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gagal memulai transaksi database: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gagal melakukan commit transaksi: %w", err)
	}

	return nil
}

// Close melakukan checkpoint WAL secara aman sebelum menutup koneksi database.
func Close(db *sql.DB) error {
	if db == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, _ = db.ExecContext(ctx, "PRAGMA wal_checkpoint(PASSIVE);")
	return db.Close()
}
