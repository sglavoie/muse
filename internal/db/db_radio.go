package db

import "fmt"

// RecentPlay is one track's most recent counted play or accepted DJ pick.
type RecentPlay struct {
	Hash     string
	PlayedAt int64 // Unix seconds
}

// ReadRecentPlays returns the newest limit tracks heard or picked since the
// cutoff, oldest first by each track's latest counted play or accepted DJ pick.
//
// Radio's recent-history avoidance lives in memory and would start empty on
// every launch, so tracks heard in a previous session would carry no penalty.
// Seeding it at restore is what this reader exists for. The window is a time
// span rather than a count: with a count, a long session pushed earlier tracks
// out of the history, and the same top-ranked tracks came straight back on the
// next launch.
//
// Reads the counted-only play_history view: a skipped track was not really
// "recently heard" and should not be avoided because of the skip.
func (d *DB) ReadRecentPlays(since int64, limit int) ([]RecentPlay, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := d.Query(`
		SELECT track_hash, last_at FROM (
		    SELECT track_hash, MAX(played_at) AS last_at
		    FROM (
		        SELECT track_hash, played_at FROM play_history WHERE played_at >= ?
		        UNION ALL
		        SELECT hash, last_dj_pick_at FROM tracks WHERE last_dj_pick_at >= ?
		    )
		    GROUP BY track_hash
		    ORDER BY last_at DESC, track_hash
		    LIMIT ?
		)
		ORDER BY last_at ASC, track_hash`, since, since, limit)
	if err != nil {
		return nil, fmt.Errorf("db: read recent plays: %w", err)
	}
	defer rows.Close()

	var out []RecentPlay
	for rows.Next() {
		var p RecentPlay
		if err := rows.Scan(&p.Hash, &p.PlayedAt); err != nil {
			return nil, fmt.Errorf("db: scan recent play: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
