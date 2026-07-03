-- name: CreatePost :one
INSERT INTO posts (id, feed_id, title, url, description, published_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, NOW())
RETURNING *;

-- name: GetUserFollowedPosts :many
SELECT posts.* FROM feed_follows JOIN posts ON feed_follows.feed_id = posts.feed_id WHERE feed_follows.user_id = $1;