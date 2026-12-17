docker compose up -d --wait
$env:DB_DSN = "postgres://test:test@127.0.0.1:54321/notes_test?sslmode=disable"
go test -count=1 -v ./integration/...
$code = $LASTEXITCODE
docker compose down -v
exit $code
