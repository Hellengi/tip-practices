package main

import (
	"log"
	"net/http"

	"example.com/notes-api/internal/core/service"
	httpx "example.com/notes-api/internal/http"
	"example.com/notes-api/internal/http/handlers"
	"example.com/notes-api/internal/repo"
)

func main() {

	h := &handlers.Handler{Notes: service.New(repo.NewNoteRepoMem())}
	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", httpx.NewRouter(h)))
}
