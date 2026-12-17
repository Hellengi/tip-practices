package service

import "strings"

type Service struct {
	repo UserRepo
}

func New(repo UserRepo) *Service {
	return &Service{repo: repo}
}

func (s *Service) FindIDByEmail(email string) (int64, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return 0, ErrEmptyEmail
	}
	u, err := s.repo.ByEmail(email)
	if err != nil {
		return 0, err
	}
	return u.ID, nil
}
