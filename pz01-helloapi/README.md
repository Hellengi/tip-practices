# helloapi

Минимальный HTTP-сервис на Go (net/http) с внешней зависимостью github.com/google/uuid.

## Требования
- Go 1.22+

## Запуск и сборка
```
go run ./cmd/server
go build -o helloapi.exe ./cmd/server
.\helloapi.exe
```
Порт задаётся переменной окружения APP_PORT (по умолчанию 8080):
```
$env:APP_PORT="8081"; go run ./cmd/server
```

## Примеры запросов
```
curl.exe http://localhost:8080/hello
curl.exe http://localhost:8080/user
curl.exe http://localhost:8080/health
```

## Структура
```
helloapi/
  cmd/server/main.go
  go.mod
  go.sum
  README.md
```
