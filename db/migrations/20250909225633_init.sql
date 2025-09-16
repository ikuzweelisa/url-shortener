-- +goose Up
CREATE TABLE IF NOT EXISTS urls(
    id uuid PRIMARY KEY,
    url TEXT NOT NULL UNIQUE,
    original_url TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
    );

-- +goose Down
DROP TABLE IF EXISTS urls;
