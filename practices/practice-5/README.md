# Practice 5

---

## Run

```sh
go run ./cmd/task-cli-json
```

With a manually created JSON file:

```sh
TASKS_FILE=my-tasks.json go run ./cmd/task-cli-json
```

## Одновременный запуск

Каждый экземпляр загружает свою копию задач и сохраняет её целиком.
Если оба используют один файл, последнее сохранение может затереть изменения другого экземпляра.