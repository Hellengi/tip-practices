package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("openDB: %v", err)
	}
	defer db.Close()
	log.Println("Connected to PostgreSQL")
	repo := &Repo{DB: db}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, title := range []string{"Сделать ПЗ №5", "Купить кофе", "Проверить отчёты"} {
		id, err := repo.CreateTask(ctx, title)
		if err != nil {
			log.Fatalf("CreateTask: %v", err)
		}
		log.Printf("Inserted task id=%d (%s)", id, title)
	}

	if err := repo.CreateMany(ctx, []string{"Пакет: задача A", "Пакет: задача B"}); err != nil {
		log.Fatalf("CreateMany: %v", err)
	}
	log.Println("CreateMany: 2 tasks in one transaction")

	if err := repo.MarkDone(ctx, 1); err != nil {
		log.Fatalf("MarkDone: %v", err)
	}

	tasks, err := repo.ListTasks(ctx)
	if err != nil {
		log.Fatalf("ListTasks: %v", err)
	}
	fmt.Println("=== Все задачи ===")
	for _, t := range tasks {
		fmt.Printf("#%d | %-20s | done=%-5v | %s\n", t.ID, t.Title, t.Done, t.CreatedAt.Format(time.RFC3339))
	}

	done, err := repo.ListDone(ctx, true)
	if err != nil {
		log.Fatalf("ListDone: %v", err)
	}
	fmt.Printf("=== Выполненные: %d ===\n", len(done))
	for _, t := range done {
		fmt.Printf("#%d | %s\n", t.ID, t.Title)
	}

	for _, id := range []int{2, 999} {
		t, err := repo.FindByID(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Printf("FindByID(%d): задача не найдена\n", id)
			continue
		} else if err != nil {
			log.Fatalf("FindByID: %v", err)
		}
		fmt.Printf("FindByID(%d): %q, done=%v\n", id, t.Title, t.Done)
	}

	s := db.Stats()
	fmt.Printf("Pool: open=%d inUse=%d idle=%d maxOpen=%d\n", s.OpenConnections, s.InUse, s.Idle, s.MaxOpenConnections)
}
