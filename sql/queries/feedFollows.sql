-- name: GetFeedFollowsByUserID :many
SELECT feeds.* FROM feed_follows JOIN feeds ON feed_follows.feed_id = feeds.id WHERE feed_follows.user_id = $1;

-- name: CreateFeedFollow :one
INSERT INTO feed_follows (id, user_id, feed_id, created_at, updated_at)
VALUES ($1, $2, $3, NOW(), NOW())
RETURNING *;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;

-- name: GetFeedFollow :one
SELECT * FROM feed_follows WHERE id = $1;