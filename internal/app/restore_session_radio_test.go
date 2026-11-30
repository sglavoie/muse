package app_test

import (
	"testing"
	"time"

	"github.com/sglavoie/muse/internal/db"
	"github.com/sglavoie/muse/internal/tui"
)

// TestRestoreSessionSeedsRecentPlays verifies that RestoreSession carries the
// tracks played within the recent window into RecentPlays, oldest-first, so
// radio's in-memory avoidance is no longer empty after a restart.
func TestRestoreSessionSeedsRecentPlays(t *testing.T) {
	h := newRestoreSessionHarness(t)
	path := h.writeAudioFile("a.flac")
	h.insertTrackAndQueue("h1", path, "Alice", "One", 0)
	h.insertTrackAndQueue("h2", path, "Alice", "Two", 1)

	now := time.Now().Unix()
	if _, err := h.database.Exec(
		`INSERT INTO play_events (track_hash, played_at, listened_secs, completion_rate, counted)
		 VALUES ('h1', ?, 60, 0.9, 1), ('h2', ?, 60, 0.9, 1)`, now-20, now-10); err != nil {
		t.Fatalf("insert play events: %v", err)
	}

	restored := h.restore()

	want := []db.RecentPlay{{Hash: "h1", PlayedAt: now - 20}, {Hash: "h2", PlayedAt: now - 10}}
	if len(restored.RecentPlays) != len(want) {
		t.Fatalf("RecentPlays = %v, want %v", restored.RecentPlays, want)
	}
	for i := range want {
		if restored.RecentPlays[i] != want[i] {
			t.Fatalf("RecentPlays = %v, want %v", restored.RecentPlays, want)
		}
	}
}

// TestRestoreSessionRecentPlaysBoundedByWindow verifies that a play older than
// tui.RadioRecentWindow is not carried into the restored history, while one
// just inside it is, however many plays separate them.
func TestRestoreSessionRecentPlaysBoundedByWindow(t *testing.T) {
	h := newRestoreSessionHarness(t)
	path := h.writeAudioFile("a.flac")
	h.insertTrackAndQueue("stale", path, "Alice", "One", 0)
	h.insertTrackAndQueue("inside", path, "Alice", "Two", 1)

	now := time.Now()
	stale := now.Add(-tui.RadioRecentWindow - time.Hour).Unix()
	inside := now.Add(-tui.RadioRecentWindow + time.Hour).Unix()
	if _, err := h.database.Exec(
		`INSERT INTO play_events (track_hash, played_at, listened_secs, completion_rate, counted)
		 VALUES ('stale', ?, 60, 0.9, 1), ('inside', ?, 60, 0.9, 1)`, stale, inside); err != nil {
		t.Fatalf("insert play events: %v", err)
	}

	restored := h.restore()

	if len(restored.RecentPlays) != 1 || restored.RecentPlays[0].Hash != "inside" {
		t.Fatalf("RecentPlays = %v, want only inside", restored.RecentPlays)
	}
}

// TestRestoreSessionRecentPlaysEmptyHistory verifies that an empty play
// history leaves RecentPlays empty instead of failing the restore.
func TestRestoreSessionRecentPlaysEmptyHistory(t *testing.T) {
	h := newRestoreSessionHarness(t)

	restored := h.restore()

	if len(restored.RecentPlays) != 0 {
		t.Errorf("RecentPlays = %v, want empty", restored.RecentPlays)
	}
}
