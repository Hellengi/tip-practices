# notes-api с документацией Swagger

```
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/api/main.go -o docs
$env:API_TOKEN="dev-token"
go run ./cmd/api
```

Документация: http://localhost:8080/docs/index.html. Создание, изменение и удаление требуют заголовок Authorization: Bearer dev-token.
