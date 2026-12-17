package repo

import (
	"errors"

	"golang.org/x/crypto/bcrypt"

	"example.com/pz10-auth/internal/core"
)

var ErrBadCredentials = errors.New("bad credentials")

type record struct {
	user core.User
	hash []byte
}

type UserMem struct {
	byEmail map[string]record
	byID    map[int64]core.User
}

func NewUserMem() *UserMem {
	r := &UserMem{byEmail: map[string]record{}, byID: map[int64]core.User{}}
	for _, u := range []core.User{
		{ID: 1, Email: "admin@example.com", Role: "admin"},
		{ID: 2, Email: "user@example.com", Role: "user"},
	} {
		hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
		r.byEmail[u.Email] = record{user: u, hash: hash}
		r.byID[u.ID] = u
	}
	return r
}

func (r *UserMem) CheckPassword(email, password string) (core.User, error) {
	rec, ok := r.byEmail[email]
	if !ok || bcrypt.CompareHashAndPassword(rec.hash, []byte(password)) != nil {
		return core.User{}, ErrBadCredentials
	}
	return rec.user, nil
}

func (r *UserMem) ByID(id int64) (core.User, bool) {
	u, ok := r.byID[id]
	return u, ok
}
