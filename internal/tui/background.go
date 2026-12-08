package tui

import (
	"cmp"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sadmachine/asanamate/internal/config"
)

// Terminal focus reporting (tea.View.ReportFocus) tells the TUI when it is
// in the background. Each timer keeps ticking at its normal interval; while
// the terminal is unfocused, a tick runs only once the timer's
// background_interval has passed since its last run, and never at "0".
// Regaining focus runs every timer whose normal interval has passed.
// Terminals that do not report focus always count as focused.

// backgroundTimer is one timer's last run and unfocused interval.
type backgroundTimer struct {
	ranAt     time.Time
	unfocused time.Duration // 0 pauses the timer while unfocused
}

// backgroundTimers are the timers that background_interval keys govern.
type backgroundTimers struct {
	list, activity, feed backgroundTimer
}

func newBackgroundTimers(cfg config.Config) backgroundTimers {
	def := config.Default()
	list, _ := config.List{BackgroundInterval: cmp.Or(cfg.List.BackgroundInterval, def.List.BackgroundInterval)}.UnfocusedInterval()
	activity, _ := config.Activity{BackgroundInterval: cmp.Or(cfg.Activity.BackgroundInterval, def.Activity.BackgroundInterval)}.UnfocusedInterval()
	feed, _ := config.Feed{BackgroundInterval: cmp.Or(cfg.Feed.BackgroundInterval, def.Feed.BackgroundInterval)}.UnfocusedInterval()
	return backgroundTimers{list: backgroundTimer{unfocused: list}, activity: backgroundTimer{unfocused: activity}, feed: backgroundTimer{unfocused: feed}}
}

// tick reports whether a timer tick runs now, and records the run.
func (t *backgroundTimer) tick(now time.Time, unfocused bool) bool {
	if unfocused && (t.unfocused == 0 || now.Sub(t.ranAt) < t.unfocused) {
		return false
	}
	t.ranAt = now
	return true
}

// catchUp reports whether a timer with a normal interval of interval missed
// a run while unfocused, and records the run.
func (t *backgroundTimer) catchUp(now time.Time, interval time.Duration) bool {
	if interval == 0 || now.Sub(t.ranAt) < interval {
		return false
	}
	t.ranAt = now
	return true
}

// focusChanged records the terminal's focus and, on regaining it, runs the
// timers that came due while unfocused.
func (m *Model) focusChanged(focused bool) tea.Cmd {
	wasUnfocused := m.unfocused
	m.unfocused = !focused
	if !focused || !wasUnfocused {
		return nil
	}
	now := m.now()
	var cmds []tea.Cmd
	if m.timers.list.catchUp(now, m.refreshInterval) {
		cmds = append(cmds, m.timedRefresh())
	}
	if m.ticketOnly() {
		return tea.Batch(cmds...)
	}
	if !m.activity.stopped && m.timers.activity.catchUp(now, m.activity.interval) {
		cmds = append(cmds, m.scanActivity(false))
	}
	if m.timers.feed.catchUp(now, m.feed.interval) {
		cmds = append(cmds, m.refreshFeed())
	}
	return tea.Batch(cmds...)
}
