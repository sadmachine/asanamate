package tui

import (
	"cmp"
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sadmachine/asanamate/internal/config"
)

// Terminal focus reporting (tea.View.ReportFocus) tells the TUI when it is
// in the background. Each timer keeps ticking at its normal interval; while
// the terminal is unfocused, a tick runs only once the timer's
// background_interval has passed since its last run, and never at "0".
// Regaining focus runs every timer whose normal interval has passed.
// Terminals that do not report focus always count as focused. The spinner
// also stops while unfocused.

// backgroundTimer is one timer's last run and unfocused interval.
type backgroundTimer struct {
	ranAt     time.Time
	unfocused time.Duration // 0 pauses the timer while unfocused
}

// backgroundTimers are the timers that background_interval keys govern.
type backgroundTimers struct {
	list, activity, feed, agents backgroundTimer
}

func newBackgroundTimers(cfg config.Config) backgroundTimers {
	def := config.Default()
	list, _ := config.List{BackgroundInterval: cmp.Or(cfg.List.BackgroundInterval, def.List.BackgroundInterval)}.UnfocusedInterval()
	activity, _ := config.Activity{BackgroundInterval: cmp.Or(cfg.Activity.BackgroundInterval, def.Activity.BackgroundInterval)}.UnfocusedInterval()
	feed, _ := config.Feed{BackgroundInterval: cmp.Or(cfg.Feed.BackgroundInterval, def.Feed.BackgroundInterval)}.UnfocusedInterval()
	agents, _ := config.Agents{BackgroundInterval: cmp.Or(cfg.Agents.BackgroundInterval, def.Agents.BackgroundInterval)}.UnfocusedInterval()
	return backgroundTimers{
		list: backgroundTimer{unfocused: list}, activity: backgroundTimer{unfocused: activity},
		feed: backgroundTimer{unfocused: feed}, agents: backgroundTimer{unfocused: agents},
	}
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

// focusChanged handles a focus event from the terminal.
func (m *Model) focusChanged(focused bool) tea.Cmd {
	m.focusReported = true
	return m.setFocused(focused)
}

// setFocused records the terminal's focus and, on regaining it, restarts the
// spinner and runs the timers that came due while unfocused.
func (m *Model) setFocused(focused bool) tea.Cmd {
	wasUnfocused := m.unfocused
	m.unfocused = !focused
	if !focused || !wasUnfocused {
		return nil
	}
	now := m.now()
	cmds := []tea.Cmd{m.startSpinner(), m.catchUpAgents(now)}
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

// paneCheckDelay lets the terminal process the request for focus events before
// the check, so focusing the pane after the check sends an event.
const paneCheckDelay = time.Second

type paneFocusMsg struct{ unfocused bool }

// checkPaneFocus finds out whether asanamate started in a tmux pane without
// focus: one that no client shows, or one beside its window's active pane.
// tmux reports focus only when it changes, so such a pane gets no event until
// it first gains focus.
func (m *Model) checkPaneFocus() tea.Cmd {
	pane := os.Getenv("TMUX_PANE") // unset in popups, which always have focus
	if !m.deps.InTmux || pane == "" {
		return nil
	}
	return tea.Tick(paneCheckDelay, func(time.Time) tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "tmux", "display-message", "-p", "-t", pane, "#{focus-events}|#{window_active_clients}|#{pane_active}").Output()
		return paneFocusMsg{unfocused: err == nil && paneUnfocused(string(out))}
	})
}

// paneUnfocused reads checkPaneFocus's tmux output. A pane counts as unfocused
// only if tmux reports focus changes; otherwise nothing would resume it.
func paneUnfocused(out string) bool {
	f := strings.Split(strings.TrimSpace(out), "|")
	return len(f) == 3 && f[0] == "1" && (f[1] == "0" || f[2] == "0")
}

// gotPaneFocus applies the startup check, unless a focus event, which is
// newer than the check, already arrived.
func (m *Model) gotPaneFocus(msg paneFocusMsg) tea.Cmd {
	if !msg.unfocused || m.focusReported {
		return nil
	}
	return m.setFocused(false)
}
