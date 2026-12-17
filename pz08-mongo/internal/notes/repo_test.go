package notes_test

import (
	"context"
	"errors"
	"testing"

	"example.com/pz8-mongo/internal/db"
	"example.com/pz8-mongo/internal/notes"
)

func TestRepoCRUD(t *testing.T) {
	ctx := context.Background()
	deps, err := db.ConnectMongo(ctx, "mongodb://127.0.0.1:27017", "pz8_test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = deps.Database.Drop(ctx)
		_ = deps.Client.Disconnect(ctx)
	})
	r, err := notes.NewRepo(deps.Database)
	if err != nil {
		t.Fatal(err)
	}
	created, err := r.Create(ctx, "T1", "C1")
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.ByID(ctx, created.ID.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "T1" {
		t.Fatalf("want T1, got %s", got.Title)
	}
	if err := r.Delete(ctx, created.ID.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ByID(ctx, created.ID.Hex()); !errors.Is(err, notes.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
