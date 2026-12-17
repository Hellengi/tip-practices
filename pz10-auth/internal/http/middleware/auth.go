package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"example.com/pz10-auth/internal/http/respond"
	"example.com/pz10-auth/internal/platform/jwt"
)

type ctxKey struct{}

type Parser interface {
	Parse(token, typ string) (*jwt.Claims, error)
}

func Claims(ctx context.Context) *jwt.Claims {
	c, _ := ctx.Value(ctxKey{}).(*jwt.Claims)
	return c
}

func AuthN(p Parser) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				respond.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			c, err := p.Parse(raw, jwt.Access)
			if err != nil {
				respond.Error(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, c)))
		})
	}
}

func AuthZRoles(allowed ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := Claims(r.Context())
			if c == nil || !slices.Contains(allowed, c.Role) {
				respond.Error(w, http.StatusForbidden, "forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
