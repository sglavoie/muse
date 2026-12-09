package tui

import (
	"math"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sglavoie/muse/internal/config"
	"github.com/sglavoie/muse/internal/player"
	"github.com/sglavoie/muse/internal/tui/playback"
	"github.com/sglavoie/muse/internal/tui/statusbar"
	"github.com/sglavoie/muse/internal/tui/styles"
)

// stubLevelPlayer is a player whose level meter returns reading (or no
// reading when ok is false) and records what the interface asked of it.
type stubLevelPlayer struct {
	stubPlayer
	reading   player.Levels
	ok        bool
	enableErr error
	enables   []bool
	reads     int
}

func (s *stubLevelPlayer) SetLevelMeter(enabled bool) error {
	s.enables = append(s.enables, enabled)
	return s.enableErr
}

func (s *stubLevelPlayer) Levels() (player.Levels, bool, error) {
	s.reads++
	return s.reading, s.ok, nil
}

func loudReading() player.Levels {
	return player.Levels{RMS: []float64{-9, -12},
		Bands: []float64{-66, -64, -66, -68, -70, -70, -71, -72, -74, -78}}
}

// levelModel is the playback fixture playing through src with animations on.
func levelModel(t *testing.T, src *stubLevelPlayer, width, height int) Model {
	t.Helper()
	m := newPlaybackFixture()
	m.player = src
	m.motion.enabled = true
	m.motionAllowed = true
	m.levels = levelState{}
	return m.handleWindowSizeMsg(tea.WindowSizeMsg{Width: width, Height: height})
}

// runFrame schedules the next motion frame, waits for it, and delivers it.
func runFrame(t *testing.T, m Model) (Model, motionFrameMsg) {
	t.Helper()
	// Update already scheduled the frame after the last one; drop it and
	// schedule afresh so this frame is the one delivered.
	m.motion.scheduled = false
	m.levels.lastPoll = time.Time{}
	m, cmd := m.scheduleMotion()
	if cmd == nil {
		t.Fatal("no frame was scheduled")
	}
	msg, ok := cmd().(motionFrameMsg)
	if !ok {
		t.Fatal("the frame command did not produce a motion frame")
	}
	next, _ := m.Update(msg)
	return next.(Model), msg
}

func TestDbToLevelIsLinearInDecibels(t *testing.T) {
	cases := []struct{ db, want float64 }{
		{math.Inf(-1), 0},
		{math.NaN(), 0},
		{-90, 0},
		{levelFloorDB, 0},
		{levelFloorDB / 2, 0.5},
		{0, 1},
		{6, 1}, // inter-sample overs clamp
	}
	for _, c := range cases {
		if got := dbToLevel(c.db); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("dbToLevel(%v) = %v, want %v", c.db, got, c.want)
		}
	}
	prev := -1.0
	for db := -60.0; db <= 0; db += 1.5 {
		v := dbToLevel(db)
		if v < prev {
			t.Fatalf("mapping is not monotonic at %v dB", db)
		}
		prev = v
	}
}

func TestLevelTargetsMapBandsAndLoudness(t *testing.T) {
	reading := player.Levels{RMS: []float64{-20, -30},
		Bands: []float64{-120, -90, -85, -80, -75, -70, -79, -79, -79, -40}}
	got := levelTargets(reading)
	if got.bands[0] != 0 {
		t.Errorf("a band under the floor should rest: %v", got.bands)
	}
	if got.bands[9] != 1 {
		t.Errorf("a band over the ceiling should fill its bar: %v", got.bands)
	}
	for i := 2; i < 6; i++ {
		if got.bands[i] <= got.bands[i-1] {
			t.Errorf("louder bands should stand taller: %v", got.bands)
			break
		}
	}
	if got.bands[6] != got.bands[8] {
		t.Errorf("equal levels should stand level: %v", got.bands)
	}
	if want := (dbToLevel(-20+levelRMSLift) + dbToLevel(-30+levelRMSLift)) / 2; got.loudness != want {
		t.Errorf("loudness = %v, want the channels' average %v", got.loudness, want)
	}
	mono := levelTargets(player.Levels{RMS: []float64{-18}})
	if mono.loudness != dbToLevel(-18+levelRMSLift) {
		t.Errorf("mono counts once: %v", mono.loudness)
	}
	silent := levelTargets(player.Levels{RMS: []float64{math.Inf(-1)}, Bands: []float64{math.Inf(-1), math.NaN()}})
	if silent != (levelFrame{}) || meterRow(levelMeterFrame(silent.bands)) != "▁▁▁▁▁▁▁▁▁▁" {
		t.Errorf("silence should rest flat: %+v", silent)
	}
	if levelTargets(player.Levels{}) != (levelFrame{}) {
		t.Error("an empty reading has no level")
	}
}

// meterRow renders a meter alone, as plain text.
func meterRow(meter statusbar.Meter) string {
	sb := statusbar.StatusBar{PlaybackState: playback.StatePlaying, LevelMeter: &meter}
	line := ansi.Strip(sb.Render(0, styles.Styles{}))
	meterText, _, _ := strings.Cut(line, " ")
	return meterText
}

func TestSmoothLevelRisesFastAndFallsSteadily(t *testing.T) {
	up := smoothLevel(0, 1, 0.08)
	if up < 0.6 || up >= 1 {
		t.Fatalf("attack should cover most of a rise in one reading: %v", up)
	}
	down := smoothLevel(1, 0, 0.08)
	if want := 1 - levelDecayPerSec*0.08; math.Abs(down-want) > 1e-9 {
		t.Fatalf("decay = %v, want %v", down, want)
	}
	if got := smoothLevel(0.5, 0.45, 0.08); got != 0.45 {
		t.Fatalf("a small fall should land on the target, not overshoot: %v", got)
	}
	v := 1.0
	for range 10 {
		v = smoothLevel(v, 0, 0.08)
	}
	if v != 0 {
		t.Fatalf("silence should bring the bars to rest within a second: %v", v)
	}
}

