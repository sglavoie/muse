-- +goose Up
-- The playing track was persisted only by content hash, so a restart resolved
-- it to the first queue row holding that track. With the same track queued
-- twice (an Auto-DJ pick of a track that is also further up the queue),
-- playback resumed at the earlier copy and replayed every row after it.
-- 0 means unknown: restore then falls back to the first row with the hash.
ALTER TABLE session ADD COLUMN current_queue_id INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE session DROP COLUMN current_queue_id;
