# Give each Goose migration a version

In `001_create_counter.sql`, the prefix supplies version 1 and the underscore separates it from the description. Goose records applied versions. Once a database has applied version 1, put the next change in a new file such as `002_add_index.sql`.

```sql
-- +goose Up
CREATE TABLE IF NOT EXISTS counter (
    id BIGSERIAL PRIMARY KEY,
    time TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

[Project example](../../request-counter/cmd/migrate/migrations/001_create_counter.sql)
