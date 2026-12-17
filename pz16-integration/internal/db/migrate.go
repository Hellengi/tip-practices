package db

import (
	"context"
	"database/sql"
	_ "embed"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/001_notes.sql
var notesSchema string

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	d, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if err := d.PingContext(ctx); err != nil {
		_ = d.Close()
		return nil, err
	}
	return d, nil
}

func Migrate(ctx context.Context, d *sql.DB) error {
	_, err := d.ExecContext(ctx, notesSchema)
	return err
}
