-- +goose Up
CREATE TABLE posts (
    id UUID PRIMARY KEY,
    feed_id UUID NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    url TEXT UNIQUE NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT NOW() NOT NULL,
    published_at TIMESTAMP NOT NULL
);

-- +goose Down
DROP TABLE posts;
