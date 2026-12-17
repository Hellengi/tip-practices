package httpx

import (
	"crypto/subtle"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "example.com/notes-api/docs"
	"example.com/notes-api/internal/http/handlers"
)

func NewRouter(h *handlers.Handler, token string) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer)
	r.Get("/docs/*", httpSwagger.WrapHandler)
	r.Route("/api/v1/notes", func(r chi.Router) {
		r.Get("/", h.ListNotes)
		r.Get("/{id}", h.GetNote)
		r.Group(func(r chi.Router) {
			r.Use(requireToken(token))
			r.Post("/", h.CreateNote)
			r.Patch("/{id}", h.PatchNote)
			r.Delete("/{id}", h.DeleteNote)
		})
	})
	return r
}

func requireToken(token string) func(http.Handler) http.Handler {
	want := []byte("Bearer " + token)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
