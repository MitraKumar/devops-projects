# Wait for PostgreSQL in Docker Compose

A running container can still be initializing PostgreSQL. The Compose health check lets `--wait` hold the next command until the database accepts connections. From `request-counter/`, run the migration before starting the server.

```sh
docker compose up -d --wait postgres && make migrate && make run
```

[Project example](../../request-counter/compose.yml)
