-- name: CreateFeed :one 
INSERT INTO feeds (id, user_id, name, url) 
VALUES ($1,$2,$3,$4)
RETURNING *;

-- name: GetFeeds :many
SELECT f.id, f.name, f.url, u.name AS user_name
FROM feeds f
JOIN users u ON f.user_id = u.id;