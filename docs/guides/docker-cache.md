# Reuse downloaded Go modules

Docker can reuse the module download layer when only application code changes. Copy the dependency files first, then copy each command’s source in its own build stage.

```dockerfile
COPY go.mod go.sum ./
RUN go mod download
```

[Project example](../../request-counter/Dockerfile)
