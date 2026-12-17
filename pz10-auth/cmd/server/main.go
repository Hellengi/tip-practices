package main

import (
	"log"
	"net/http"

	router "example.com/pz10-auth/internal/http"
	"example.com/pz10-auth/internal/platform/config"
)

func main() {
	cfg := config.Load()
	log.Println("listening on", cfg.Addr)
	log.Fatal(http.ListenAndServe(cfg.Addr, router.Build(cfg)))
}
