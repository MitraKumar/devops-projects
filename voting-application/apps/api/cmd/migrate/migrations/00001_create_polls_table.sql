-- +goose Up
CREATE TABLE polls (
    id BIGSERIAL PRIMARY KEY,
    question TEXT NOT NULL CHECK (btrim(question) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE poll_options (
    id BIGSERIAL PRIMARY KEY,
    poll_id BIGINT NOT NULL REFERENCES polls(id) ON DELETE CASCADE,
    option_key TEXT NOT NULL CHECK (btrim(option_key) <> ''),
    option TEXT NOT NULL CHECK (btrim(option) <> ''),
    UNIQUE (poll_id, option_key)
);

CREATE TABLE votes (
    event_id UUID PRIMARY KEY,
    option_id BIGINT NOT NULL REFERENCES poll_options(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX votes_option_id_idx ON votes(option_id);

-- +goose Down
DROP TABLE votes, poll_options, polls;
