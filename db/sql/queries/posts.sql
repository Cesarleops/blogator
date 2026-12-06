-- name: CreatePost :one
INSERT INTO posts (id, feed_id, title, url, description, published_at)
VALUES ($1,$2,$3,$4,$5,$6)
RETURNING *;

-- name: GetUserPosts :many
SELECT p.* FROM posts p 
INNER JOIN feeds f 
ON p.feed_id = f.id
WHERE f.user_id = $1
LIMIT $2;