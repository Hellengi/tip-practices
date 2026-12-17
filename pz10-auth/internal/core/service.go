package core

import (
	"errors"
	"strconv"
	"time"

	"example.com/pz10-auth/internal/platform/jwt"
)

var ErrUnauthorized = errors.New("unauthorized")

type UserRepo interface {
	CheckPassword(email, password string) (User, error)
	ByID(id int64) (User, bool)
}

type Blacklist interface {
	Revoke(id string, exp time.Time) bool
}

type Tokens interface {
	Sign(userID int64, email, role, typ string) (string, error)
	Parse(token, typ string) (*jwt.Claims, error)
}

type Pair struct {
	Access  string `json:"access"`
	Refresh string `json:"refresh"`
}

type Service struct {
	users   UserRepo
	tokens  Tokens
	revoked Blacklist
}

func NewService(u UserRepo, t Tokens, b Blacklist) *Service {
	return &Service{users: u, tokens: t, revoked: b}
}

func (s *Service) issue(u User) (Pair, error) {
	a, err := s.tokens.Sign(u.ID, u.Email, u.Role, jwt.Access)
	if err != nil {
		return Pair{}, err
	}
	r, err := s.tokens.Sign(u.ID, u.Email, u.Role, jwt.Refresh)
	return Pair{Access: a, Refresh: r}, err
}

func (s *Service) Login(email, password string) (Pair, error) {
	u, err := s.users.CheckPassword(email, password)
	if err != nil {
		return Pair{}, ErrUnauthorized
	}
	return s.issue(u)
}

func (s *Service) Refresh(token string) (Pair, error) {
	c, err := s.tokens.Parse(token, jwt.Refresh)
	if err != nil {
		return Pair{}, ErrUnauthorized
	}
	id, err := strconv.ParseInt(c.Subject, 10, 64)
	if err != nil {
		return Pair{}, ErrUnauthorized
	}
	u, ok := s.users.ByID(id)
	if !ok || !s.revoked.Revoke(c.ID, c.ExpiresAt.Time) {
		return Pair{}, ErrUnauthorized
	}
	return s.issue(u)
}

func (s *Service) User(id int64) (User, bool) {
	return s.users.ByID(id)
}
