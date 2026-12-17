package main

import (
	"context"
	"database/sql"
	"time"
)

type Task struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
}

type Repo struct {
	DB *sql.DB
}

func (r *Repo) CreateTask(ctx context.Context, title string) (int, error) {
	var id int
	err := r.DB.QueryRowContext(ctx, `INSERT INTO tasks (title) VALUES ($1) RETURNING id`, title).Scan(&id)
	return id, err
}

func scanTasks(rows *sql.Rows) ([]Task, error) {
	defer rows.Close()
	var out []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repo) ListTasks(ctx context.Context) ([]Task, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id, title, done, created_at FROM tasks ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return scanTasks(rows)
}

func (r *Repo) ListDone(ctx context.Context, done bool) ([]Task, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id, title, done, created_at FROM tasks WHERE done = $1 ORDER BY id`, done)
	if err != nil {
		return nil, err
	}
	return scanTasks(rows)
}

func (r *Repo) FindByID(ctx context.Context, id int) (*Task, error) {
	var t Task
	err := r.DB.QueryRowContext(ctx, `SELECT id, title, done, created_at FROM tasks WHERE id = $1`, id).
		Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repo) MarkDone(ctx context.Context, id int) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE tasks SET done = TRUE WHERE id = $1`, id)
	return err
}

func (r *Repo) CreateMany(ctx context.Context, titles []string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO tasks (title) VALUES ($1)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, t := range titles {
		if _, err := stmt.ExecContext(ctx, t); err != nil {
			return err
		}
	}
	return tx.Commit()
}
