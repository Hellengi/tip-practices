package service

import (
	"context"
	"strings"

	"example.com/pz16-integration/internal/models"
	"example.com/pz16-integration/internal/repo"
)

type Service struct {
	Notes repo.NoteRepo
}

func (s Service) Create(ctx context.Context, title, content string) (models.Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return models.Note{}, models.ErrInvalid
	}
	return s.Notes.Create(ctx, title, content)
}

func (s Service) Get(ctx context.Context, id int64) (models.Note, error) {
	return s.Notes.Get(ctx, id)
}

func (s Service) Update(ctx context.Context, id int64, title, content string) (models.Note, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return models.Note{}, models.ErrInvalid
	}
	return s.Notes.Update(ctx, id, title, content)
}

func (s Service) Delete(ctx context.Context, id int64) error {
	return s.Notes.Delete(ctx, id)
}

func (s Service) List(ctx context.Context, q string, limit, offset int) ([]models.Note, error) {
	return s.Notes.List(ctx, q, limit, offset)
}
