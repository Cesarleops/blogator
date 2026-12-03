-- +goose Up
SELECT 'up SQL query';
CREATE TABLE feeds (
    id UUID PRIMARY KEY NOT NULL,
    user_id UUID NOT NULL,
    name VARCHAR NOT NULL,
    url VARCHAR UNIQUE NOT NULL,

    CONSTRAINT fk_user_id 
        FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE 
);

-- +goose Down
SELECT 'down SQL query';

DROP TABLE feeds;