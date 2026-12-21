package tui

import (
	"fmt"
	"path/filepath"
	"runtime"

	tea "charm.land/bubbletea/v2"
	"github.com/sglavoie/muse/internal/desktop"
	"github.com/sglavoie/muse/internal/tui/browse"
	"github.com/sglavoie/muse/internal/tui/keys"
	libtui "github.com/sglavoie/muse/internal/tui/library"
	"github.com/sglavoie/muse/internal/tui/palette"
	"github.com/sglavoie/muse/internal/tui/statusbar"
	"github.com/sglavoie/muse/internal/tui/text"
)

// BuildPaletteCommands returns the list of commands available in the palette.
func (m Model) BuildPaletteCommands() []palette.PaletteCommand {
	cmds := make([]palette.PaletteCommand, 0, len(paletteCatalog))
	album, artist := m.enqueueTargets()
	for _, entry := range paletteCatalog {
		collection := entry.act == keys.ActionEnqueueAlbum || entry.act == keys.ActionEnqueueArtist
		if m.overlay.nowPlaying != nil && !collection {
			continue
		}
		cmd := m.paletteCommandFor(entry)
		if collection {
			target := collectionTarget(entry.act, album, artist)
			switch {
			case target.key == "":
				cmd = unavailableQueueCommand(cmd, target.focusHint())
			case entry.act == keys.ActionEnqueueAlbum:
				cmd.Detail = "Append entire album: " + collectionAlbumLabel(album)
			default:
				cmd.Detail = "Append all tracks by " + artist
			}
			cmd.Exec = func() tea.Cmd { return func() tea.Msg { return target } }
		}
		cmds = append(cmds, cmd)
	}
	if m.overlay.nowPlaying != nil {
		return cmds
	}

	if m.configPath != "" {
		dir := filepath.Dir(m.configPath)
		cmds = append(cmds, palette.PaletteCommand{
			ID:       "dir.open.config",
			Name:     "Open config directory",
			Category: "file",
			Exec:     func() tea.Cmd { return desktop.OpenDir(m.appCtx, dir) },
		})
	}

	if m.dataDir != "" {
		dir := m.dataDir
		cmds = append(cmds, palette.PaletteCommand{
			ID:       "dir.open.data",
			Name:     "Open database directory",
			Category: "file",
			Exec:     func() tea.Cmd { return desktop.OpenDir(m.appCtx, dir) },
		})
	}

	// Hand-written rather than catalog entries: the palette is the only trigger
	// (no keybinding), so neither needs an action constant or a registry binding.
	cmds = append(cmds, m.metadataExportCommand())
	rolling := paletteMessageCmd("insights.recap.rolling", "Insights", "Show last 12 months recap", "", openRecapMsg{rolling: true})
	rolling.Enabled = func() bool { return hasInsightsReader(m) }
	rolling.DisabledReason = "Listening history is not available"
	cmds = append(cmds, rolling)
	cmds = append(cmds, palette.PaletteCommand{
		ID:             "metadata.import",
		Name:           "Import metadata edits…",
		Category:       "lib",
		Exec:           func() tea.Cmd { return func() tea.Msg { return metadataImportRequestedMsg{} } },
		Enabled:        func() bool { return metadataExportExists(m.dataDir) },
		DisabledReason: "Export metadata first",
	})
	cmds = append(cmds, palette.PaletteCommand{
		ID:             "metadata.export.reveal",
		Name:           "Reveal metadata export file",
		Category:       "lib",
		Exec:           func() tea.Cmd { return desktop.RevealFile(m.appCtx, metadataExportPath(m.dataDir)) },
		Enabled:        func() bool { return metadataExportExists(m.dataDir) },
		DisabledReason: "Export metadata first",
	})

	cmds = append(cmds, palette.PaletteCommand{
		ID:             "metadata.export.backup.reveal",
		Name:           "Reveal previous metadata export backup",
		Category:       "lib",
		Exec:           func() tea.Cmd { return desktop.RevealFile(m.appCtx, metadataExportPath(m.dataDir)+".bak") },
		Enabled:        func() bool { return metadataExportArtifactExists(m.dataDir, ".bak") },
		DisabledReason: "Re-export metadata to create a backup first",
	})

	// Stable navigation targets. Library and Browse use explicit mode messages
	// because their numeric shortcuts preserve the current sub-mode; palette
	// commands should always land on the destination named in the result.
	cmds = append(cmds,
		paletteMessageCmd("nav.library.all", "nav", "Go to Library: All Tracks", "", navigateLibraryModeMsg{mode: libtui.LibraryModeAll}),
		paletteMessageCmd("nav.library.recent", "nav", "Go to Library: Recently Added", "", navigateLibraryModeMsg{mode: libtui.LibraryModeRecent}),
		paletteMessageCmd("nav.library.history", "nav", "Go to Library: History", "", navigateLibraryModeMsg{mode: libtui.LibraryModeHistory}),
		paletteMessageCmd("nav.browse.artists", "nav", "Go to Browse: Artists", "", navigateBrowseModeMsg{mode: browse.BrowseModeArtists}),
		paletteMessageCmd("nav.browse.albums", "nav", "Go to Browse: Albums", "", navigateBrowseModeMsg{mode: browse.BrowseModeAlbums}),
		paletteMessageCmd("nav.browse.genres", "nav", "Go to Browse: Genres", "", navigateBrowseModeMsg{mode: browse.BrowseModeGenres}),
	)

	cmds = append(cmds, palette.PaletteCommand{
		ID:             "mixes.refresh",
		Name:           "Refresh mixes",
		Category:       "lib",
		Exec:           m.loadMixCountsCmd,
		Enabled:        func() bool { return m.recReader != nil },
		DisabledReason: "Mixes are unavailable",
	})

	path, artist, title, found := m.focusedTrackForPalette()
	trackFocused := func() bool { return found }
	cmds = append(cmds, m.seekTimeCommand(), m.refreshSmartPlaylistCommand(), m.sleepTimerPaletteCommand())
	cmds = append(cmds, m.copyNowPlayingCommand())
	cmds = append(cmds, m.browseNowPlayingCommand())

	cmds = append(cmds, palette.PaletteCommand{
		ID:       "track.reveal",
		Name:     revealFilePaletteName(runtime.GOOS),
		Category: "file",
		Detail:   path,
		Exec: func() tea.Cmd {
			if !found {
				return func() tea.Msg { return statusbar.TransientNotifyMsg("No track focused") }
			}
			return desktop.RevealFile(m.appCtx, path)
		},
		Enabled:        trackFocused,
		DisabledReason: "Focus a track first",
	})

	cmds = append(cmds, palette.PaletteCommand{
		ID:       "track.copy.info",
		Name:     "Copy track info",
		Category: "file",
		Detail:   text.TrackDisplay(artist, title, path),
		Exec: func() tea.Cmd {
			if !found {
				return func() tea.Msg { return statusbar.TransientNotifyMsg("No track focused") }
			}
			return desktop.CopyToClipboard(m.appCtx, text.TrackDisplay(artist, title, path))
		},
		Enabled:        trackFocused,
		DisabledReason: "Focus a track first",
	})

	cmds = append(cmds, palette.PaletteCommand{
		ID:       "track.copy.path",
		Name:     "Copy file path",
		Category: "file",
		Detail:   path,
		Exec: func() tea.Cmd {
			if !found {
				return func() tea.Msg { return statusbar.TransientNotifyMsg("No track focused") }
			}
			return desktop.CopyToClipboard(m.appCtx, path)
		},
		Enabled:        trackFocused,
		DisabledReason: "Focus a track first",
	})

	// Hand-written for the same reason the metadata commands are: the palette is
	// the only trigger. Every global key an Auto-DJ start could plausibly take is
	// already bound — `A` toggles radio and `ctrl+a` opens the Tune panel — and a
	// catalog entry must resolve to a bound key, so this one lives here.
	//
	// Enabled is the guarantee that matters. With nothing selected and nothing
	// focused the command is dimmed rather than quietly seeding from the whole
	// visible list, which is what the export commands do and what a start must
	// not: "from selection" has to mean the selection or nothing.
	cmds = append(cmds, palette.PaletteCommand{
		ID:       "autodj.start.selection",
		Name:     "Start Auto-DJ from selection…",
		Category: "mode",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return autoDJStartSelectionMsg{} }
		},
		Enabled:        m.djCanStartFromSelection,
		DisabledReason: "Select tracks or focus a playable row first",
	})

	cmds = append(cmds, palette.PaletteCommand{
		ID:       "ui.toggle.theme",
		Name:     "Toggle theme",
		Category: "mode",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return toggleThemeMsg{} }
		},
	})

	cmds = append(cmds, palette.PaletteCommand{
		ID:       "ui.toggle.footer_hints",
		Name:     "Toggle footer hints",
		Category: "mode",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return toggleFooterHintsMsg{} }
		},
	})

	cmds = append(cmds, palette.PaletteCommand{
		ID:       "ui.toggle.track_notify",
		Name:     "Toggle track notifications",
		Category: "mode",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return toggleTrackNotifyMsg{} }
		},
	})

	cmds = append(cmds, palette.PaletteCommand{
		ID:       "queue.toggle.follow",
		Name:     "Toggle queue follow",
		Category: "mode",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return toggleQueueFollowMsg{} }
		},
	})

	cmds = append(cmds, configTogglePalette("audio.toggle.normalize", "mode", "Toggle volume normalization", toggleNormalize))
	cmds = append(cmds, configTogglePalette("audio.toggle.eq", "mode", "Toggle equalizer", toggleEQ))
	cmds = append(cmds, configTogglePalette("audio.toggle.stereo", "mode", "Toggle stereo widening", toggleStereoWide))

	cmds = append(cmds, palette.PaletteCommand{
		ID:       "random.album",
		Name:     "Random album",
		Category: "play",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return randomAlbumMsg{} }
		},
	})
	cmds = append(cmds, palette.PaletteCommand{
		ID:       "random.artist",
		Name:     "Random artist",
		Category: "play",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return randomArtistMsg{} }
		},
	})
	cmds = append(cmds, palette.PaletteCommand{
		ID:       "library.jump.nowplaying",
		Name:     "Jump to now-playing in library",
		Category: "nav",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return jumpToNowPlayingMsg{} }
		},
		Enabled:        func() bool { return m.playback.currentHash != "" },
		DisabledReason: "Load a track first",
	})

	queueHasTracks := func() bool { return len(m.queue.Entries) > 1 }
	cmds = append(cmds, palette.PaletteCommand{
		ID:       "queue.shuffle",
		Name:     "Shuffle queue in place",
		Category: "play",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return queueShuffleMsg{} }
		},
		Enabled:        queueHasTracks,
		DisabledReason: "Queue needs at least two tracks",
	})
	duplicates := m.queueDuplicateCount()
	cmds = append(cmds, palette.PaletteCommand{
		ID:       "queue.dedup",
		Name:     "Remove queue duplicates",
		Category: "play",
		Detail:   fmt.Sprintf("Remove %d repeated %s; keep first occurrences", duplicates, text.Pluralize(duplicates, "entry", "entries")),
		Exec: func() tea.Cmd {
			return func() tea.Msg { return queueDedupMsg{} }
		},
		Enabled:        func() bool { return duplicates > 0 },
		DisabledReason: "No duplicates in queue",
	})

	cmds = append(cmds, palette.PaletteCommand{
		ID:             "playlist.shuffle",
		DisabledReason: "Choose a static playlist with at least two tracks and clear its track filter",
		Name:           "Shuffle playlist in place",
		Category:       "play",
		Exec: func() tea.Cmd {
			return func() tea.Msg { return playlistShuffleMsg{} }
		},
		Enabled: func() bool {
			if m.ActiveView != viewPlaylists {
				return false
			}
			if m.playlists.AtListLevel() {
				pl, ok := m.playlists.FocusedPlaylist()
				return ok && !pl.IsSmart && pl.TrackCount > 1
			}
			return m.playlists.SmartQuery == nil && len(m.playlists.Tracks) > 1 && m.playlists.Filter.Text == ""
		},
	})

	cmds = append(cmds, palette.PaletteCommand{
		ID:       "tag.filter.open",
		Name:     "Filter by tag…",
		Category: "tag",
		Shortcut: m.tagFilterShortcut(true),
		Exec: func() tea.Cmd {
			return func() tea.Msg { return openTagFilterPickerMsg{} }
		},
		Enabled:        func() bool { return len(nonEmptyTags(m.tags, m.tagsView.TagCounts)) > 0 },
		DisabledReason: "Add a tag to a track first",
	})
	if m.activeTagFilter != nil {
		cmds = append(cmds, palette.PaletteCommand{
			ID:       "tag.filter.clear",
			Name:     "Clear tag filter",
			Category: "tag",
			Shortcut: m.tagFilterShortcut(false),
			Exec: func() tea.Cmd {
				return func() tea.Msg { return clearTagFilterMsg{} }
			},
		})
	}

	cmds = append(cmds, palette.PaletteCommand{
		ID:             "tag.track.remove_all",
		DisabledReason: "Focus a track with tags first",
		Name:           "Remove all tags from track",
		Category:       "tag",
		Exec: func() tea.Cmd {
			hash := m.focusedTrackHash()
			if hash == "" {
				return func() tea.Msg { return statusbar.TransientNotifyMsg("No track focused") }
			}
			return func() tea.Msg { return removeAllTagsFromTrackMsg{hash: hash} }
		},
		Enabled: func() bool {
			hash := m.focusedTrackHash()
			return hash != "" && len(m.trackTags[hash]) > 0
		},
	})

	for _, tag := range m.tags {
		if m.tagsView.TagCounts != nil && m.tagsView.TagCounts[tag.ID] == 0 {
			continue
		}
		t := tag
		cmds = append(cmds, palette.PaletteCommand{
			ID:       fmt.Sprintf("tag.enqueue.%d", t.ID),
			Name:     "Enqueue tag: " + t.Name,
			Category: "tag",
			Exec: func() tea.Cmd {
				return func() tea.Msg { return enqueueByTagMsg{tagID: t.ID, name: t.Name} }
			},
		})
	}

	states := m.paletteCurrentStates()
	playbackDetails := m.palettePlaybackDetails()
	cmds = append(cmds, m.sortPaletteCommands()...)
	for i := range cmds {
		cmds[i] = m.describeQueueCommand(cmds[i])
		if cmds[i].ID == "selection.clear" {
			cmds[i].Detail = m.clearSelectionDetail()
		}
		cmds[i] = m.describePlaylistCommand(cmds[i])
		if detail, ok := playbackDetails[cmds[i].ID]; ok {
			cmds[i].Detail = detail
		}
		cmds[i].Aliases = paletteAliases(cmds[i].ID)
		cmds[i].Intent = paletteCommandIntent(cmds[i].ID)
		if state, ok := states[cmds[i].ID]; ok {
			cmds[i].CurrentState = state
		}
		if cmds[i].ID == "app.undo" && m.undo.slot.action != nil {
			cmds[i].Detail = m.undoDetail()
		}
	}
	return cmds
}
