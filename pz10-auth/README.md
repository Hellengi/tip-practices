# pz10-auth

JWT-аутентификация: access и refresh токены, роли, правило доступа к своему профилю.

```
$env:JWT_SECRET="dev-secret-dev-secret-dev-secret-1"
$env:ACCESS_TTL="15m"
$env:REFRESH_TTL="168h"
$env:APP_PORT="8080"
go run ./cmd/server
```

Учебные пользователи: admin@example.com и user@example.com, пароль secret123.
