-- +goose Up
CREATE TABLE feed_follows (
  id UUID UNIQUE NOT NULL,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  feed_id UUID NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  PRIMARY KEY(user_id,feed_id)
);
CREATE INDEX idx_feed_follows_feed_id ON feed_follows(feed_id);

-- +goose Down
DROP TABLE feeds;