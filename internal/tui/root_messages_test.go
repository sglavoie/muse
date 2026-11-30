package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestRecentMessagesPaletteAndModal(t *testing.T) {
	m := newRichFixture()
	m = m.handleWindowSizeMsg(tea.WindowSizeMsg{Width: 60, Height: 15})
	m.statusBar.Notify("Export saved to /a/very/long/path/" + strings.Repeat("音楽", 45))
	var cmd tea.Cmd
	for _, entry := range m.BuildPaletteCommands() {
		if entry.ID == "messages.show" {
			cmd = entry.Exec()
		}
	}
	if cmd == nil {
		t.Fatal("missing recent messages command")
	}
	next, _ := m.Update(cmd())
	m = next.(Model)
	if !m.hasActiveOverlay() || m.ActiveOverlayName() != "recent_messages" {
		t.Fatal("history is not treated as an overlay")
	}
	screen := ansi.Strip(m.View().Content)
	if !strings.Contains(screen, "Recent messages") || !strings.Contains(screen, "Export saved") {
		t.Fatalf("missing history: %s", screen)
	}
	for _, line := range strings.Split(screen, "\n") {
		if ansi.StringWidth(line) > 60 {
			t.Fatalf("overwide line: %q", line)
		}
	}
	cursor := m.library.Cursor
	m = pressKey(m, "j")
	if m.library.Cursor != cursor {
		t.Fatal("history navigation leaked into library")
	}
	m = pressKey(m, "y") // copy keeps the overlay open; pressKey does not execute the clipboard command
	if m.overlay.messages == nil {
		t.Fatal("history unexpectedly closed")
	}
	m = pressEsc(m)
	if m.hasActiveOverlay() {
		t.Fatal("escape did not dismiss history")
	}
}

func TestRecentMessagesKeyTogglesHistoryFromAnyView(t *testing.T) {
	for _, view := range []viewID{viewLibrary, viewQueue, viewPlaylists, viewBrowse, viewFavorites, viewTags, viewMixes, viewInsights} {
		m := newRichFixture()
		m = m.handleWindowSizeMsg(tea.WindowSizeMsg{Width: 100, Height: 30})
		m.ActiveView = view
		m.statusBar.NotifyError("Playback failed: decoder error")
		if !strings.Contains(ansi.Strip(m.RenderStatusBar()), "! errors · ctrl+e") {
			t.Fatalf("view %d: indicator does not name the key", view)
		}
		m = pressKey(m, "ctrl+e")
		if m.overlay.messages == nil {
			t.Fatalf("view %d: ctrl+e did not open recent messages", view)
		}
		if !strings.Contains(m.overlay.messages.CopyText(), "Playback failed: decoder error") {
			t.Fatalf("view %d: history lacks the error text", view)
		}
		if strings.Contains(ansi.Strip(m.RenderStatusBar()), "! errors") {
			t.Fatalf("view %d: opened errors remain unread", view)
		}
		m = pressKey(m, "ctrl+e")
		if m.overlay.messages != nil {
			t.Fatalf("view %d: ctrl+e did not close recent messages", view)
		}
	}
}
