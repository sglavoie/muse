package radio

import (
	"testing"

	"github.com/sglavoie/muse/internal/library"
)

// recentQuotaInput is the shape behind repeated Auto-DJ tracks: a Balanced
// batch (2 discovery, 3 familiar) over a small familiar pool that was all
// heard recently, next to plenty of unheard tracks.
func recentQuotaInput(t *testing.T, familiar, recent []string) PlanInput {
	t.Helper()
	candidates := planTracks("d", 10, neverPlayed)
	for _, h := range familiar {
		candidates = append(candidates, recentlyPlayed(h, "Artist "+h))
	}
	in := planInput(t, candidates)
	in.RecentHashes = hashSet(recent...)
	return in
}

func TestPlanBatch_RecentFamiliarHeldBackForFreshDiscovery(t *testing.T) {
	in := recentQuotaInput(t, []string{"fa", "fb", "fc", "fd"}, []string{"fa", "fb", "fc", "fd"})

	result := PlanBatch(in)

	if len(result.Tracks) != 5 {
		t.Fatalf("planned %d tracks, want a full batch of 5", len(result.Tracks))
	}
	for _, pt := range result.Tracks {
		if !pt.Discovery.IsDiscovery() {
			t.Fatalf("picked recently heard familiar track %s while fresh discovery tracks were left", pt.Track.Hash)
		}
	}
	short, ok := result.Shortages.Get(ShortageFamiliar)
	if !ok || short.Got != 0 || short.Want != 3 || short.Recent != 3 {
		t.Fatalf("familiar shortage = %+v (ok=%v), want 0 of 3 with 3 held back", short, ok)
	}
	if !hasReason(result.Reasons, ReasonFamiliarRecent) || hasReason(result.Reasons, ReasonFamiliarRelaxed) {
		t.Fatalf("reasons = %+v, want familiar_recent and not familiar_relaxed", result.Reasons)
	}
}

func TestPlanBatch_FreshFamiliarStillFillsItsQuota(t *testing.T) {
	in := recentQuotaInput(t, []string{"fa", "fb", "fc", "fd", "fe"}, []string{"fa", "fb"})

	result := PlanBatch(in)

	familiar := map[string]bool{}
	for _, pt := range result.Tracks {
		if !pt.Discovery.IsDiscovery() {
			familiar[pt.Track.Hash] = true
		}
	}
	if len(familiar) != 3 || familiar["fa"] || familiar["fb"] {
		t.Fatalf("familiar picks = %v, want the 3 fresh ones (fc, fd, fe)", familiar)
	}
	if len(result.Shortages) != 0 {
		t.Fatalf("shortages = %+v, want none", result.Shortages)
	}
}

func TestPlanBatch_RecentFallbackRespectsDiscoveryQuota(t *testing.T) {
	candidates := append(planTracks("d", 5, neverPlayed), planTracks("f", 5, recentlyPlayed)...)
	for _, tc := range []struct {
		name          string
		percent       int
		fresh         []string
		wantDiscovery int
	}{
		{"zero discovery", 0, nil, 0},
		{"balanced", 40, nil, 2},
		{"four fresh familiar", 40, []string{"fa", "fb", "fc", "fd"}, 1},
		{"four fresh discovery", 40, []string{"da", "db", "dc", "dd"}, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := withDiscoveryPercent(planInput(t, candidates), tc.percent)
			in.RecentHashes = hashSet()
			for _, track := range candidates {
				in.RecentHashes[track.Hash] = struct{}{}
			}
			for _, hash := range tc.fresh {
				delete(in.RecentHashes, hash)
			}
			result := PlanBatch(in)
			if len(result.Tracks) != 5 || result.DiscoveryCount() != tc.wantDiscovery {
				t.Errorf("got %d tracks, %d discovery; want 5 tracks, %d discovery",
					len(result.Tracks), result.DiscoveryCount(), tc.wantDiscovery)
			}
		})
	}
}

func TestPlanBatch_RecentTracksStillFillWhenNothingFreshIsLeft(t *testing.T) {
	candidates := []library.Track{
		recentlyPlayed("fa", "Artist fa"),
		recentlyPlayed("fb", "Artist fb"),
		neverPlayed("da", "Artist da"),
	}
	in := planInput(t, candidates)
	in.RecentHashes = hashSet("fa", "fb", "da")

	result := PlanBatch(in)

	if len(result.Tracks) != 3 {
		t.Fatalf("planned %v, want all 3 eligible tracks despite recency", planHashes(result))
	}
}

func TestPlanBatch_ShortFamiliarWithoutRecentStaysRelaxed(t *testing.T) {
	in := recentQuotaInput(t, []string{"fa"}, nil)

	result := PlanBatch(in)

	short, ok := result.Shortages.Get(ShortageFamiliar)
	if !ok || short.Recent != 0 {
		t.Fatalf("familiar shortage = %+v (ok=%v), want one with nothing held back", short, ok)
	}
	if !hasReason(result.Reasons, ReasonFamiliarRelaxed) || hasReason(result.Reasons, ReasonFamiliarRecent) {
		t.Fatalf("reasons = %+v, want familiar_relaxed only", result.Reasons)
	}
}

func hasReason(reasons Reasons, code ReasonCode) bool {
	for _, r := range reasons {
		if r.Code == code {
			return true
		}
	}
	return false
}
