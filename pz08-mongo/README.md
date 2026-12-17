# pz8-mongo

REST-сервис заметок на Go и MongoDB.

Требования: Go 1.21+, MongoDB на порту 27017 (локально или `docker compose up -d`), curl.

Запуск (PowerShell): `go run ./cmd/api`. Адрес базы по умолчанию mongodb://127.0.0.1:27017, переопределяется переменной MONGO_URI (см. .env.example).

| Метод | Адрес | Действие |
|---|---|---|
| POST | /api/v1/notes | создать |
| GET | /api/v1/notes?q=&limit=&skip= | список и поиск по заголовку |
| GET | /api/v1/notes?after=ID&limit= | следующая порция по курсору |
| GET | /api/v1/notes/stats | количество и средняя длина текста |
| GET, PATCH, DELETE | /api/v1/notes/ID | получить, изменить, удалить |

Тесты: `go test ./...` (нужна запущенная MongoDB).

Если сервер пишет `server selection error`, MongoDB не запущена или занят порт 27017.
