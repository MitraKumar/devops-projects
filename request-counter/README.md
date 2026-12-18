# Request Counter

Each POST records one request in PostgreSQL. GET returns the total number of stored rows.

## Run locally

```sh
docker compose up -d --wait postgres
make migrate
make run
```

The server listens on port 8080 and uses the default Compose database settings.
Set `DATABASE_URL` to override the connection string.

PostgreSQL is available on 127.0.0.1 port 5432. If you override `POSTGRES_PORT`, set `DATABASE_URL` to match.

## Build Docker images

Run `make images` to build both images used by the Kubernetes manifests.
To build either target independently, run its command below.

```sh
docker build --target migrations -t request-counter-migrations:1.0 .
docker build --target server -t request-counter:1.0 .
```

The default target is `server`. The migration image runs Goose once against
`DATABASE_URL` and exits. Add numbered SQL files such as `002_add_index.sql`
under `cmd/migrate/migrations/` and rebuild the migration image to embed them.
For subsequent Kubernetes releases, use a fresh image tag and recreate the
completed migration Job to run the new migrations.

## Pull images from GitHub Container Registry

Every push to `main` triggers the [image workflow](../.github/workflows/request-counter-build.yml), including documentation changes. After both jobs succeed, check out the corresponding commit and pull the two images using its full SHA. Private packages require a Docker login to `ghcr.io` with package read access.

```sh
sha=$(git rev-parse HEAD)
docker pull "ghcr.io/mitrakumar/request-counter:$sha"
docker pull "ghcr.io/mitrakumar/request-counter-migrations:$sha"
```

The workflow publishes images only. The Kubernetes manifests still reference the local `1.0` tags.

## Record a request

```sh
curl -i -X POST http://localhost:8080/requests
```

No body is required. A successful insert returns HTTP 201 with the new row ID, such as `{"id":1}`.

## Read the count

```sh
curl http://localhost:8080/requests
```

Returns HTTP 200 with the total, such as `{"count":1}`. Reading the count does not increment it.

## Integration test

The test uses a connection-local temporary table and skips when `TEST_DATABASE_URL` is unset.

```sh
TEST_DATABASE_URL='postgres://user:password@localhost:5432/counter?sslmode=disable' go test ./...
```
