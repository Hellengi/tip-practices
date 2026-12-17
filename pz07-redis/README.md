# pz7-redis

Простой кэш на Redis с TTL 10 секунд.

Нужен Redis на 127.0.0.1:6379 (локально или `docker run --name redis -p 6379:6379 redis`).

Запуск: `go run ./cmd/server`

Маршруты: /set?key=&value=, /get?key=, /ttl?key=, /report
