-- name: CreateFeed :one 
INSERT INTO feeds (id, user_id, name, url) 
VALUES ($1,$2,$3,$4)
RETURNING *;

-- name: GetFeeds :many
SELECT f.id, f.name, f.url, u.name AS user_name
FROM feeds f
JOIN users u ON f.user_id = u.id;

-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, user_id, feed_id, created_at,updated_at)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING * 
)
SELECT iff.*, u.name AS user_name, f.name AS feed_name
FROM inserted_feed_follow iff
INNER JOIN users u ON u.id = iff.user_id
INNER JOIN feeds f ON f.id = iff.feed_id;

-- name: GetFeedByUrl :one
SELECT * FROM feeds WHERE url = $1;

-- name: MarkFeedFetched :exec
UPDATE feeds 
SET last_fetched_at = $1, updated_at = NOW()
WHERE id = $2;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds 
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT 1;