package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	db, err := sql.Open("pgx", "postgres://student:student@127.0.0.1:5434/todo?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	for _, n := range []int{1, 5, 10, 20} {
		db.SetMaxOpenConns(n)
		db.SetMaxIdleConns(n)
		start := time.Now()
		var wg sync.WaitGroup
		for w := 0; w < 50; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < 20; i++ {
					var x int
					if err := db.QueryRowContext(context.Background(), "SELECT count(*) FROM tasks, pg_sleep(0.002)").Scan(&x); err != nil {
						log.Fatal(err)
					}
				}
			}()
		}
		wg.Wait()
		fmt.Printf("maxOpen=%-3d 1000 queries in %v\n", n, time.Since(start).Round(time.Millisecond))
	}
}
