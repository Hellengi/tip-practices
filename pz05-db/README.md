# pz05-db

PostgreSQL через database/sql и pgx.

1. Создать базу todo и выполнить schema.sql.
2. Создать файл .env со строкой DATABASE_URL=postgres://user:password@localhost:5432/todo?sslmode=disable
3. `go run .`

Замер пула соединений: `go run ./bench`.
