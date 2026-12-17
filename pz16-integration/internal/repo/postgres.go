package repo

import (
	"context"
	"database/sql"
	"errors"

	"example.com/pz16-integration/internal/models"
)

type NoteRepo struct {
	DB *sql.DB
}

const columns = "id, title, content, created_at, updated_at"

type scanner interface {
	Scan(dest ...any) error
}

func scan(s scanner) (models.Note, error) {
	var n models.Note
	err := s.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Note{}, models.ErrNotFound
	}
	return n, err
}

func (r NoteRepo) Create(ctx context.Context, title, content string) (models.Note, error) {
	return scan(r.DB.QueryRowContext(ctx,
		"INSERT INTO notes (title, content) VALUES ($1, $2) RETURNING "+columns, title, content))
}

func (r NoteRepo) Get(ctx context.Context, id int64) (models.Note, error) {
	return scan(r.DB.QueryRowContext(ctx, "SELECT "+columns+" FROM notes WHERE id = $1", id))
}

func (r NoteRepo) Update(ctx context.Context, id int64, title, content string) (models.Note, error) {
	return scan(r.DB.QueryRowContext(ctx,
		"UPDATE notes SET title = $2, content = $3 WHERE id = $1 RETURNING "+columns, id, title, content))
}

func (r NoteRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx, "DELETE FROM notes WHERE id = $1", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return models.ErrNotFound
	}
	return nil
}

func (r NoteRepo) List(ctx context.Context, q string, limit, offset int) ([]models.Note, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+columns+" FROM notes WHERE title ILIKE '%' || $1 || '%' ORDER BY id LIMIT $2 OFFSET $3", q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Note{}
	for rows.Next() {
		n, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
