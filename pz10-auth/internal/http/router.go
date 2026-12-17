package router

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"example.com/pz10-auth/internal/core"
	"example.com/pz10-auth/internal/http/middleware"
	"example.com/pz10-auth/internal/http/respond"
	"example.com/pz10-auth/internal/platform/config"
	"example.com/pz10-auth/internal/platform/jwt"
	"example.com/pz10-auth/internal/repo"
)

type api struct {
	svc *core.Service
}

func Build(cfg config.Config) http.Handler {
	tokens := jwt.NewHS256(cfg.Secret, cfg.AccessTTL, cfg.RefreshTTL)
	a := &api{svc: core.NewService(repo.NewUserMem(), tokens, repo.NewBlacklist())}

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Route("/api/v1", func(r chi.Router) {
		r.With(middleware.RateLimit(5, 5*time.Minute)).Post("/login", a.login)
		r.Post("/refresh", a.refresh)
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthN(tokens))
			r.With(middleware.AuthZRoles("admin", "user")).Get("/me", a.me)
			r.With(middleware.AuthZRoles("admin", "user")).Get("/users/{id}", a.user)
			r.With(middleware.AuthZRoles("admin")).Get("/admin/stats", a.stats)
		})
	})
	return r
}

func (a *api) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Email == "" || in.Password == "" {
		respond.Error(w, http.StatusBadRequest, "email_and_password_required")
		return
	}
	a.tokens(w, func() (core.Pair, error) { return a.svc.Login(in.Email, in.Password) })
}

func (a *api) refresh(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Refresh string `json:"refresh"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Refresh == "" {
		respond.Error(w, http.StatusBadRequest, "refresh_required")
		return
	}
	a.tokens(w, func() (core.Pair, error) { return a.svc.Refresh(in.Refresh) })
}

func (a *api) tokens(w http.ResponseWriter, f func() (core.Pair, error)) {
	pair, err := f()
	switch {
	case err == core.ErrUnauthorized:
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
	case err != nil:
		respond.Error(w, http.StatusInternalServerError, "token_error")
	default:
		respond.JSON(w, http.StatusOK, pair)
	}
}

func (a *api) me(w http.ResponseWriter, r *http.Request) {
	c := middleware.Claims(r.Context())
	respond.JSON(w, http.StatusOK, map[string]string{"id": c.Subject, "email": c.Email, "role": c.Role})
}

func (a *api) user(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	c := middleware.Claims(r.Context())
	if c.Role != "admin" && c.Subject != id {
		respond.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid_id")
		return
	}
	u, ok := a.svc.User(n)
	if !ok {
		respond.Error(w, http.StatusNotFound, "not_found")
		return
	}
	respond.JSON(w, http.StatusOK, u)
}

func (a *api) stats(w http.ResponseWriter, _ *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]any{"users": 2, "version": "1.0"})
}
