package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"runtime"
	"sync"
	"time"

	"example.com/pprof-lab/internal/work"
)

func main() {
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)

	mux := http.NewServeMux()
	mux.Handle("/debug/pprof/", http.DefaultServeMux)

	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		defer work.TimeIt("Fib(38)")()
		fmt.Fprintln(w, work.Fib(38))
	})
	mux.HandleFunc("/work-fast", func(w http.ResponseWriter, r *http.Request) {
		defer work.TimeIt("FibFast(38)")()
		fmt.Fprintln(w, work.FibFast(38))
	})
	mux.HandleFunc("/join", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, len(work.JoinSlow(5000)))
	})
	mux.HandleFunc("/join-fast", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, len(work.JoinFast(5000)))
	})

	var mu sync.Mutex
	mux.HandleFunc("/lock", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		fmt.Fprintln(w, "ok")
	})

	log.Println("Server on :8080; pprof on /debug/pprof/")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
