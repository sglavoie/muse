package tui

import (
	"cmp"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/sglavoie/muse/internal/library"
	"github.com/sglavoie/muse/internal/tui/albums"
	"github.com/sglavoie/muse/internal/tui/artists"
	"github.com/sglavoie/muse/internal/tui/browse"
	"github.com/sglavoie/muse/internal/tui/insights"
	"github.com/sglavoie/muse/internal/tui/keys"
)

// Only use explicit targets. A genre or an artist's first track would
// otherwise silently choose an arbitrary release.
func (m Model) enqueueTargets() (album, artist string) {
	if m.overlay.nowPlaying != nil {
		return m.trackEnqueueTargets(m.playback.currentHash)
	}
	if hash := m.focusedTrackHash(); hash != "" {
		return m.trackEnqueueTargets(hash)
	}
	switch m.ActiveView {
	case viewBrowse:
		switch m.browse.Mode {
		case browse.BrowseModeArtists:
			artist, _ = m.browse.Artists.FocusedArtist()
			album, _ = m.browse.Artists.FocusedAlbum()
			if album != "" {
				artist = m.browse.Artists.SelectedArtist
			}
		case browse.BrowseModeAlbums:
			album, _ = m.browse.Albums.FocusedAlbum()
		case browse.BrowseModeGenres:
			artist, _ = m.browse.Genres.FocusedArtist()
		}
	case viewFavorites:
		artist, _ = m.favorites.FocusedArtist()
		album, _ = m.favorites.FocusedAlbum()
	case viewInsights:
		return m.insightsEnqueueTargets()
	}
	return album, artist
}

func (m Model) insightsEnqueueTargets() (album, artist string) {
	if m.insights.Level != insights.LevelBriefing {
		return "", ""
	}
	row := m.insights.FocusedRow()
	if row == nil {
		return "", ""
	}
	switch row.Drill {
	case insights.DrillDormant:
		return m.trackEnqueueTargets(row.Key)
	case insights.DrillUnheardAlbum:
		return row.Key, ""
	case insights.DrillUnheardArtist, insights.DrillArtistPlays, insights.DrillSessionsOpener, insights.DrillSessionsCloser:
		return "", row.Key
	}
	return "", ""
}

func (m Model) trackEnqueueTargets(hash string) (album, artist string) {
	track, ok := m.library.Index.FindByHash(hash)
	if !ok {
		return "", ""
	}
	return library.AlbumKey(track), artists.DisplayArtistName(track.Artist)
}

// Keep the target shown in the palette even if playback moves on before Enter.
type enqueueCollectionMsg struct {
	action keys.Action
	key    string
}

func collectionTarget(action keys.Action, album, artist string) enqueueCollectionMsg {
	if action == keys.ActionEnqueueAlbum {
		return enqueueCollectionMsg{action: action, key: album}
	}
	return enqueueCollectionMsg{action: action, key: artist}
}

func (msg enqueueCollectionMsg) focusHint() string {
	if msg.action == keys.ActionEnqueueAlbum {
		return "Focus an album or track first"
	}
	return "Focus an artist or track first"
}

func (m Model) enqueueCollection(msg enqueueCollectionMsg) (Model, tea.Cmd) {
	if msg.key == "" {
		m.statusBar.Notify(msg.focusHint())
		return m, nil
	}
	var tracks []library.Track
	label := msg.key
	all := m.library.Index.ReadOnlyTracks()
	if msg.action == keys.ActionEnqueueAlbum {
		tracks = albums.DeriveAlbumTracks(all, msg.key)
		label = collectionAlbumLabel(msg.key)
	} else {
		tracks = artists.DeriveArtistTracks(all, msg.key)
	}
	if len(tracks) == 0 {
		m.statusBar.Notify("No library tracks found for " + label)
		return m, nil
	}
	if m.batchEnqueuer == nil {
		m.statusBar.Notify("Enqueue not available")
		return m, nil
	}
	orderCollection(tracks)
	return m, m.batchEnqueueTracksCmd(tracks, "", label)
}

// The index already orders an artist's albums alphabetically. Keep distinct
// releases with the same title together before ordering each disc.
func orderCollection(tracks []library.Track) {
	releases := make(map[string][]library.Track)
	var order []string
	for _, track := range tracks {
		key := library.AlbumKey(track)
		if releases[key] == nil {
			order = append(order, key)
		}
		releases[key] = append(releases[key], track)
	}
	for _, key := range order {
		release := releases[key]
		slices.SortStableFunc(release, func(a, b library.Track) int {
			return cmp.Or(cmp.Compare(max(1, a.DiscNumber), max(1, b.DiscNumber)), cmp.Compare(a.TrackNumber, b.TrackNumber))
		})
		copy(tracks, release)
		tracks = tracks[len(release):]
	}
}
