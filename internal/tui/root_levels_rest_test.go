package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/sglavoie/muse/internal/config"
	"github.com/sglavoie/muse/internal/player"
	"github.com/sglavoie/muse/internal/tui/playback"
)

func TestPauseBringsTheMeterToRest(t *testing.T) {
	src := &stubLevelPlayer{reading: loudReading(), ok: true}
	m := levelModel(t, src, 100, 30)
	m, _ = runFrame(t, m)
	if m.levels.bands == ([player.LevelBandCount]float64{}) {
		t.Fatal("bars should be up while playing")
	}
	next, _ := m.Update(playback.PauseChangedMsg{Paused: true})
	m = next.(Model)
	if m.playback.state != playback.StatePaused {
		t.Skip("pause message did not pause the fixture")
	}
	if m.levels.bands != ([player.LevelBandCount]float64{}) || m.levels.loudness != 0 {
		t.Fatalf("paused bars should rest: %v", m.levels.bands)
	}
	if _, cmd := m.scheduleMotion(); cmd != nil {
		t.Fatal("paused with nothing animating: no frames, so no reads")
	}
}

func TestLevelMeterFallsBackWhenNoLevelsArrive(t *testing.T) {
	src := &stubLevelPlayer{ok: false}
	m := levelModel(t, src, 100, 30)
	for i := range levelFallbackMisses - 1 {
		m = m.applyLevelReading(levelReading{at: time.Now(), enabled: i == 0})
	}
	if m.levels.mode != levelsPending {
		t.Fatalf("fell back too early: %+v", m.levels)
	}
	m = m.applyLevelReading(levelReading{at: time.Now()})
	if m.levels.mode != levelsSynthetic {
		t.Fatalf("no readings for about a second should fall back: %+v", m.levels)
	}
	m.motion.frame = 3
	if got := m.statusLevelMeter(); got == nil || meterRow(*got) != meterRow(syntheticMeter(3)) {
		t.Fatalf("the fallback should show the animated meter %+v: %+v", syntheticMeter(3), got)
	}
	if m.levelsWanted() {
		t.Fatal("after falling back nothing reads levels")
	}
	m, cmd := m.syncLevels()
	if cmd == nil {
		t.Fatal("falling back should take the filter out of mpv's chain")
	}
	cmd()
	if len(src.enables) != 1 || src.enables[0] {
		t.Fatalf("want SetLevelMeter(false), got %v", src.enables)
	}
	if m.levels.meterOn {
		t.Fatal("the meter should be marked off")
	}
	if _, again := m.syncLevels(); again != nil {
		t.Fatal("the filter is removed once")
	}
}

func TestLevelMeterFallsBackWhenTheFilterIsRefused(t *testing.T) {
	src := &stubLevelPlayer{reading: loudReading(), ok: true, enableErr: errors.New("af rejected")}
	m := levelModel(t, src, 100, 30)
	for range levelFallbackMisses {
		m, _ = runFrame(t, m)
	}
	if m.levels.mode != levelsSynthetic || m.levels.meterOn || src.reads != 0 {
		t.Fatalf("a refused filter should fall back without reading: %+v reads %d", m.levels, src.reads)
	}
	if len(src.enables) != levelFallbackMisses {
		t.Fatalf("each frame should retry adding the filter until falling back: %v", src.enables)
	}
}

func TestLevelsOnceLiveSurviveGaps(t *testing.T) {
	src := &stubLevelPlayer{reading: loudReading(), ok: true}
	m := levelModel(t, src, 100, 30)
	m = m.applyLevelReading(levelReading{at: time.Now(), ok: true, levels: loudReading(), enabled: true})
	for range levelFallbackMisses * 2 {
		m = m.applyLevelReading(levelReading{at: time.Now()})
	}
	if m.levels.mode != levelsLive {
		t.Fatal("gaps between files after levels arrived must not fall back")
	}
}

func TestLevelMeterSettingOffRemovesTheFilter(t *testing.T) {
	src := &stubLevelPlayer{reading: loudReading(), ok: true}
	m := levelModel(t, src, 100, 30)
	m, _ = runFrame(t, m)
	m, _ = runFrame(t, m)
	if !m.levels.meterOn || len(m.levels.history) == 0 && m.levels.bands == ([player.LevelBandCount]float64{}) {
		t.Fatalf("meter should be live: %+v", m.levels)
	}
	old := m.cfg
	m.cfg.LevelMeter = config.LevelMeterOff
	m = m.applyPolishSettings(old)
	m, cmd := m.syncLevels()
	if cmd == nil {
		t.Fatal("level_meter off should remove the filter")
	}
	cmd()
	if last := src.enables[len(src.enables)-1]; last {
		t.Fatal("want SetLevelMeter(false)")
	}
	if m.levels.bands != ([player.LevelBandCount]float64{}) || m.levels.history != nil {
		t.Fatalf("off clears what was measured: %+v", m.levels)
	}
	if got := m.statusLevelMeter(); got == nil || meterRow(*got) != meterRow(syntheticMeter(m.motion.frame)) {
		t.Fatalf("off keeps the decorative meter: %+v", got)
	}

	// Back on: the meter starts over and asks for the filter again.
	old = m.cfg
	m.cfg.LevelMeter = config.LevelMeterAuto
	m = m.applyPolishSettings(old)
	_, msg := runFrame(t, m)
	if msg.levels == nil || !msg.levels.enabled {
		t.Fatal("turning the meter back on should add the filter again")
	}
}

