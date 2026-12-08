package db_test

import (
	"testing"
	"time"

	"github.com/sglavoie/muse/internal/db"
)

func TestReadRecentPlays_RestoresDJPickAfterQueueClear(t *testing.T) {
	p := newDJProcess(t)
	since := time.Now().Unix()
	batch := prepareDJBatch(t, p.w, djEntries(t, p.d, "picked"))
	acceptDJBatch(t, p.w, batch, db.DJCommit{})
	prepareDJBatch(t, p.w, djEntries(t, p.d, "pending"))
	if _, err := p.w.AppendTrack(djTrack(t, p.d, "manual"), "Radio"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.w.ClearQueueSoft(); err != nil {
		t.Fatal(err)
	}
	p = p.relaunch(t)
	if err := p.w.PurgeDeletedQueueEntries(time.Now().Unix() + 1); err != nil {
		t.Fatal(err)
	}
	plays, err := p.d.ReadRecentPlays(since, 10)
	if err != nil {
		t.Fatal(err)
	}
	assertHashes(t, "restored recent tracks", recentHashes(plays), []string{"picked"})
	if n := countRows(t, p.d, `SELECT COUNT(*) FROM play_events`); n != 0 {
		t.Errorf("recorded %d listens for an unplayed batch", n)
	}
}

func TestMigrate_BackfillsOnlyVisibleDJPicks(t *testing.T) {
	d, w := openTagDB(t)
	prep := prepareDJBatch(t, w, djEntries(t, d, "picked", "picked"))
	acceptDJBatch(t, w, prep, db.DJCommit{})
	if _, err := w.AppendTrack(djTrack(t, d, "manual"), "Radio"); err != nil {
		t.Fatal(err)
	}
	rejected := prepareDJBatch(t, w, djEntries(t, d, "rejected"))
	if err := w.RejectDJBatch(rejected); err != nil {
		t.Fatal(err)
	}
	prepareDJBatch(t, w, djEntries(t, d, "pending"))

	migrateDownTo(t, d, 30)
	if _, err := d.Exec(`UPDATE queue SET added_at = id`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(d.DB); err != nil {
		t.Fatal(err)
	}
	plays, err := d.ReadRecentPlays(0, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := db.RecentPlay{Hash: "picked", PlayedAt: prep.IDs[1]}
	if len(plays) != 1 || plays[0] != want {
		t.Fatalf("restored picks after upgrade = %v, want [%v]", plays, want)
	}
}

// TestReadRecentPlays_OldestFirstDeduped verifies that the reader
// returns one entry per track, ordered oldest-first by the track's most recent
// counted play, so the result can be appended straight into radio's ring.
func TestReadRecentPlays_OldestFirstDeduped(t *testing.T) {
	d := openMigratedDB(t)
	now := time.Now().Unix()
	for _, h := range []string{"h1", "h2", "h3"} {
		insertTrack(t, d, h, "/"+h+".flac")
	}
	w := newWriter(t, d)

	records := []db.PlayRecord{
		{Hash: "h1", PlayedAt: now - 300, ListenedSecs: 60, Counted: true},
		{Hash: "h2", PlayedAt: now - 200, ListenedSecs: 60, Counted: true},
		{Hash: "h3", PlayedAt: now - 100, ListenedSecs: 60, Counted: true},
		// h1 heard again most recently: it must sort last, exactly once.
		{Hash: "h1", PlayedAt: now - 50, ListenedSecs: 60, Counted: true},
	}
	for _, p := range records {
		if err := w.RecordListen(p); err != nil {
			t.Fatalf("RecordListen %s: %v", p.Hash, err)
		}
	}

	plays, err := d.ReadRecentPlays(0, 10)
	if err != nil {
		t.Fatalf("ReadRecentPlays: %v", err)
	}
	got := recentHashes(plays)
	want := []string{"h2", "h3", "h1"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// TestReadRecentPlays_SkipsExcluded verifies that uncounted plays
// (skips) are not treated as "recently heard": they are filtered out by the
// counted-only play_history view.
func TestReadRecentPlays_SkipsExcluded(t *testing.T) {
	d := openMigratedDB(t)
	now := time.Now().Unix()
	insertTrack(t, d, "h1", "/a.flac")
	insertTrack(t, d, "h2", "/b.flac")
	w := newWriter(t, d)

	if err := w.RecordListen(db.PlayRecord{Hash: "h1", PlayedAt: now - 100, ListenedSecs: 60, Counted: true}); err != nil {
		t.Fatalf("RecordListen h1: %v", err)
	}
	if err := w.RecordListen(db.PlayRecord{Hash: "h2", PlayedAt: now - 10, ListenedSecs: 5, Counted: false}); err != nil {
		t.Fatalf("RecordListen h2: %v", err)
	}

	plays, err := d.ReadRecentPlays(0, 10)
	if err != nil {
		t.Fatalf("ReadRecentPlays: %v", err)
	}
	got := recentHashes(plays)
	if len(got) != 1 || got[0] != "h1" {
		t.Fatalf("got %v, want [h1]", got)
	}
}

// TestReadRecentPlays_LimitKeepsNewest verifies that the limit trims the
// oldest tracks rather than the newest ones.
func TestReadRecentPlays_LimitKeepsNewest(t *testing.T) {
	d := openMigratedDB(t)
	now := time.Now().Unix()
	for _, h := range []string{"h1", "h2", "h3"} {
		insertTrack(t, d, h, "/"+h+".flac")
		if err := newWriter(t, d).RecordListen(db.PlayRecord{
			Hash: h, PlayedAt: now, ListenedSecs: 60, Counted: true,
		}); err != nil {
			t.Fatalf("RecordListen %s: %v", h, err)
		}
		now += 10
	}

	plays, err := d.ReadRecentPlays(0, 2)
	if err != nil {
		t.Fatalf("ReadRecentPlays: %v", err)
	}
	got := recentHashes(plays)
	want := []string{"h2", "h3"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// TestReadRecentPlays_NonPositiveLimit verifies the reader short-circuits
// rather than emitting `LIMIT 0` / `LIMIT -1` semantics.
func TestReadRecentPlays_NonPositiveLimit(t *testing.T) {
	d := openMigratedDB(t)
	plays, err := d.ReadRecentPlays(0, 0)
	if err != nil {
		t.Fatalf("ReadRecentPlays: %v", err)
	}
	got := recentHashes(plays)
	if len(got) != 0 {
		t.Fatalf("got %v, want empty", got)
	}
}

// TestReadRecentPlays_SinceBoundsWindow verifies that plays older than since
// are left out and that each entry carries the track's latest play time.
func TestReadRecentPlays_SinceBoundsWindow(t *testing.T) {
	d := openMigratedDB(t)
	now := time.Now().Unix()
	insertTrack(t, d, "old", "/old.flac")
	insertTrack(t, d, "new", "/new.flac")
	w := newWriter(t, d)
	for _, p := range []db.PlayRecord{
		{Hash: "old", PlayedAt: now - 1000, ListenedSecs: 60, Counted: true},
		{Hash: "new", PlayedAt: now - 10, ListenedSecs: 60, Counted: true},
	} {
		if err := w.RecordListen(p); err != nil {
			t.Fatalf("RecordListen %s: %v", p.Hash, err)
		}
	}

	plays, err := d.ReadRecentPlays(now-500, 10)
	if err != nil {
		t.Fatalf("ReadRecentPlays: %v", err)
	}
	if len(plays) != 1 || plays[0] != (db.RecentPlay{Hash: "new", PlayedAt: now - 10}) {
		t.Fatalf("got %+v, want only new at %d", plays, now-10)
	}
}

func recentHashes(plays []db.RecentPlay) []string {
	out := make([]string, 0, len(plays))
	for _, p := range plays {
		out = append(out, p.Hash)
	}
	return out
}
