# myapp

Учебный каркас Go-проекта по схеме project-layout: точка входа в cmd/myapp, код приложения в internal/app,
общие утилиты в utils. Сервис отвечает на / (текст), /ping (JSON) и /fail (пример JSON-ошибки),
к каждому ответу добавляется заголовок X-Request-Id.

Запуск: `go run ./cmd/myapp`, сборка: `go build -o bin/myapp.exe ./cmd/myapp`. Порт задаётся переменной PORT (по умолчанию 8080).
