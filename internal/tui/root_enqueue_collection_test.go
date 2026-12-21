package tui

import (
	"reflect"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sglavoie/muse/internal/db"
	"github.com/sglavoie/muse/internal/insights"
	"github.com/sglavoie/muse/internal/library"
	"github.com/sglavoie/muse/internal/tui/artists"
	"github.com/sglavoie/muse/internal/tui/browse"
	"github.com/sglavoie/muse/internal/tui/favorites"
	"github.com/sglavoie/muse/internal/tui/filter"
	"github.com/sglavoie/muse/internal/tui/genres"
	"github.com/sglavoie/muse/internal/tui/playlists"
	"github.com/sglavoie/muse/internal/tui/queue"
	"github.com/sglavoie/muse/internal/tui/tags"
)

func TestEnqueueCollectionFromTrack(t *testing.T) {
	tracks := sampleLibraryTracks()
	for _, tc := range []struct {
		view  viewID
		setup func(*Model)
	}{
		{viewLibrary, func(m *Model) {
			m.library.Filter = filter.State{Text: "Track A1"}
			m.library.SelectedHashes = map[string]struct{}{"h4": {}}
			m.library = m.library.RebuildFilterCache()
		}},
		{viewQueue, func(m *Model) {
			m.queue.Entries = []queue.Entry{{ID: 1, Hash: "h4", Title: "Other"}, {ID: 2, Hash: "h1", Title: "Focus"}}
			m.queue.Filter = filter.State{Text: "Focus"}
		}},
		{viewPlaylists, func(m *Model) {
			m.playlists.Level = playlists.TrackLevel
			m.playlists.Tracks = []db.PlaylistTrackRow{{ID: 1, Hash: "h1"}}
		}},
		{viewBrowse, func(m *Model) {
			m.browse.Mode = browse.BrowseModeArtists
			m.browse.Artists.Level = artists.TrackLevel
			m.browse.Artists.Tracks = tracks[:1]
		}},
		{viewFavorites, func(m *Model) {
			m.favorites.Level = favorites.ListLevel
			m.favorites.Category = favorites.CategoryTracks
			m.favorites.Tracks = tracks[:1]
		}},
		{viewTags, func(m *Model) {
			m.tagsView.Level = tags.TrackLevel
			m.tagsView.Tracks = []db.PlaylistTrackRow{{Hash: "h1"}}
		}},
		{viewMixes, func(m *Model) {
			m.mixes.Level = 1
			m.mixes.TrackView.SourceTracks = tracks[:1]
		}},
		{viewInsights, func(m *Model) { m.insights.OpenDrill("One", tracks[:1]) }},
	} {
		for _, action := range []struct {
			id, key string
			want    []string
		}{
			{"queue.enqueue.album", "B", []string{"h1", "h2"}},
			{"queue.enqueue.artist", "T", []string{"h1", "h2", "h3"}},
		} {
			be := &stubBatchEnqueuer{}
			m := New(t.Context(), WithLibraryTracks(tracks), WithBatchEnqueuer(be))
			m.ActiveView = tc.view
			tc.setup(&m)
			cmd := queuePaletteCommand(t, m, action.id)
			if !cmd.IsEnabled() || cmd.Shortcut != action.key || cmd.Detail == "" {
				t.Fatalf("view %v: unexpected command %+v", tc.view, cmd)
			}
			for _, input := range []tea.Msg{tea.KeyPressMsg{Code: rune(action.key[0]), Text: action.key}, cmd.Exec()()} {
				next, write := m.Update(input)
				if write == nil {
					t.Fatalf("view %v: no write on %v", tc.view, input)
				}
				msg := write().(BatchEnqueuedMsg)
				assertTrackHashes(t, be.appendTracksCalls[len(be.appendTracksCalls)-1], action.want...)
				updated := next.(Model).handleBatchEnqueuedMsg(msg)
				if updated.ActiveView != tc.view || len(updated.queue.Entries) != len(m.queue.Entries)+len(action.want) {
					t.Fatalf("view %v: expected append in place", tc.view)
				}
				if tc.view == viewLibrary && (updated.library.Filter.Text != "Track A1" || updated.activeViewSelectionCount() != 1) {
					t.Fatal("lost filter or hidden selection")
				}
				if after := updated.handleUndo(); !reflect.DeepEqual(after.queue.Entries, m.queue.Entries) {
					t.Fatalf("view %v: one undo should restore original queue", tc.view)
				}
			}
		}
	}
}

