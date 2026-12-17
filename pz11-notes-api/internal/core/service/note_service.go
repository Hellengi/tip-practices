package service

import (
	"strings"
	"time"
	"unicode/utf8"

	"example.com/notes-api/internal/core"
)

type NoteRepo interface {
	Create(n core.Note) (core.Note, error)
	Get(id int64) (core.Note, error)
	List(q string, limit, offset int) ([]core.Note, int, error)
	Update(id int64, change func(*core.Note)) (core.Note, error)
	Delete(id int64) error
}

type NoteService struct {
	repo NoteRepo
}

func New(repo NoteRepo) *NoteService {
	return &NoteService{repo: repo}
}

func validTitle(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > 200 {
		return "", core.ErrInvalid
	}
	return s, nil
}

func (s *NoteService) Create(in core.NoteCreate) (core.Note, error) {
	title, err := validTitle(in.Title)
	if err != nil {
		return core.Note{}, err
	}
	return s.repo.Create(core.Note{Title: title, Content: in.Content, CreatedAt: time.Now().UTC()})
}

func (s *NoteService) Get(id int64) (core.Note, error) {
	return s.repo.Get(id)
}

func (s *NoteService) List(q string, page, limit int) ([]core.Note, int, error) {
	return s.repo.List(q, limit, (page-1)*limit)
}

func (s *NoteService) Update(id int64, in core.NoteUpdate) (core.Note, error) {
	if in.Title != nil {
		title, err := validTitle(*in.Title)
		if err != nil {
			return core.Note{}, err
		}
		in.Title = &title
	}
	return s.repo.Update(id, func(n *core.Note) {
		if in.Title != nil {
			n.Title = *in.Title
		}
		if in.Content != nil {
			n.Content = *in.Content
		}
		now := time.Now().UTC()
		n.UpdatedAt = &now
	})
}

func (s *NoteService) Delete(id int64) error {
	return s.repo.Delete(id)
}
