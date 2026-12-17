param([string]$target = "run")
switch ($target) {
    "run"   { go run ./cmd/server }
    "build" { go build -o bin/server.exe ./cmd/server }
    "test"  { go test ./... -v }
}
