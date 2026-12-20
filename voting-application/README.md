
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

# API Design

- POST /api/polls
Creates poll
Request
{
    question: "King / Doomsday?"
    option: {
        a: Doomsday
        b: King
    }
}
Response
{
    "status": 201
}

- POST /api/polls/{poll_id}
Cast vote to a poll
Request
{
    option: "a"
}
Response
{
    "status": 202
}

- GET  /api/polls/{poll_id} - Get Vote Result
Response
{
    "votes": {
        "a": 21
        "b": 34
    }
}



# UI Navigation

- /               -> List of Polls
- /poll           -> Creates a Poll
- /poll/{poll_id} -> Two sections Top Section users can cast vote & bottom section users can view the result.