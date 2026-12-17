package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"example.com/pz16-integration/internal/db"
	"example.com/pz16-integration/internal/httpapi"
	"example.com/pz16-integration/internal/models"
	"example.com/pz16-integration/internal/repo"
	"example.com/pz16-integration/internal/service"
)

type env struct {
	t   *testing.T
	db  *sql.DB
	url string
}

func setup(t *testing.T) env {
	t.Helper()
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN is not set, see README.md")
	}
	if !strings.Contains(dsn, "_test") {
		t.Fatal("DB_DSN must point to a test database")
	}
	ctx := context.Background()
	d, err := db.Open(ctx, dsn)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(ctx, d))
	_, err = d.Exec("TRUNCATE notes RESTART IDENTITY")
	require.NoError(t, err)
	srv := httptest.NewServer(httpapi.New(service.Service{Notes: repo.NoteRepo{DB: d}}))
	t.Cleanup(func() {
		srv.Close()
		_, _ = d.Exec("TRUNCATE notes RESTART IDENTITY")
		_ = d.Close()
	})
	return env{t: t, db: d, url: srv.URL}
}

func (e env) do(method, path, body string, wantStatus int, out any) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.url+path, strings.NewReader(body))
	require.NoError(e.t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(e.t, err)
	defer resp.Body.Close()
	require.Equal(e.t, wantStatus, resp.StatusCode)
	if out != nil {
		require.NoError(e.t, json.NewDecoder(resp.Body).Decode(out))
	}
}

func (e env) count() int {
	e.t.Helper()
	var n int
	require.NoError(e.t, e.db.QueryRow("SELECT count(*) FROM notes").Scan(&n))
	return n
}

func TestCreateAndGetNote(t *testing.T) {
	e := setup(t)
	var created, got models.Note
	e.do("POST", "/notes", `{"title":"Привет","content":"Мир"}`, http.StatusCreated, &created)
	require.Positive(t, created.ID)
	e.do("GET", fmt.Sprintf("/notes/%d", created.ID), "", http.StatusOK, &got)
	assert.Equal(t, created, got)

	var title string
	require.NoError(t, e.db.QueryRow("SELECT title FROM notes WHERE id = $1", created.ID).Scan(&title))
	assert.Equal(t, "Привет", title)
}

func TestUpdateNote(t *testing.T) {
	e := setup(t)
	var created, updated models.Note
	e.do("POST", "/notes", `{"title":"old","content":"old"}`, http.StatusCreated, &created)
	e.do("PUT", fmt.Sprintf("/notes/%d", created.ID), `{"title":"new","content":"new"}`, http.StatusOK, &updated)
	assert.Equal(t, "new", updated.Title)
	assert.Equal(t, created.CreatedAt, updated.CreatedAt)
	assert.True(t, updated.UpdatedAt.After(created.UpdatedAt))
}

func TestDeleteNote(t *testing.T) {
	e := setup(t)
	var n models.Note
	e.do("POST", "/notes", `{"title":"tmp","content":""}`, http.StatusCreated, &n)
	path := fmt.Sprintf("/notes/%d", n.ID)
	e.do("DELETE", path, "", http.StatusNoContent, nil)
	e.do("GET", path, "", http.StatusNotFound, nil)
	e.do("DELETE", path, "", http.StatusNotFound, nil)
	assert.Zero(t, e.count())
}

func TestListNotes(t *testing.T) {
	e := setup(t)
	fixture, err := os.ReadFile("../testdata/fixtures/notes.sql")
	require.NoError(t, err)
	_, err = e.db.Exec(string(fixture))
	require.NoError(t, err)

	var page, found []models.Note
	e.do("GET", "/notes?limit=2&offset=2", "", http.StatusOK, &page)
	require.Len(t, page, 2)
	assert.Equal(t, "Go 3", page[0].Title)
	assert.Equal(t, "PostgreSQL", page[1].Title)
	e.do("GET", "/notes?q=go", "", http.StatusOK, &found)
	assert.Len(t, found, 3)
}

func TestErrors(t *testing.T) {
	e := setup(t)
	cases := []struct {
		name, method, path, body string
		status                   int
	}{
		{"bad json", "POST", "/notes", "{bad", http.StatusBadRequest},
		{"empty title", "POST", "/notes", `{"title":"  "}`, http.StatusBadRequest},
		{"bad id", "GET", "/notes/abc", "", http.StatusBadRequest},
		{"missing note", "GET", "/notes/999", "", http.StatusNotFound},
		{"update missing note", "PUT", "/notes/999", `{"title":"x"}`, http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var body map[string]string
			env{t: t, db: e.db, url: e.url}.do(c.method, c.path, c.body, c.status, &body)
			assert.NotEmpty(t, body["error"])
		})
	}
	assert.Zero(t, e.count())
}
