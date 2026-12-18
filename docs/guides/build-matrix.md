# Build two Docker targets with one matrix

Each entry in `matrix.include` pairs a Dockerfile target with its image name. GitHub Actions runs the same steps in two independent jobs that can run in parallel. Pairing the values explicitly prevents building the server under the migration image name.

```yaml
strategy:
  matrix:
    include:
      - target: server
        image: request-counter
      - target: migrations
        image: request-counter-migrations
```

[Workflow example](../../.github/workflows/request-counter-build.yml)
