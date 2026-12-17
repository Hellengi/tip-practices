package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"example.com/pz16-integration/internal/models"
	"example.com/pz16-integration/internal/service"
)

type api struct {
	svc service.Service
}

func New(svc service.Service) http.Handler {
	a := api{svc: svc}
	r := chi.NewRouter()
	r.Get("/notes", a.list)
	r.Post("/notes", a.create)
	r.Get("/notes/{id}", a.get)
	r.Put("/notes/{id}", a.update)
	r.Delete("/notes/{id}", a.delete)
	return r
}

type input struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func (a api) create(w http.ResponseWriter, r *http.Request) {
	var in input
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}
	n, err := a.svc.Create(r.Context(), in.Title, in.Content)
	reply(w, http.StatusCreated, n, err)
}

func (a api) get(w http.ResponseWriter, r *http.Request) {
	a.withID(w, r, func(ctx context.Context, id int64) (any, error) { return a.svc.Get(ctx, id) })
}

func (a api) update(w http.ResponseWriter, r *http.Request) {
	var in input
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}
	a.withID(w, r, func(ctx context.Context, id int64) (any, error) { return a.svc.Update(ctx, id, in.Title, in.Content) })
}

func (a api) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad id")
		return
	}
	if err := a.svc.Delete(r.Context(), id); err != nil {
		reply(w, 0, nil, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a api) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, err := strconv.Atoi(q.Get("limit"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}
	offset, err := strconv.Atoi(q.Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}
	notes, err := a.svc.List(r.Context(), q.Get("q"), limit, offset)
	reply(w, http.StatusOK, notes, err)
}

func (a api) withID(w http.ResponseWriter, r *http.Request, f func(context.Context, int64) (any, error)) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad id")
		return
	}
	v, err := f(r.Context(), id)
	reply(w, http.StatusOK, v, err)
}

func reply(w http.ResponseWriter, code int, v any, err error) {
	switch {
	case errors.Is(err, models.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, models.ErrInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		log.Println("request failed:", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, code, v)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
