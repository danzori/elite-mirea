# Practice 7

## Run

Start PostgreSQL:

```sh
docker compose up --wait
```

Apply migrations on the first run:

```sh
docker compose exec postgres psql -U postgres -d tasks_lab \
  -f /work/migrations/01_schema.sql \
  -f /work/migrations/02_seed.sql
```

Run the application:

```sh
TASKS_DSN='host=127.0.0.1 port=55432 user=postgres password=password dbname=tasks_lab sslmode=disable' \
go run ./cmd/task-db projects
```