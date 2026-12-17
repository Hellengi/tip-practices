# pz9-auth

Регистрация и вход с хешированием паролей bcrypt.

```
$env:DB_DSN="postgres://student:student@127.0.0.1:5434/pz9?sslmode=disable"
$env:BCRYPT_COST="12"
$env:APP_ADDR=":8080"
go run ./cmd/api
```

Таблица users создаётся автоматически.