func TestEnqueueCollectionRows(t *testing.T) {
	tracks := sampleLibraryTracks()
	album := library.AlbumKey(tracks[0])
	m := newModelWithTracks()
	m = pressKey(m, "4")
	check := func(album, artist string) {
		t.Helper()
		if a, b := m.enqueueTargets(); a != album || b != artist {
			t.Fatalf("targets %q, %q, want %q, %q", a, b, album, artist)
		}
	}
	check("", "Alice")
	if queuePaletteCommand(t, m, "queue.enqueue.album").IsEnabled() {
		t.Fatal("artist row has no specific album")
	}
	m = pressEnter(m)
	check(album, "Alice")
	m.browse.Mode = browse.BrowseModeAlbums
	m.browse.Albums.Albums = []string{album}
	check(album, "")
	m.browse.Mode = browse.BrowseModeGenres
	check("", "")
	m.browse.Genres.Level = genres.ArtistLevel
	m.browse.Genres.Artists = []string{"Alice"}
	check("", "Alice")
	m.ActiveView = viewFavorites
	m.favorites.Level = favorites.ListLevel
	m.favorites.Category = favorites.CategoryAlbums
	m.favorites.Albums = []string{album}
	check(album, "")
	m.favorites.Category = favorites.CategoryArtists
	m.favorites.Artists = []string{"Alice"}
	check("", "Alice")
	m.ActiveView = viewInsights
	m.insights.Snap.Coverage.DustyAlbums = []insights.ShelfStat{{Name: album}}
	check(album, "")
	m.insights.Snap.Coverage.DustyArtists = []insights.ShelfStat{{Name: "Alice"}}
	check("", "Alice")
}

func TestEnqueueCollectionReleaseAndPerformer(t *testing.T) {
	tracks := []library.Track{
		{Hash: "disc2", Artist: "Alice", Title: "A", Album: "alpha", AlbumArtist: "Various", DiscNumber: 2, TrackNumber: 1},
		{Hash: "second", Artist: "Alice", Title: "B", Album: "alpha", AlbumArtist: "Various", TrackNumber: 2},
		{Hash: "first", Artist: "Bob", Album: "alpha", AlbumArtist: "Various", DiscNumber: 1, TrackNumber: 1},
		{Hash: "other", Artist: "Alice", Album: "Beta"},
		{Hash: "unrelated", Artist: "Chris", Album: "alpha", AlbumArtist: "Chris"},
	}
	be := &stubBatchEnqueuer{}
	m := New(t.Context(), WithLibraryTracks(tracks), WithBatchEnqueuer(be))
	for _, key := range []string{"B", "T"} {
		_, cmd := m.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
		cmd()
	}
	assertTrackHashes(t, be.appendTracksCalls[0], "first", "second", "disc2")
	assertTrackHashes(t, be.appendTracksCalls[1], "second", "disc2", "other")
}

func TestEnqueueCollectionNowPlaying(t *testing.T) {
	m := setupPlayingModel(t)
	be := &stubBatchEnqueuer{}
	m.batchEnqueuer = be
	m.library.Index.Insert(library.Track{Hash: "other", Artist: "A", Album: "Other"})
	m = m.handleWindowSizeMsg(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = pressKey(m, "I")
	m = pressKey(m, ":")
	if m.ActiveOverlayName() != "command_palette" || !strings.Contains(m.View().Content, "Enqueue album") {
		t.Fatal("Now Playing palette not visible")
	}
	album := queuePaletteCommand(t, m, "queue.enqueue.album")
	m = pressKey(m, "T")
	if len(be.appendTracksCalls) != 0 {
		t.Fatal("typing in palette enqueued tracks")
	}
	next, dismiss := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	next, _ = next.Update(dismiss())
	for _, key := range []string{"B", "T"} {
		next, write := next.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key})
		if !next.(Model).nowPlayingShown() || write == nil {
			t.Fatal("expected enqueue inside Now Playing")
		}
		write()
		assertTrackHashes(t, be.appendTracksCalls[len(be.appendTracksCalls)-1], "h1")
	}
	m.playback.currentHash = "other"
	_, write := m.Update(album.Exec()())
	write()
	assertTrackHashes(t, be.appendTracksCalls[len(be.appendTracksCalls)-1], "h1")
}
