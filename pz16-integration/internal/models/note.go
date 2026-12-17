package models

import (
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("note not found")
	ErrInvalid  = errors.New("title is required")
)

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
