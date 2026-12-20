
Distributed voting application to cast/view voting results.

# Functional Requirement

- User can create Poll
- User can cast vote
- User can view results

# Architecture

- This will be a microservice architecture
- api: Handles creating api's for creating poll, casting vote & getting vote result.
    - Golang
    - RabbitMQ [When casting vote, it will be added as an event to queue]
- web: Connects to the API & shows the result.
    - NextJS
- worker: It will fetch events from queue and add it to postgres db

# Run locally

From `voting-application`, start the dependencies and apply the migration.

```sh
docker compose up -d --wait
go -C apps/api run ./cmd/migrate
go -C apps/api run ./cmd/server
```

In another terminal, run `go -C apps/worker run .`. The defaults match Compose. Set `DATABASE_URL`, `RABBITMQ_URL` and `VOTE_QUEUE` to override them.

Run `npm ci --prefix apps/web` and `npm run dev --prefix apps/web` from `voting-application`. Open http://localhost:3000 and select or create a poll. The Next.js server uses `API_URL` (default `http://localhost:8080`).

# Docker images

Run these builds from `voting-application`. Each service directory is its own build context.

```sh
docker build --target migrations -t voting-migrations:1.0 apps/api
docker build -t voting-api:1.0 apps/api
docker build -t voting-worker:1.0 apps/worker
docker build -t voting-web:1.0 apps/web
```

Run the migration image once before starting the API and worker. Set `DATABASE_URL` for all three and `RABBITMQ_URL` for the API and worker. On a shared Docker network, use the database and broker service names as hosts. Set `API_URL=http://api:8080` on the web container when the API is named `api`. Publish port 3000 for the browser.

# API Design

Use the returned `poll_id` in place of `1` below. Each poll needs a question and at least two options.

```sh
url=http://localhost:8080/api/v1/polls
curl "$url" # List polls, newest first
curl "$url" -H 'Content-Type: application/json' -d '{"question":"King or Doomsday?","option":{"a":"Doomsday","b":"King"}}'
# {"poll_id":1,"status":201}

curl "$url/1" -H 'Content-Type: application/json' -d '{"option":"a"}'
# {"status":202}

curl "$url/1"
# {"option":{"a":"Doomsday","b":"King"},"poll_id":1,"question":"King or Doomsday?","votes":{"a":1,"b":0}}
```

A 202 response means RabbitMQ confirmed the vote. Results update once the worker stores it. PostgreSQL counts each queue event once, even after redelivery. Each new HTTP submission counts as a separate vote.

# UI navigation

- /               -> List of Polls
- /poll           -> Creates a Poll
- /poll/{poll_id} -> Two sections Top Section users can cast vote & bottom section users can view the result.