# pprof-lab

```
go run ./cmd/api
hey -n 100 -c 8 http://localhost:8080/work
go tool pprof -top "http://localhost:8080/debug/pprof/profile?seconds=10"
go test -bench . -benchmem ./...
```
