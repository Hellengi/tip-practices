package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"example.com/pz16-integration/internal/db"
	"example.com/pz16-integration/internal/httpapi"
	"example.com/pz16-integration/internal/repo"
	"example.com/pz16-integration/internal/service"
)

func main() {
	ctx := context.Background()
	d, err := db.Open(ctx, os.Getenv("DB_DSN"))
	if err != nil {
		log.Fatal(err)
	}
	defer d.Close()
	if err := db.Migrate(ctx, d); err != nil {
		log.Fatal(err)
	}
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", httpapi.New(service.Service{Notes: repo.NoteRepo{DB: d}})))
}