func TestLevelHistoryRecordsOneColumnPerStep(t *testing.T) {
	var l levelState
	start := time.Unix(1000, 0)
	for i := range 40 {
		l = l.record(start.Add(time.Duration(i)*levelPollInterval), float64(i%4)/4)
	}
	// 40 readings 80 ms apart span 3.12 s: twelve closed 250 ms steps.
	if len(l.history) != 12 {
		t.Fatalf("history has %d columns, want 12", len(l.history))
	}
	for i, v := range l.history {
		if v < 0.5 {
			t.Fatalf("column %d = %v: each column keeps the loudest reading of its step", i, v)
		}
	}
	for i := range levelHistoryLen * 5 {
		l = l.record(start.Add(time.Duration(i)*levelHistoryStep), 0.5)
	}
	if len(l.history) != levelHistoryLen {
		t.Fatalf("history grew to %d, cap is %d", len(l.history), levelHistoryLen)
	}
}

func TestLevelReadingsDriveTheStatusBarMeter(t *testing.T) {
	src := &stubLevelPlayer{reading: loudReading(), ok: true}
	m := levelModel(t, src, 100, 30)
	if got := m.statusLevelMeter(); got == nil || meterRow(*got) != "▁▁▁▁▁▁▁▁▁▁" {
		t.Fatalf("before any reading the meter rests: %+v", got)
	}
	m, msg := runFrame(t, m)
	if msg.levels == nil || !msg.levels.enabled {
		t.Fatal("the first frame should turn the meter on and read it")
	}
	if len(src.enables) != 1 || !src.enables[0] || src.reads != 1 {
		t.Fatalf("enables %v reads %d", src.enables, src.reads)
	}
	if !m.levels.meterOn || m.levels.mode != levelsLive {
		t.Fatalf("a reading should make the meter live: %+v", m.levels)
	}
	m, _ = runFrame(t, m)
	if len(src.enables) != 1 {
		t.Fatalf("the filter is added once, not per frame: %v", src.enables)
	}
	plain := ansi.Strip(m.RenderStatusBar())
	if strings.Contains(plain, "▁▁▁▁▁▁▁▁▁▁") || strings.Contains(plain, "▶") {
		t.Fatalf("a loud reading should raise the bars: %q", plain)
	}
}

func TestLevelFramesRunAtTheMeterRate(t *testing.T) {
	src := &stubLevelPlayer{reading: loudReading(), ok: true}
	m := levelModel(t, src, 100, 30)
	start := time.Now()
	m, _ = runFrame(t, m)
	m, _ = runFrame(t, m)
	if elapsed := time.Since(start); elapsed < 2*levelPollInterval*9/10 || elapsed > 2*motionSteadyFrame {
		t.Fatalf("two level frames took %v", elapsed)
	}

	// Without levels to read, playback falls back to the steady frame.
	m.cfg.LevelMeter = config.LevelMeterOff
	m.motion.scheduled = false
	before := src.reads
	start = time.Now()
	_, cmd := m.scheduleMotion()
	msg := cmd().(motionFrameMsg)
	if time.Since(start) < motionSteadyFrame*9/10 || msg.levels != nil || src.reads != before {
		t.Fatal("with the meter off, frames are steady and read nothing")
	}
}

func TestLevelReadsAreThrottled(t *testing.T) {
	src := &stubLevelPlayer{reading: loudReading(), ok: true}
	m := levelModel(t, src, 100, 30)
	now := time.Now()
	m, first := m.levelRead(now, motionTransitionFrame)
	if first == nil {
		t.Fatal("the first frame should read")
	}
	_, second := m.levelRead(now.Add(motionTransitionFrame), motionTransitionFrame)
	if second != nil {
		t.Fatal("a transition frame 50 ms later must not read again: at most one read per poll interval")
	}
	_, third := m.levelRead(now.Add(levelPollInterval), motionTransitionFrame)
	if third == nil {
		t.Fatal("a frame a poll interval later should read")
	}
}

func TestLevelsAreOnlyReadWhenSomethingShowsThem(t *testing.T) {
	src := &stubLevelPlayer{reading: loudReading(), ok: true}
	base := levelModel(t, src, 100, 30)
	if !base.levelsWanted() {
		t.Fatal("playing with the status bar meter visible should read levels")
	}
	cases := map[string]func(Model) Model{
		"paused":         func(m Model) Model { m.playback.state = playback.StatePaused; return m },
		"stopped":        func(m Model) Model { m.playback.state = playback.StateStopped; return m },
		"animations off": func(m Model) Model { m.motion.enabled = false; return m },
		"setting off":    func(m Model) Model { m.cfg.LevelMeter = config.LevelMeterOff; return m },
		"fallen back":    func(m Model) Model { m.levels.mode = levelsSynthetic; return m },
		"no level source": func(m Model) Model {
			m.player = &stubPlayer{}
			return m
		},
	}
	for name, change := range cases {
		if change(base).levelsWanted() {
			t.Errorf("%s: levels should not be read", name)
		}
	}

	// Now Playing hides the status bar: levels are read only while the
	// loudness strip fits.
	big := pressKey(levelModel(t, src, 120, 36), "I")
	if !big.nowPlayingShown() || !big.levelsWanted() {
		t.Fatal("Now Playing with room for the strip should read levels")
	}
	small := pressKey(levelModel(t, src, 60, 15), "I")
	if !small.nowPlayingShown() || small.levelsWanted() {
		t.Fatal("a Now Playing too small for the strip shows no levels: nothing should be read")
	}
}
