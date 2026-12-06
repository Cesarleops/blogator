-- +goose Up
SELECT 'up SQL query';

ALTER TABLE feeds
ADD COLUMN last_fetched_at TIMESTAMP;
-- +goose Down
SELECT 'down SQL query';
ALTER TABLE feeds DROP COLUMN last_fetched_at;