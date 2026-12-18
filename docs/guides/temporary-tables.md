# Isolate PostgreSQL integration tests

A temporary table belongs to one database session. The test passes the same connection to the HTTP handlers so their queries use the temporary counter. A pool could send a request to a different session and reach the permanent table instead.

```go
if _, err := conn.Exec(ctx, "CREATE TEMP TABLE counter (id BIGSERIAL PRIMARY KEY, time TIMESTAMPTZ NOT NULL DEFAULT NOW())"); err != nil {
	t.Fatal(err)
}
```

[Project example](../../request-counter/cmd/server/main_test.go)
