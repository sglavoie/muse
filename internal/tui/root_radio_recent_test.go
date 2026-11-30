package tui

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/sglavoie/muse/internal/db"
	"github.com/sglavoie/muse/internal/library"
	"github.com/sglavoie/muse/internal/radio"
	"github.com/sglavoie/muse/internal/tui/queue"
)

// TestWithRadioRecentPlaysSeedsHistory verifies that the restore-time option
// seeds radio's recent history, so avoidance of tracks heard in the
// previous session survives a restart instead of starting empty.
func TestWithRadioRecentPlaysSeedsHistory(t *testing.T) {
	m := New(context.Background(), WithRadioRecentPlays(recentPlaysNow("h1", "h2")))

	set := m.radioRecentSet()
	if _, ok := set["h1"]; !ok {
		t.Errorf("expected seeded hash h1 in recent set, got %v", set)
	}
	if _, ok := set["h2"]; !ok {
		t.Errorf("expected seeded hash h2 in recent set, got %v", set)
	}
}

// TestWithRadioRecentPlaysTrimsToMax verifies that an oversized seed keeps the
// newest entries (input is oldest-first) and never exceeds RadioRecentMax.
func TestWithRadioRecentPlaysTrimsToMax(t *testing.T) {
	hashes := make([]string, RadioRecentMax+5)
	for i := range hashes {
		hashes[i] = fmt.Sprintf("h%d", i)
	}

	m := New(context.Background(), WithRadioRecentPlays(recentPlaysNow(hashes...)))

	got := m.radioRecentHashes()
	if len(got) != RadioRecentMax {
		t.Fatalf("history length = %d, want %d", len(got), RadioRecentMax)
	}
	if got[0] != "h5" {
		t.Errorf("oldest kept = %q, want %q (oldest 5 dropped)", got[0], "h5")
	}
	if last := hashes[len(hashes)-1]; got[RadioRecentMax-1] != last {
		t.Errorf("newest kept = %q, want %q", got[RadioRecentMax-1], last)
	}
}

// TestRecentHistoryOutlivesManySelections is the regression for repeats across
// restarts: the history used to hold only the last 30 tracks, so a long
// session pushed earlier tracks out and they lost their penalty. A track heard
// a day ago must still be penalized after hundreds of later selections.
func TestRecentHistoryOutlivesManySelections(t *testing.T) {
	now := time.Now()
	m := New(context.Background(), WithRadioRecentPlays([]db.RecentPlay{
		{Hash: "yesterday", PlayedAt: now.Add(-24 * time.Hour).Unix()},
	}))
	for i := range 300 {
		m = m.radioNoteRecentAt(fmt.Sprintf("later%d", i), now)
	}

	if _, ok := m.radioRecentSetAt(now)["yesterday"]; !ok {
		t.Error("a track heard a day ago lost its recent penalty after 300 later selections")
	}
}

// TestRecentHistoryExpiresByAge verifies that a track leaves the recent set
// once it is older than RadioRecentWindow, both when the set is read and when
// a later note prunes the history.
func TestRecentHistoryExpiresByAge(t *testing.T) {
	now := time.Now()
	m := New(context.Background(), WithRadioRecentPlays([]db.RecentPlay{
		{Hash: "old", PlayedAt: now.Add(-RadioRecentWindow - time.Minute).Unix()},
		{Hash: "fresh", PlayedAt: now.Add(-time.Minute).Unix()},
	}))

	set := m.radioRecentSetAt(now)
	if _, ok := set["old"]; ok {
		t.Errorf("track older than the window still penalized: %v", set)
	}
	if _, ok := set["fresh"]; !ok {
		t.Errorf("track inside the window not penalized: %v", set)
	}

	m = m.radioNoteRecentAt("next", now)
	if got := m.radioRecentHashes(); !slices.Equal(got, []string{"fresh", "next"}) {
		t.Errorf("history after note = %v, want [fresh next]", got)
	}
}

