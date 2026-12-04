package app_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sglavoie/muse/internal/app"
	"github.com/sglavoie/muse/internal/db"
	"github.com/sglavoie/muse/internal/player"
	"github.com/sglavoie/muse/internal/tui"
	"github.com/sglavoie/muse/internal/tui/queue"
)

// duplicateRestored is a queue holding track "dup" twice, at index 0 (row 10)
// and index 2 (row 30): the shape an Auto-DJ pick leaves when it queues a track
// that is also further up the queue.
func duplicateRestored(queueID int64) *app.RestoredSession {
	return &app.RestoredSession{
		QueueEntries: []queue.Entry{
			{ID: 10, Hash: "dup", Path: "/m/dup.mp3", Title: "Dup"},
			{ID: 20, Hash: "mid", Path: "/m/mid.mp3", Title: "Mid"},
			{ID: 30, Hash: "dup", Path: "/m/dup.mp3", Title: "Dup"},
			{ID: 40, Hash: "next", Path: "/m/next.mp3", Title: "Next"},
		},
		PlayerTracks: []player.QueueTrack{
			{Hash: "dup", Path: "/m/dup.mp3", QueueID: 10},
			{Hash: "mid", Path: "/m/mid.mp3", QueueID: 20},
			{Hash: "dup", Path: "/m/dup.mp3", QueueID: 30},
			{Hash: "next", Path: "/m/next.mp3", QueueID: 40},
		},
		CurrentHash:    "dup",
		CurrentQueueID: queueID,
	}
}

// TestApplyRestoredSession_DuplicateTrackResumesOnSavedRow verifies that a
// restart while the second copy of a queued-twice track is playing resumes on
// that copy. Resolving the hash to the first copy made playback continue from
// there and replay every row between the two copies.
func TestApplyRestoredSession_DuplicateTrackResumesOnSavedRow(t *testing.T) {
	model := tui.New(context.Background())
	mgr := &mockPlayer{}
	app.ApplyRestoredSession(&model, mgr, duplicateRestored(30), &mockPlaylistReader{}, nil, 75)

	if !mgr.indexSet || mgr.currentIndex != 2 {
		t.Errorf("player anchor = %d (set=%v), want 2", mgr.currentIndex, mgr.indexSet)
	}
	if got := model.PlaybackCurrentIndex(); got != 2 {
		t.Errorf("model PlaybackCurrentIndex = %d, want 2", got)
	}
}

// TestApplyRestoredSession_DuplicateTrackFallsBackToFirstRow covers sessions
// saved before the row was recorded, and a saved row that has since been
// removed: the first copy is the only sensible anchor left.
func TestApplyRestoredSession_DuplicateTrackFallsBackToFirstRow(t *testing.T) {
	for _, tc := range []struct {
		name    string
		queueID int64
	}{
		{"no saved row", 0},
		{"saved row gone", 99},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := tui.New(context.Background())
			mgr := &mockPlayer{}
			app.ApplyRestoredSession(&model, mgr, duplicateRestored(tc.queueID), &mockPlaylistReader{}, nil, 75)
			if got := model.PlaybackCurrentIndex(); got != 0 {
				t.Errorf("model PlaybackCurrentIndex = %d, want 0", got)
			}
		})
	}
}

// TestRunRestoresDuplicateTrackOnSavedRow round-trips the playing row through
// the session table: written by UpdateSessionPosition, read back at startup,
// and used to restore the player on the second copy's file position.
func TestRunRestoresDuplicateTrackOnSavedRow(t *testing.T) {
	dirs := setupDirs(t)
	installLogger(t)

	database := openTestDB(t, dirs)
	dupPath := filepath.Join(dirs.Runtime, "dup.mp3")
	midPath := filepath.Join(dirs.Runtime, "mid.mp3")
	for _, p := range []string{dupPath, midPath} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	insertTrack(t, database, "hash-dup", dupPath, "A", "Dup")
	insertTrack(t, database, "hash-mid", midPath, "A", "Mid")
	insertQueueEntry(t, database, "hash-dup", 1000)
	insertQueueEntry(t, database, "hash-mid", 2000)
	second := insertQueueEntry(t, database, "hash-dup", 3000)

	w := db.NewWriter(t.Context(), database.DB)
	if err := w.UpdateSessionPosition("hash-dup", second, 7000); err != nil {
		t.Fatalf("UpdateSessionPosition: %v", err)
	}
	database.Close()

	result, err := app.Run(context.Background(), dirs, noopDeps())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	closeRunResult(t, result)

	if got := result.Restored.CurrentQueueID; got != second {
		t.Fatalf("CurrentQueueID = %d, want %d", got, second)
	}
	model := tui.New(context.Background())
	app.ApplyRestoredSession(&model, &mockPlayer{}, result.Restored, &mockPlaylistReader{}, nil, 75)
	if got := model.PlaybackCurrentIndex(); got != 2 {
		t.Errorf("model PlaybackCurrentIndex = %d, want 2 (the second copy)", got)
	}
}
