-- +goose Up
CREATE TABLE users (
    id UUID,
    name VARCHAR UNIQUE,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- +goose Down
DROP TABLE users;