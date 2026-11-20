package repository

import (
	"alatteknik/internal/database"
	"context"
	"database/sql"
)

type Diagnostics struct {
	Path                 string                 `json:"path"`
	SQLite               *database.PragmaStatus `json:"sqlite"`
	Migration            int                    `json:"migration"`
	Tables               int                    `json:"tables"`
	Indexes              int                    `json:"indexes"`
	Triggers             int                    `json:"triggers"`
	Integrity            string                 `json:"integrity"`
	ForeignKeyViolations int                    `json:"foreign_key_violations"`
}
type DiagnosticsRepository struct{ db *sql.DB }

func NewDiagnosticsRepository(db *sql.DB) *DiagnosticsRepository {
	return &DiagnosticsRepository{db: db}
}
func (r *DiagnosticsRepository) Inspect(ctx context.Context) (*Diagnostics, error) {
	d := &Diagnostics{}
	var err error
	d.SQLite, err = database.CheckStatus(ctx, r.db)
	if err != nil {
		return nil, err
	}
	if err = r.db.QueryRowContext(ctx, "SELECT file FROM pragma_database_list WHERE name = 'main'").Scan(&d.Path); err != nil {
		return nil, err
	}
	if err = r.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(version),0) FROM schema_migrations").Scan(&d.Migration); err != nil {
		return nil, err
	}
	if err = r.db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table'").Scan(&d.Tables); err != nil {
		return nil, err
	}
	if err = r.db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='index'").Scan(&d.Indexes); err != nil {
		return nil, err
	}
	if err = r.db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='trigger'").Scan(&d.Triggers); err != nil {
		return nil, err
	}
	if err = r.db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&d.Integrity); err != nil {
		return nil, err
	}
	if err = r.db.QueryRowContext(ctx, "SELECT count(*) FROM pragma_foreign_key_check").Scan(&d.ForeignKeyViolations); err != nil {
		return nil, err
	}
	return d, nil
}
