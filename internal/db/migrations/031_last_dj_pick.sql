-- +goose Up
ALTER TABLE tracks ADD COLUMN last_dj_pick_at INTEGER;

-- Only visible DJ-owned rows prove a batch was accepted. Rejected and
-- discarded preparations can also leave tombstones behind.
UPDATE tracks SET last_dj_pick_at = picks.last_at
FROM (
    SELECT track_hash, MAX(added_at) AS last_at FROM queue
    WHERE dj_owned = 1 AND deleted_at IS NULL
    GROUP BY track_hash
) AS picks
WHERE tracks.hash = picks.track_hash;

CREATE INDEX tracks_last_dj_pick_idx ON tracks(last_dj_pick_at)
    WHERE last_dj_pick_at IS NOT NULL;

-- +goose Down
DROP INDEX tracks_last_dj_pick_idx;
ALTER TABLE tracks DROP COLUMN last_dj_pick_at;
