package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
}

type API struct {
	pool *pgxpool.Pool
}

func main() {
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	maxConns, err := strconv.Atoi(os.Getenv("MAX_CONNS"))
	if err != nil || maxConns < 1 {
		maxConns = 10
	}
	cfg.MaxConns = int32(maxConns)
	cfg.MinConns = int32(min(maxConns, 5))
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal(err)
	}

	a := &API{pool: pool}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes/offset", a.handle(a.offset))
	mux.HandleFunc("GET /notes/keyset", a.handle(a.keyset))
	mux.HandleFunc("GET /notes/n1", a.handle(a.nPlusOne))
	mux.HandleFunc("GET /notes/batch", a.handle(a.batch))
	log.Println("listening on :8080, MaxConns =", maxConns)
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func (a *API) handle(f func(context.Context, *http.Request) ([]Note, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		notes, err := f(ctx, r)
		if err != nil {
			log.Println(err)
			http.Error(w, `{"error":"db error"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(notes)
	}
}

func (a *API) query(ctx context.Context, sql string, args ...any) ([]Note, error) {
	rows, err := a.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Note])
}

func (a *API) offset(ctx context.Context, r *http.Request) ([]Note, error) {
	off, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	return a.query(ctx, `SELECT id, title, created_at FROM notes
		ORDER BY created_at DESC, id DESC OFFSET $1 LIMIT 20`, off)
}

func (a *API) keyset(ctx context.Context, r *http.Request) ([]Note, error) {
	q := r.URL.Query()
	id, err := strconv.ParseInt(q.Get("id"), 10, 64)
	if err != nil {
		return a.query(ctx, `SELECT id, title, created_at FROM notes ORDER BY created_at DESC, id DESC LIMIT 20`)
	}
	at, err := time.Parse(time.RFC3339Nano, q.Get("created"))
	if err != nil {
		return nil, err
	}
	return a.query(ctx, `SELECT id, title, created_at FROM notes
		WHERE (created_at, id) < ($1, $2) ORDER BY created_at DESC, id DESC LIMIT 20`, at, id)
}

func ids() []int64 {
	out := make([]int64, 50)
	for i := range out {
		out[i] = int64(i*1000 + 1)
	}
	return out
}

func (a *API) nPlusOne(ctx context.Context, _ *http.Request) ([]Note, error) {
	var out []Note
	for _, id := range ids() {
		n, err := a.query(ctx, `SELECT id, title, created_at FROM notes WHERE id = $1`, id)
		if err != nil {
			return nil, err
		}
		out = append(out, n...)
	}
	return out, nil
}

func (a *API) batch(ctx context.Context, _ *http.Request) ([]Note, error) {
	return a.query(ctx, `SELECT id, title, created_at FROM notes WHERE id = ANY($1) ORDER BY id`, ids())
}
