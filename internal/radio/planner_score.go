package radio

import (
	mathrand "math/rand/v2"

	"github.com/sglavoie/muse/internal/library"
)

// scoreCandidates runs the existing scorer over one pool. Behavioral inputs are
// withheld for the metadata-only pass that chooses what to hydrate.
//
// ScoreInput.QueueHashes is deliberately left unset: duplicate suppression is
// done by removing ProtectedHashes from the pools, and applying the queue
// penalty to the whole persisted queue would push every already-played row out
// of reach of continuous radio.
func scoreCandidates(in PlanInput, pool []Candidate, behavioral bool) []TrackScore {
	if len(pool) == 0 {
		return nil
	}
	tracks := make([]library.Track, 0, len(pool))
	for _, c := range pool {
		tracks = append(tracks, c.Track)
	}
	shuffleCandidates(tracks, in.TieBreak)
	input := ScoreInput{
		Seed:            in.Request.Seed.SeedTrack(),
		AllTracks:       tracks,
		TrackTags:       in.TrackTags,
		FavoriteHashes:  in.FavoriteHashes,
		RecentHashes:    in.RecentHashes,
		DismissedHashes: in.DismissedHashes,
	}
	if behavioral {
		input.CompletionRates = in.CompletionRates
		input.CoOccurrences = in.CoOccurrences
		input.TimeGenreBonus = in.TimeGenreBonus
	}
	return ScoreAll(input)
}

// shuffleCandidates randomizes the order ScoreAll sees, which is the order its
// stable sort leaves tied scores in.
//
// Ties are the norm, not the exception: with a whole-library seed there is no
// genre, artist, album or tag to match, so most of a pool scores the same.
// Left in library order, the picker's top-3n window and the hydration
// targets were the same alphabetically-first tracks on every plan, and those
// tracks played again as soon as the recent-history penalty let them go.
func shuffleCandidates(tracks []library.Track, src RandSource) {
	if src == nil {
		mathrand.Shuffle(len(tracks), func(i, j int) { tracks[i], tracks[j] = tracks[j], tracks[i] }) //nolint:gosec // non-security random for tie order
		return
	}
	for i := len(tracks) - 1; i > 0; i-- {
		raw, err := src.Float64()
		if err != nil {
			return
		}
		r, ok := unitInterval(raw)
		if !ok {
			return
		}
		j := min(int(r*float64(i+1)), i)
		tracks[i], tracks[j] = tracks[j], tracks[i]
	}
}

// candidatesByKey indexes both pools so a pick can be paired back with the
// reasons collected when it was classified.
func candidatesByKey(pools Pools) map[string]Candidate {
	byKey := make(map[string]Candidate, pools.Len())
	for _, pool := range [][]Candidate{pools.Discovery, pools.Familiar} {
		for _, c := range pool {
			if key := trackSelectionKey(c.Track); key != "" {
				byKey[key] = c
			}
		}
	}
	return byKey
}

// plannedFrom pairs each pick with its recorded evidence. A track with neither
// a hash nor a path cannot be indexed, so it is reclassified on the spot rather
// than reported with an empty classification.
func plannedFrom(picked []TrackScore, byKey map[string]Candidate, clock Clock) []PlannedTrack {
	if len(picked) == 0 {
		return nil
	}
	planned := make([]PlannedTrack, 0, len(picked))
	for _, ts := range picked {
		candidate, ok := byKey[trackSelectionKey(ts.Track)]
		if !ok {
			class := ClassifyTrack(ts.Track, clock)
			candidate = Candidate{Track: ts.Track, Discovery: class, Reasons: Reasons{DiscoveryReason(class)}}
		}
		planned = append(planned, PlannedTrack{
			Track:     ts.Track,
			Score:     ts.Score,
			Discovery: candidate.Discovery,
			Reasons:   candidate.Reasons,
		})
	}
	return planned
}

// interleave spreads the discovery picks evenly through the batch instead of
// front-loading them, so an Explore batch does not play four unfamiliar tracks
// back to back before its one familiar track. The distribution is exact and
// deterministic: slot i takes a discovery track whenever the running count
// falls behind its proportional share.
func interleave(discovery, familiar []PlannedTrack) []PlannedTrack {
	total := len(discovery) + len(familiar)
	if total == 0 {
		return nil
	}
	out := make([]PlannedTrack, 0, total)
	di, fi := 0, 0
	for i := 0; i < total; i++ {
		want := ((i+1)*len(discovery)*2 + total) / (2 * total)
		if di < len(discovery) && (want > di || fi >= len(familiar)) {
			out = append(out, discovery[di])
			di++
			continue
		}
		out = append(out, familiar[fi])
		fi++
	}
	return out
}

// noCandidatesDetail explains an empty partition in terms of what removed the
// candidates, so the paused-additions message is factual rather than generic.
func noCandidatesDetail(pools Pools) string {
	if top, ok := pools.Rejections.Top(); ok {
		return "no track matched the filters; most were removed by " + top.Reason().String()
	}
	return "no track was available to plan from"
}
