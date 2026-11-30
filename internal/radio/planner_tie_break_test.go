package radio

import (
	"fmt"
	"slices"
	"testing"

	"github.com/sglavoie/muse/internal/library"
)

// TestPlanBatch_WholeLibrarySeedSpreadsTiedPicks is the regression for the
// same tracks coming back on every launch. A whole-library seed matches no
// genre, artist or album, so every candidate ties; the stable sort used to
// leave them in library order and the picker's top-3n window was always the
// first 15 tracks of the library.
func TestPlanBatch_WholeLibrarySeedSpreadsTiedPicks(t *testing.T) {
	candidates := make([]library.Track, 0, 200)
	for i := range 200 {
		hash := fmt.Sprintf("t%03d", i)
		candidates = append(candidates, neverPlayed(hash, "Artist "+hash))
	}
	in := withDiscoveryPercent(planInput(t, candidates), 100)
	in.Request.Seed = WholeLibrarySeed(FixedClock(testNow))
	in.Request.BatchSize = 1
	in.Rand = FixedRand(0)
	in.TieBreak = nil // production default

	firstWindow := 3 * in.Request.BatchSize
	outside := 0
	seen := map[string]struct{}{}
	for range 50 {
		got := planHashes(PlanBatch(in))
		if len(got) != 1 {
			t.Fatalf("planned %v, want one track", got)
		}
		seen[got[0]] = struct{}{}
		if idx := slices.IndexFunc(candidates, func(c library.Track) bool { return c.Hash == got[0] }); idx >= firstWindow {
			outside++
		}
	}
	if outside == 0 {
		t.Fatalf("50 plans never left the first %d library tracks: picked %v", firstWindow, seen)
	}
	if len(seen) < 10 {
		t.Fatalf("50 plans over 200 tied tracks picked only %d distinct tracks", len(seen))
	}
}

// TestPlanBatch_TieBreakDoesNotOverrideScores verifies that shuffling only
// reorders ties: a track that outscores the rest still wins under a pinned
// highest-score draw, whatever order the tie-break produced.
func TestPlanBatch_TieBreakDoesNotOverrideScores(t *testing.T) {
	candidates := planTracks("d", 20, neverPlayed)
	in := withDiscoveryPercent(planInput(t, candidates), 100)
	in.Request.BatchSize = 1
	in.FavoriteHashes = hashSet("dq")
	in.TieBreak = nil

	for range 20 {
		assertPlanHashes(t, PlanBatch(in), "dq")
	}
}

func TestShuffleCandidates_InputOrderIsIdentity(t *testing.T) {
	tracks := planTracks("d", 10, neverPlayed)
	want := planTracks("d", 10, neverPlayed)

	shuffleCandidates(tracks, InputOrder())

	for i := range want {
		if tracks[i].Hash != want[i].Hash {
			t.Fatalf("InputOrder reordered tracks at %d: got %s, want %s", i, tracks[i].Hash, want[i].Hash)
		}
	}
}

func TestShuffleCandidates_FailingSourceKeepsTracks(t *testing.T) {
	tracks := planTracks("d", 10, neverPlayed)

	shuffleCandidates(tracks, FailingRand())

	if len(tracks) != 10 {
		t.Fatalf("got %d tracks, want 10", len(tracks))
	}
}

func TestShuffleCandidates_InjectedSourceReorders(t *testing.T) {
	tracks := planTracks("d", 10, neverPlayed)

	shuffleCandidates(tracks, FixedRand(0))

	if tracks[0].Hash == "da" {
		t.Fatalf("a zero draw should move the first track, got order starting %s", tracks[0].Hash)
	}
	seen := map[string]struct{}{}
	for _, tr := range tracks {
		seen[tr.Hash] = struct{}{}
	}
	if len(seen) != 10 {
		t.Fatalf("shuffle lost or duplicated tracks: %v", seen)
	}
}