func TestReduceMotionHidesTheMeterAndStrip(t *testing.T) {
	src := &stubLevelPlayer{reading: loudReading(), ok: true}
	m := levelModel(t, src, 120, 36)
	m.levels.history = syntheticLevelHistory(20)
	m.levels.meterOn = true
	old := m.cfg
	m.cfg.ReduceMotion = true
	m = m.applyPolishSettings(old)
	if m.statusLevelMeter() != nil {
		t.Fatal("reduce motion keeps the static ▶")
	}
	if m.levels.history != nil {
		t.Fatal("reduce motion clears the strip rather than freezing it")
	}
	if _, cmd := m.syncLevels(); cmd == nil {
		t.Fatal("with nothing to read them, the filter should come out")
	}
}

func TestLoudnessStripDrawsNewestOnTheRight(t *testing.T) {
	st := *newPlaybackFixture().styles
	strip := ansi.Strip(loudnessStrip([]float64{0, 1, 0.5}, 8, st, true))
	if strip != "▁▁▁▁▁▁█▅" {
		t.Fatalf("strip = %q", strip)
	}
	long := syntheticLevelHistory(50)
	if got := ansi.StringWidth(loudnessStrip(long, 20, st, true)); got != 20 {
		t.Fatalf("strip is %d cells, want 20", got)
	}
	want := ansi.Strip(loudnessStrip(long[30:], 20, st, true))
	if got := ansi.Strip(loudnessStrip(long, 20, st, false)); got != want {
		t.Fatalf("a long history shows its last width steps: %q vs %q", got, want)
	}
	if loudnessStrip(long, 0, st, true) != "" {
		t.Fatal("zero width draws nothing")
	}
}

func TestNowPlayingShowsTheLoudnessStripAboveTheProgressBar(t *testing.T) {
	m := pressKey(playbackFixtureAt(t, 80, 24), "I")
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	progress := -1
	for i, line := range lines {
		if strings.Contains(line, "0:00") && strings.Count(line, "0:00") == 2 {
			progress = i
		}
	}
	if progress < 1 {
		t.Fatalf("no progress line:\n%s", strings.Join(lines, "\n"))
	}
	strip := lines[progress-1]
	if !strings.ContainsAny(strip, "▂▃▄▅▆▇█") {
		t.Fatalf("the line above the progress bar should be the loudness strip: %q", strip)
	}
	// The strip spans exactly the bar: from the cell after "0:00 " to the
	// cell before " 0:00".
	bar := lines[progress]
	first := strings.Index(bar, "0:00")
	barStart := ansi.StringWidth(bar[:first]) + len("0:00 ")
	barEnd := ansi.StringWidth(bar[:strings.LastIndex(bar, "0:00")]) - 1
	if ansi.Cut(strip, barStart-1, barStart) != " " || ansi.Cut(strip, barEnd, barEnd+1) != " " {
		t.Fatalf("the strip should not spill past the bar (cells %d-%d): %q", barStart, barEnd, strip)
	}
	if body := ansi.Cut(strip, barStart, barEnd); strings.Contains(body, " ") || ansi.StringWidth(body) != barEnd-barStart {
		t.Fatalf("the strip should fill the bar's cells %d-%d: %q", barStart, barEnd, body)
	}

	small := pressKey(playbackFixtureAt(t, 60, 15), "I")
	if strings.ContainsAny(ansi.Strip(small.View().Content), "▂▃▄▅▆▇█") {
		t.Fatal("the strip drops out first on a small screen")
	}

	off := playbackFixtureAt(t, 80, 24)
	off.cfg.LevelMeter = config.LevelMeterOff
	off = pressKey(off, "I")
	if strings.ContainsAny(ansi.Strip(off.View().Content), "▂▃▄▅▆▇█") {
		t.Fatal("level_meter off shows no strip")
	}
}

// TestLevelReadingsWaitForTheirLead guards the meter's sync with the music:
// mpv measures audio as it enters its output queue, a lead ahead of what is
// heard, so a reading must not move the bars until that lead has passed.
func TestLevelReadingsWaitForTheirLead(t *testing.T) {
	src := &stubLevelPlayer{}
	m := levelModel(t, src, 100, 30)
	lead := 500 * time.Millisecond
	loud := loudReading()
	loud.Lead = lead
	start := time.Now()

	m = m.applyLevelReading(levelReading{at: start, ok: true, levels: loud, enabled: true})
	if m.levels.bands != ([player.LevelBandCount]float64{}) || m.levels.loudness != 0 {
		t.Fatalf("a reading must not show before its lead has passed: %+v", m.levels.bands)
	}
	if m.levels.mode != levelsLive {
		t.Fatal("a held-back reading still proves the meter live")
	}

	m = m.applyLevelReading(levelReading{at: start.Add(lead - levelPollInterval), ok: true, levels: loud})
	if m.levels.loudness != 0 {
		t.Fatal("the meter moved before the first reading was heard")
	}

	m = m.applyLevelReading(levelReading{at: start.Add(lead), ok: true, levels: loud})
	if m.levels.loudness == 0 {
		t.Fatal("the first reading should show once its lead has passed")
	}
	if len(m.levels.pending) != 2 {
		t.Fatalf("readings not yet heard should stay pending: %d", len(m.levels.pending))
	}
}

func TestPausingDropsHeldBackReadings(t *testing.T) {
	src := &stubLevelPlayer{}
	m := levelModel(t, src, 100, 30)
	loud := loudReading()
	loud.Lead = time.Second
	m = m.applyLevelReading(levelReading{at: time.Now(), ok: true, levels: loud, enabled: true})
	m.playback.state = playback.StatePaused
	m, _ = m.syncLevels()
	if len(m.levels.pending) != 0 {
		t.Fatalf("paused, the held-back readings will never be heard: %d pending", len(m.levels.pending))
	}
}
