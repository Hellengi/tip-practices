# notes-db-opt

Оптимизация запросов и настройка пула соединений.

1. Создать базу pz14 и выполнить sql/01_schema.sql.
2. Снять планы: sql/02_explain.sql.
3. Создать индексы: sql/03_indexes.sql и снова снять планы.
4. Запустить API:

```
$env:DATABASE_URL="postgres://student:student@127.0.0.1:5434/pz14?sslmode=disable"
$env:MAX_CONNS="10"
go run .
```
