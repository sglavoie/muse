package db

import (
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/sglavoie/muse/internal/radio"
)

// QueueRow holds a single queue entry joined with its track metadata.
// Used by ReadQueue to return typed results that callers convert into
// player.QueueTrack and queue.Entry slices.
type QueueRow struct {
	ID             int64
	Hash           string
	Path           string
	Artist         string
	Title          string
	Album          string
	Genre          string
	AlbumArtist    string
	Missing        bool
	DurationMs     int64
	Position       int64
	SourcePlaylist string
	TrackNumber    int
	DiscNumber     int
	// DJOwned reports that the DJ chose this entry and may replace it on a
	// refresh. It is read from the stored provenance flag, never inferred from
	// SourcePlaylist: that field is a display label, so a playlist the user
	// named "Radio" and every row written before migration 024 read as false
	// and stay protected.
	DJOwned bool
	// DJReasons is the planner's explanation for a DJ selection, empty for
	// manual entries. A stored value this build cannot parse reads as empty and
	// is logged; the row itself is still returned, because losing a queue entry
	// is far worse than losing its explanation.
	DJReasons radio.Reasons
}

// SessionRow holds the persisted session state from the single session row.
// CurrentHash is empty when no track was current at the time of the last save.
type SessionRow struct {
	RepeatMode  string
	Shuffle     bool
	RadioMode   bool
	CurrentHash string
	// CurrentQueueID is the queue row that was playing, 0 when unknown (a
	// session saved before the column existed). It tells apart two queue rows
	// holding the same track, which CurrentHash cannot.
	CurrentQueueID int64
	PositionMs     int64
	Volume         float64
}

// ReadQueue returns all active (non-deleted) queue entries ordered by
// position, joined with track metadata. Returns an empty slice (not an error)
// when the queue is empty.
//
// Ordering is always by position (original insertion order). The legacy
// shuffle_position column is retained for schema compatibility but is no longer
// read or regenerated; shuffle playback order is Go-owned by the player.
func (d *DB) ReadQueue() ([]QueueRow, error) {
	rows, err := d.Query(`
		SELECT q.id, t.hash, t.path, t.artist, t.title, t.album,
		       CASE WHEN q.missing != 0 OR t.missing != 0 THEN 1 ELSE 0 END,
		       t.duration_ms, q.position, q.source_playlist, t.track_number, t.disc_number,
		       q.dj_owned, q.dj_reasons, t.album_artist, t.genre
		FROM queue q
		JOIN tracks t ON q.track_hash = t.hash
		WHERE q.deleted_at IS NULL
		ORDER BY q.position
	`)
	if err != nil {
		return nil, fmt.Errorf("db: read queue: %w", err)
	}
	defer rows.Close()

	result := make([]QueueRow, 0)
	for rows.Next() {
		var row QueueRow
		var missing int
		var djOwned int
		var djReasons string
		if err := rows.Scan(&row.ID, &row.Hash, &row.Path, &row.Artist, &row.Title, &row.Album, &missing, &row.DurationMs, &row.Position, &row.SourcePlaylist, &row.TrackNumber, &row.DiscNumber, &djOwned, &djReasons, &row.AlbumArtist, &row.Genre); err != nil {
			return nil, fmt.Errorf("db: read queue row: %w", err)
		}
		row.Missing = missing != 0
		row.DJOwned = djOwned != 0
		if reasons, err := decodeQueueReasons(djReasons); err != nil {
			slog.Warn("db: read queue: unreadable selection reasons", "queue_id", row.ID, "err", err)
		} else {
			row.DJReasons = reasons
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// ReadSession reads the single session row and returns the persisted state.
// Returns nil (no error) when no session row exists.
func (d *DB) ReadSession() (*SessionRow, error) {
	var row SessionRow
	var currentHash sql.NullString
	var shuffle int
	var radioMode int
	err := d.QueryRow(`
		SELECT repeat_mode, shuffle, radio_mode, current_hash, current_queue_id, position_ms, volume
		FROM session WHERE id = 1
	`).Scan(&row.RepeatMode, &shuffle, &radioMode, &currentHash, &row.CurrentQueueID, &row.PositionMs, &row.Volume)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("db: read session: %w", err)
	}
	row.Shuffle = shuffle != 0
	row.RadioMode = radioMode != 0
	if currentHash.Valid {
		row.CurrentHash = currentHash.String
	}
	return &row, nil
}
