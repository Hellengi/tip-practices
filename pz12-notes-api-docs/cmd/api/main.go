// Package main Notes API server.
//
// @title           Notes API
// @version         1.0
// @description     Учебный REST API для заметок (CRUD).
// @BasePath        /api/v1
//
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Введите токен в формате: Bearer <token>
package main

import (
	"log"
	"net/http"
	"os"

	"example.com/notes-api/internal/core/service"
	httpx "example.com/notes-api/internal/http"
	"example.com/notes-api/internal/http/handlers"
	"example.com/notes-api/internal/repo"
)

func main() {
	token := os.Getenv("API_TOKEN")
	if token == "" {
		log.Fatal("API_TOKEN is required")
	}
	h := &handlers.Handler{Notes: service.New(repo.NewNoteRepoMem())}
	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", httpx.NewRouter(h, token)))
}
