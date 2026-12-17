package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"example.com/pz7-redis/internal/cache"
)

func main() {
	c := cache.New("127.0.0.1:6379")

	mux := http.NewServeMux()

	mux.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		value := r.URL.Query().Get("value")
		if key == "" || value == "" {
			http.Error(w, "key and value required", http.StatusBadRequest)
			return
		}
		err := c.Set(key, value, 10*time.Second)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "OK: %s=%s (TTL 10s)", key, value)
	})

	mux.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		val, err := c.Get(key)
		if errors.Is(err, cache.ErrMiss) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "VALUE: %s=%s", key, val)
	})

	mux.HandleFunc("/ttl", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		ttl, err := c.TTL(key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "TTL for %s: %v", key, ttl)
	})

	mux.HandleFunc("/report", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		val, err := c.Get("report")
		source := "cache"
		if errors.Is(err, cache.ErrMiss) {
			val, source = slowReport(), "source"
			err = c.Set("report", val, 10*time.Second)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "%s (%s, %v)", val, source, time.Since(start).Round(time.Millisecond))
	})

	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func slowReport() string {
	time.Sleep(700 * time.Millisecond)
	return "issued tools: 6"
}
