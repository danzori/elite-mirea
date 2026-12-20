# MIREA Elite Training - Backend development in Go

## Practices

- Practice 1
    - [Experiments](./cmd/experiments)
    - [Card](./cmd/card)
    - [Time Converter](./cmd/time-converter)
    - [Average](./cmd/average)
- [Practice 2](./cmd/task-summary)
- [Practice 3](./cmd/task-model)
- [Practice 4](./cmd/task-cli)
- [Practice 5](./cmd/task-cli-json)
- [Practice 6](./sql)
- [Practice 7](./cmd/task-db)
- [Practice 8](./cmd/task-http)
- [Practice 9](./cmd/task-gin)
- [Practice 10](./cmd/task-api/practice-10)
- [Practice 11](./cmd/task-api/practice-11)
- Practice 12
    - [Early](./cmd/early)
    - [Early Fix](./cmd/early-fix) - Waits for the worker to finish.
    - [Wait](./cmd/wait)

## Run

### Practice 1

```sh
go run ./cmd/experiments
go run ./cmd/card
go run ./cmd/time-converter
go run ./cmd/average
```

### Practice 2

```sh
go run ./cmd/task-summary
```

### Practice 3

```sh
go run ./cmd/task-model
```

### Practice 4

```sh
go run ./cmd/task-cli
```

### Practice 5

```sh
go run ./cmd/task-cli-json
```

With a custom data file:

```sh
TASKS_FILE=my-tasks.json go run ./cmd/task-cli-json
```

### Practice 6

To start PostgreSQL, see [PostgreSQL Setup](#postgresql-setup).

```sh
docker compose exec postgres psql -U postgres -d tasks_lab
```

### Practice 7

To start PostgreSQL, see [PostgreSQL Setup](#postgresql-setup).

Apply migrations on the first run:

```sh
docker compose exec postgres psql -U postgres -d tasks_lab \
  -f /work/sql/01_schema.sql \
  -f /work/sql/02_seed.sql
```

```sh
TASKS_DSN='host=127.0.0.1 port=55432 user=postgres password=password dbname=tasks_lab sslmode=disable' \
go run ./cmd/task-db projects
```

### Practice 8

```sh
go run ./cmd/task-http
```

Example requests:

```sh
curl -i http://127.0.0.1:8080/health
curl -i http://127.0.0.1:8080/tasks
curl -i -X POST -H 'Content-Type: application/json' \
  -d '{"title":"Test","priority":2}' \
  http://127.0.0.1:8080/tasks
```

### Practice 9

```sh
go run ./cmd/task-gin
```

Example requests:

```sh
curl -i http://127.0.0.1:8080/health
curl -i -X POST -H 'Content-Type: application/json' \
  -d '{"title":"Test","priority":2}' \
  http://127.0.0.1:8080/api/v1/tasks
curl -i http://127.0.0.1:8080/api/v1/tasks
curl -i http://127.0.0.1:8080/api/v1/tasks/1
```

### Practice 10-11

To start PostgreSQL, see [PostgreSQL Setup](#postgresql-setup).

Apply migrations on the first run:

```sh
docker compose exec postgres psql -U postgres -d tasks_lab \
  -f /work/sql/01_schema.sql \
  -f /work/sql/02_seed.sql
```

**Practice 10**

```sh
TASKS_DSN='host=127.0.0.1 port=55432 user=postgres password=password dbname=tasks_lab sslmode=disable' \
go run ./cmd/task-api/practice-10
```

**Practice 11**

```sh
TASKS_DSN='host=127.0.0.1 port=55432 user=postgres password=password dbname=tasks_lab sslmode=disable' \
go run ./cmd/task-api/practice-11
```

Example requests:

```sh
curl -i http://127.0.0.1:8080/health
curl -i http://127.0.0.1:8080/api/v1/projects

curl -i -X POST -H 'Content-Type: application/json' \
  -d '{"project_id":1,"title":"Test","priority":2}' \
  http://127.0.0.1:8080/api/v1/tasks

curl -i 'http://127.0.0.1:8080/api/v1/tasks?project_id=1&status=new'
curl -i http://127.0.0.1:8080/api/v1/tasks/5

curl -i -X PUT -H 'Content-Type: application/json' \
  -d '{"title":"Test","status":"done","priority":2}' \
  http://127.0.0.1:8080/api/v1/tasks/5

curl -i http://127.0.0.1:8080/api/v1/tasks/5
curl -i -X DELETE http://127.0.0.1:8080/api/v1/tasks/5
curl -i http://127.0.0.1:8080/api/v1/tasks/5
```

### Practice 12

```sh
go run ./cmd/early
go run ./cmd/early-fix
go run ./cmd/wait
go test -race -timeout 10s ./internal/summary
```

## PostgreSQL Setup

```sh
docker compose up --wait
```