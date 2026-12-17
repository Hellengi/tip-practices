package service

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepo struct {
	users map[string]User
	err   error
	calls int
}

func (r *stubRepo) ByEmail(email string) (User, error) {
	r.calls++
	if r.err != nil {
		return User{}, r.err
	}
	u, ok := r.users[email]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func TestService_FindIDByEmail(t *testing.T) {
	users := map[string]User{"user@example.com": {ID: 7, Email: "user@example.com"}}

	t.Run("found", func(t *testing.T) {
		id, err := New(&stubRepo{users: users}).FindIDByEmail("user@example.com")
		require.NoError(t, err)
		assert.Equal(t, int64(7), id)
	})
	t.Run("email is normalized", func(t *testing.T) {
		id, err := New(&stubRepo{users: users}).FindIDByEmail("  User@Example.com ")
		require.NoError(t, err)
		assert.Equal(t, int64(7), id)
	})
	t.Run("not found", func(t *testing.T) {
		id, err := New(&stubRepo{users: users}).FindIDByEmail("nobody@example.com")
		assert.ErrorIs(t, err, ErrNotFound)
		assert.Zero(t, id)
	})
	t.Run("empty email does not reach repo", func(t *testing.T) {
		repo := &stubRepo{users: users}
		_, err := New(repo).FindIDByEmail("   ")
		assert.ErrorIs(t, err, ErrEmptyEmail)
		assert.Zero(t, repo.calls)
	})
	t.Run("repo failure is returned", func(t *testing.T) {
		dbErr := errors.New("connection lost")
		_, err := New(&stubRepo{err: dbErr}).FindIDByEmail("user@example.com")
		assert.ErrorIs(t, err, dbErr)
	})
}
