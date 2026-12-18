# Embed migrations in the Go binary

Go resolves the pattern relative to the package containing the directive. The migration binary carries its SQL files into the container, so the Job needs no ConfigMap. Rebuild the migration image whenever you add SQL.

```go
//go:embed migrations/*.sql
var embedMigrations embed.FS
```

[Project example](../../request-counter/cmd/migrate/main.go)