// TestSeededRecentHashPenalisedOnFirstBatch verifies the point of seeding: on
// the first post-restart scoring pass, a track carried in from play history
// scores below an otherwise identical track that was not recently heard.
func TestSeededRecentHashPenalisedOnFirstBatch(t *testing.T) {
	m := New(context.Background(), WithRadioRecentPlays(recentPlaysNow("recent")))

	tracks := []library.Track{
		{Hash: "recent", Artist: "Alice", Album: "A", Genre: "jazz"},
		{Hash: "fresh", Artist: "Alice", Album: "A", Genre: "jazz"},
	}
	scored := radio.ScoreAll(radio.ScoreInput{
		Seed:         radio.SeedTrack{Hash: "seed", Artist: "Alice", Album: "A", Genres: []string{"jazz"}},
		AllTracks:    tracks,
		RecentHashes: m.radioRecentSet(),
	})

	byHash := map[string]float64{}
	for _, s := range scored {
		byHash[s.Track.Hash] = s.Score
	}
	if byHash["recent"] >= byHash["fresh"] {
		t.Errorf("recently played track scored %v, want below fresh track %v",
			byHash["recent"], byHash["fresh"])
	}
}

// TestRadioBatchAppendsToSeededRing verifies that a radio batch extends the
// seeded ring rather than replacing it, so history-derived avoidance survives
// the first enqueue of the session.
func TestRadioBatchAppendsToSeededRing(t *testing.T) {
	m := newModelWithTracks()
	m.radio.enabled = true
	m = applyOptions(m, WithRadioRecentPlays(recentPlaysNow("seeded")))

	m, _ = m.handleRadioBatchEnqueuedMsg(RadioBatchEnqueuedMsg{
		Entries:     []queue.Entry{{ID: 1, Hash: "h1", Path: "/a1.flac"}},
		QueueIDs:    []int64{1},
		WasEmpty:    true,
		fingerprint: m.djLiveFingerprint(time.Now()),
	})

	set := m.radioRecentSet()
	if _, ok := set["seeded"]; !ok {
		t.Errorf("expected seeded hash to survive a batch, got %v", set)
	}
	if _, ok := set["h1"]; !ok {
		t.Errorf("expected enqueued hash h1 in recent set, got %v", set)
	}
}

// TestManualPlayNotedInRecentRing verifies that a counted listen feeds radio's
// recent history even though radio did not pick the track, so hand-picked
// tracks get the same avoidance as radio-enqueued ones.
func TestManualPlayNotedInRecentRing(t *testing.T) {
	m := newModelWithTracks()

	m, _ = m.recordListenCmd(pendingListen{hash: "manual", listenedSecs: 120, totalSecs: 200})

	if _, ok := m.radioRecentSet()["manual"]; !ok {
		t.Errorf("expected manually played hash in recent set, got %v", m.radioRecentSet())
	}
}

// TestSkippedPlayNotNotedInRecentRing verifies that an uncounted listen (a
// skip) does not mark the track as recently heard, matching the counted-only
// play_history view the startup seed reads.
func TestSkippedPlayNotNotedInRecentRing(t *testing.T) {
	m := newModelWithTracks()

	m, _ = m.recordListenCmd(pendingListen{hash: "skipped", listenedSecs: 5, totalSecs: 200})

	if _, ok := m.radioRecentSet()["skipped"]; ok {
		t.Errorf("expected skipped hash absent from recent set, got %v", m.radioRecentSet())
	}
}

// TestRadioNoteRecentDedupesAndRefreshes verifies that re-hearing a track moves
// it to the newest position and refreshes its time instead of holding several
// entries.
func TestRadioNoteRecentDedupesAndRefreshes(t *testing.T) {
	m := New(context.Background(), WithRadioRecentPlays(recentPlaysNow("a", "b", "c")))

	m = m.radioNoteRecent("a")

	if got, want := m.radioRecentHashes(), []string{"b", "c", "a"}; !slices.Equal(got, want) {
		t.Fatalf("history = %v, want %v", got, want)
	}
}

// TestRadioNoteRecentIgnoresEmptyHash guards the ring against an empty hash,
// which would otherwise make ScoreAll's recent-set lookup match every
// candidate whose hash is not yet computed.
func TestRadioNoteRecentIgnoresEmptyHash(t *testing.T) {
	m := New(context.Background())

	m = m.radioNoteRecent("")

	if len(m.radio.recent) != 0 {
		t.Errorf("history = %v, want empty", m.radio.recent)
	}
}

// recentPlaysNow builds a seed of hashes heard just now, oldest-first.
func recentPlaysNow(hashes ...string) []db.RecentPlay {
	now := time.Now().Unix()
	plays := make([]db.RecentPlay, 0, len(hashes))
	for i, h := range hashes {
		plays = append(plays, db.RecentPlay{Hash: h, PlayedAt: now - int64(len(hashes)-i)})
	}
	return plays
}

func applyOptions(m Model, opts ...Option) Model {
	for _, opt := range opts {
		opt(&m)
	}
	return m
}
