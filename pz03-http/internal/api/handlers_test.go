package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/pz3-http/internal/storage"
)

func newMux() *http.ServeMux {
	h := NewHandlers(storage.NewMemoryStore())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /tasks", h.CreateTask)
	mux.HandleFunc("GET /tasks/{id}", h.GetTask)
	return mux
}

func TestCreateTask(t *testing.T) {
	mux := newMux()
	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"Milk"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"id":1`) {
		t.Fatalf("unexpected body %s", rec.Body.String())
	}
}

func TestGetTaskErrors(t *testing.T) {
	mux := newMux()
	cases := map[string]int{"/tasks/abc": http.StatusBadRequest, "/tasks/9999": http.StatusNotFound}
	for path, want := range cases {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("%s: want %d, got %d", path, want, rec.Code)
		}
	}
}
