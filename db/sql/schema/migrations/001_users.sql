-- +goose Up
CREATE TABLE users (
    id UUID PRIMARY KEY NOT NULL,
    name VARCHAR UNIQUE NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);

-- +goose Down
DROP TABLE users;