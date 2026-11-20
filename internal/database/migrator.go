package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var embeddedMigrationsFS embed.FS

// MigrationRecord merepresentasikan baris pada tabel schema_migrations.
type MigrationRecord struct {
	Version   int    `json:"version"`
	Name      string `json:"name"`
	AppliedAt string `json:"applied_at"`
}

type migrationFile struct {
	Version int
	Name    string
	SQL     string
}

// EnsureSchemaMigrationsTable memastikan tabel pencatat versi migrasi tersedia.
func EnsureSchemaMigrationsTable(ctx context.Context, db *sql.DB) error {
	const query = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);`
	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("gagal membuat tabel schema_migrations: %w", err)
	}
	return nil
}

// RunMigrations menjalankan seluruh file SQL migrasi dari embedded filesystem secara berurutan.
func RunMigrations(ctx context.Context, db *sql.DB) error {
	return RunMigrationsFromFS(ctx, db, embeddedMigrationsFS, "migrations")
}

// RunMigrationsFromFS menjalankan file SQL migrasi dari fs.FS secara berurutan dan transaksional.
func RunMigrationsFromFS(ctx context.Context, db *sql.DB, migrationFS fs.FS, dir string) error {
	if err := EnsureSchemaMigrationsTable(ctx, db); err != nil {
		return err
	}

	migrations, err := loadMigrationFiles(migrationFS, dir)
	if err != nil {
		return err
	}

	appliedMap, err := getAppliedVersions(ctx, db)
	if err != nil {
		return err
	}

	for _, m := range migrations {
		if existingName, alreadyApplied := appliedMap[m.Version]; alreadyApplied {
			if existingName != m.Name {
				return fmt.Errorf(
					"konflik versi migrasi %03d: terdaftar %q di database, tetapi ditemukan file %q",
					m.Version, existingName, m.Name,
				)
			}
			continue
		}

		// Jalankan setiap file migrasi beserta pencatatan versinya di dalam satu transaksi atomik.
		err := WithTransaction(ctx, db, func(tx *sql.Tx) error {
			if _, execErr := tx.ExecContext(ctx, m.SQL); execErr != nil {
				return fmt.Errorf("eksekusi SQL pada migrasi %s gagal: %w", m.Name, execErr)
			}

			appliedAt := time.Now().UTC().Format(time.RFC3339)
			if _, insertErr := tx.ExecContext(
				ctx,
				`INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?);`,
				m.Version,
				m.Name,
				appliedAt,
			); insertErr != nil {
				return fmt.Errorf("gagal mencatat versi migrasi %s: %w", m.Name, insertErr)
			}

			return nil
		})
		if err != nil {
			return fmt.Errorf("migrasi %03d (%s) dihentikan dan di-rollback: %w", m.Version, m.Name, err)
		}
	}

	return nil
}

// GetCurrentMigrationVersion mengembalikan versi tertinggi saat ini beserta daftar riwayat migrasi.
func GetCurrentMigrationVersion(ctx context.Context, db *sql.DB) (int, []MigrationRecord, error) {
	if err := EnsureSchemaMigrationsTable(ctx, db); err != nil {
		return 0, nil, err
	}

	rows, err := db.QueryContext(
		ctx,
		`SELECT version, name, applied_at FROM schema_migrations ORDER BY version ASC;`,
	)
	if err != nil {
		return 0, nil, fmt.Errorf("gagal membaca riwayat schema_migrations: %w", err)
	}
	defer rows.Close()

	var records []MigrationRecord
	currentVersion := 0

	for rows.Next() {
		var rec MigrationRecord
		if err := rows.Scan(&rec.Version, &rec.Name, &rec.AppliedAt); err != nil {
			return 0, nil, fmt.Errorf("gagal memindai baris schema_migrations: %w", err)
		}
		records = append(records, rec)
		if rec.Version > currentVersion {
			currentVersion = rec.Version
		}
	}

	if err := rows.Err(); err != nil {
		return 0, nil, fmt.Errorf("error iterasi schema_migrations: %w", err)
	}

	return currentVersion, records, nil
}

func getAppliedVersions(ctx context.Context, db *sql.DB) (map[int]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT version, name FROM schema_migrations;`)
	if err != nil {
		return nil, fmt.Errorf("gagal memeriksa migrasi yang sudah diterapkan: %w", err)
	}
	defer rows.Close()

	applied := make(map[int]string)
	for rows.Next() {
		var v int
		var name string
		if err := rows.Scan(&v, &name); err != nil {
			return nil, fmt.Errorf("gagal membaca versi migrasi: %w", err)
		}
		applied[v] = name
	}
	return applied, rows.Err()
}

func loadMigrationFiles(migrationFS fs.FS, dir string) ([]migrationFile, error) {
	entries, err := fs.ReadDir(migrationFS, dir)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca direktori migrasi %q: %w", dir, err)
	}

	var files []migrationFile
	seenVersions := make(map[int]string)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".sql") {
			continue
		}

		fileName := entry.Name()
		parts := strings.SplitN(fileName, "_", 2)
		if len(parts) < 2 {
			return nil, fmt.Errorf("format nama file migrasi tidak valid (harus NNN_nama.sql): %s", fileName)
		}

		version, parseErr := strconv.Atoi(parts[0])
		if parseErr != nil || version <= 0 {
			return nil, fmt.Errorf("nomor versi migrasi tidak valid pada file %s: %w", fileName, parseErr)
		}

		if prevFile, dup := seenVersions[version]; dup {
			return nil, fmt.Errorf("duplikasi nomor versi migrasi %03d antara %s dan %s", version, prevFile, fileName)
		}
		seenVersions[version] = fileName

		fullPath := fileName
		if dir != "" && dir != "." {
			fullPath = path.Join(dir, fileName)
		}

		rawBytes, readErr := fs.ReadFile(migrationFS, fullPath)
		if readErr != nil {
			return nil, fmt.Errorf("gagal membaca file migrasi %s: %w", fullPath, readErr)
		}

		sqlContent := strings.TrimSpace(string(rawBytes))
		if sqlContent == "" {
			return nil, fmt.Errorf("file migrasi %s kosong", fileName)
		}

		files = append(files, migrationFile{
			Version: version,
			Name:    fileName,
			SQL:     sqlContent,
		})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Version < files[j].Version
	})

	return files, nil
}
