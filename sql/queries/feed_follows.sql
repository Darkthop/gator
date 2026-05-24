-- name: CreateFeedFollow :one
INSERT INTO feed_follows (id, created_at, updated_at, user_id,feed_id) VALUES (
  $1,
  $2,
  $3,
  $4,
  $5
) RETURNING user_id, feed_id, (SELECT name AS user_name FROM users WHERE id = user_id), (SELECT name AS feed_name FROM feeds WHERE id = feed_id);

-- name: GetFeedFollowsForUser :many
SELECT name AS feed_name FROM feeds WHERE id IN (SELECT feed_id FROM feed_follows WHERE feed_follows.user_id = $1);

-- name: DeleteFeedFollowForUser :exec
DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;