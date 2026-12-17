# pz16-integration

API заметок и интеграционные тесты с PostgreSQL в Docker.

Все шаги сразу (PowerShell): `./test.ps1`. По отдельности:

```
docker compose up -d --wait
$env:DB_DSN="postgres://test:test@127.0.0.1:54321/notes_test?sslmode=disable"
go test -count=1 -v ./integration/...
docker compose down -v
```

Если Docker установлен внутри WSL, команды docker выполняются с префиксом `wsl -u root`. Без переменной DB_DSN тесты пропускаются. Перед каждым тестом таблица notes очищается, поэтому база должна быть тестовой: в DSN проверяется суффикс _test.
