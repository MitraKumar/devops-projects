# Request Counter

Each POST records one request in PostgreSQL. GET returns the total number of stored rows.

## Run locally

```sh
docker compose up -d --wait postgres
go run ./cmd
```

The server listens on port 8080 and uses the default Compose database settings.
Set `DATABASE_URL` to override the connection string. Compose runs
`migrations/01.sql` when it initializes a new database volume.

PostgreSQL is available on 127.0.0.1 port 5432. If you override `POSTGRES_PORT`, set `DATABASE_URL` to match.

## Record a request

```sh
curl -i -X POST http://localhost:8080/requests
```

No body is required. A successful insert returns HTTP 201 with the new row ID, such as `{"id":1}`.

## Read the count

```sh
curl http://localhost:8080/requests/count
```

Returns HTTP 200 with the total, such as `{"count":1}`. Reading the count does not increment it.

## Integration test

The test uses a connection-local temporary table and skips when `TEST_DATABASE_URL` is unset.

```sh
TEST_DATABASE_URL='postgres://user:password@localhost:5432/counter?sslmode=disable' go test ./...
```
