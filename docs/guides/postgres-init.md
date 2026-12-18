# Wait for PostgreSQL before starting a container

The init container retries until PostgreSQL accepts connections. This check can succeed on an empty database, so the application also [waits for the migration Job](migration-completion.md).

```sh
until pg_isready -h postgres -p 5432 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -t 3; do
  sleep 2
done
```

[Project example](../../request-counter/infra/k8s/wait-for-postgres.yaml)
