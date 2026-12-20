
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
go run ./apps/api/cmd/migrate
go run ./apps/api/cmd/server
```

In another terminal, run `go run ./apps/worker`. The defaults match Compose. Set `DATABASE_URL`, `RABBITMQ_URL` and `VOTE_QUEUE` to override them.

# API Design

Use the returned `poll_id` in place of `1` below. Each poll needs a question and at least two options.

```sh
url=http://localhost:8080/api/v1/polls
curl "$url" -H 'Content-Type: application/json' -d '{"question":"King or Doomsday?","option":{"a":"Doomsday","b":"King"}}'
# {"poll_id":1,"status":201}

curl "$url/1" -H 'Content-Type: application/json' -d '{"option":"a"}'
# {"status":202}

curl "$url/1"
# {"option":{"a":"Doomsday","b":"King"},"poll_id":1,"question":"King or Doomsday?","votes":{"a":1,"b":0}}
```

A 202 response means RabbitMQ confirmed the vote. Results update once the worker stores it. PostgreSQL counts each queue event once, even after redelivery. Each new HTTP submission counts as a separate vote.

# UI Navigation

- /               -> List of Polls
- /poll           -> Creates a Poll
- /poll/{poll_id} -> Two sections Top Section users can cast vote & bottom section users can view the result.