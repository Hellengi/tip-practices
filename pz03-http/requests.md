# Тестовые запросы (PowerShell, curl.exe)

1. `curl.exe -i http://localhost:8080/health` – 200, {"status":"ok"}
2. `curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{\"title\":\"Milk\"}'` – 201
3. `curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{\"title\":\"Report\"}'` – 201
4. `curl.exe -i "http://localhost:8080/tasks?q=milk"` – 200, одна задача
5. `curl.exe -i http://localhost:8080/tasks/1` – 200
6. `curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{}'` – 400
7. `curl.exe -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{\"title\":\"ok\"}'` – 422
8. `curl.exe -i http://localhost:8080/tasks/abc` – 400
9. `curl.exe -i http://localhost:8080/tasks/9999` – 404
10. `curl.exe -i -X PATCH http://localhost:8080/tasks/1 -d '{\"done\":true}'` – 200
11. `curl.exe -i -X DELETE http://localhost:8080/tasks/2` – 204
