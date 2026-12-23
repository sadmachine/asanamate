package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sadmachine/asanamate/internal/agents"
	"github.com/sadmachine/asanamate/internal/asana"
	"github.com/sadmachine/asanamate/internal/config"
)

// backgroundModel is a loaded list whose clock the test advances.
func backgroundModel(t *testing.T, cfg config.Config) (*Model, *time.Time) {
	t.Helper()
	m, _ := testModel(t, cfg)
	m.Update(tasksMsg{seq: m.taskSeq, tasks: []asana.Task{openTask}})
	now := testToday
	m.now = func() time.Time { return now }
	return m, &now
}

// ticks sends one tick of each timer and reports which ones ran.
func ticks(m *Model) (list, activity, feed bool) {
	taskSeq, scanSeq, feedSeq := m.taskSeq, m.activity.seq, m.feed.feedSeq
	m.Update(refreshTickMsg{seq: m.refreshSeq})
	m.Update(activityTickMsg{})
	m.Update(feedTickMsg{})
	list, activity, feed = m.taskSeq != taskSeq, m.activity.seq != scanSeq, m.feed.feedSeq != feedSeq
	m.loading, m.activity.loading = false, false
	return list, activity, feed
}

func TestTimersPauseWhileUnfocusedByDefault(t *testing.T) {
	m, now := backgroundModel(t, config.Default())
	if !m.View().ReportFocus {
		t.Fatal("the view must ask the terminal to report focus")
	}
	if list, activity, feed := ticks(m); !list || !activity || !feed {
		t.Fatalf("focused ticks ran list=%v activity=%v feed=%v", list, activity, feed)
	}
	m.Update(tea.BlurMsg{})
	*now = now.Add(time.Hour)
	if list, activity, feed := ticks(m); list || activity || feed {
		t.Fatalf("unfocused ticks ran list=%v activity=%v feed=%v", list, activity, feed)
	}
}

func TestUnfocusedIntervalSlowsTimers(t *testing.T) {
	cfg := config.Default()
	cfg.List.BackgroundInterval, cfg.Activity.BackgroundInterval, cfg.Feed.BackgroundInterval = "10m", "10m", "10m"
	m, now := backgroundModel(t, cfg)
	ticks(m)
	m.Update(tea.BlurMsg{})
	*now = now.Add(5 * time.Minute)
	if list, activity, feed := ticks(m); list || activity || feed {
		t.Fatalf("ticks before background_interval ran list=%v activity=%v feed=%v", list, activity, feed)
	}
	*now = now.Add(5 * time.Minute)
	if list, activity, feed := ticks(m); !list || !activity || !feed {
		t.Fatalf("ticks after background_interval ran list=%v activity=%v feed=%v", list, activity, feed)
	}
}

func TestRegainingFocusRunsOnlyTimersThatCameDue(t *testing.T) {
	m, now := backgroundModel(t, config.Default())
	ticks(m)
	taskSeq, scanSeq, feedSeq := m.taskSeq, m.activity.seq, m.feed.feedSeq
	m.Update(tea.BlurMsg{})
	*now = now.Add(10 * time.Second)
	m.Update(tea.FocusMsg{})
	if m.taskSeq != taskSeq || m.activity.seq != scanSeq || m.feed.feedSeq != feedSeq {
		t.Fatal("a short blur must not run timers")
	}
	m.Update(tea.BlurMsg{})
	*now = now.Add(90 * time.Second) // past the list (30s) and feed (1m) intervals, not Activity's (2m)
	m.Update(tea.FocusMsg{})
	if m.taskSeq == taskSeq || m.feed.feedSeq == feedSeq || m.activity.seq != scanSeq {
		t.Fatalf("catch-up ran list=%v activity=%v feed=%v", m.taskSeq != taskSeq, m.activity.seq != scanSeq, m.feed.feedSeq != feedSeq)
	}
	m.loading = false
	if list, _, _ := ticks(m); !list {
		t.Fatal("focused ticks must run again")
	}
}

// agentPollModel is a model whose first agent poll has finished. An empty
// ticket opens the list; otherwise the model is ticket-only.
func agentPollModel(t *testing.T, ticket, background string) (*Model, *time.Time) {
	t.Helper()
	cfg := config.Default()
	cfg.Agents.Command = "true"
	if background != "" {
		cfg.Agents.BackgroundInterval = background
	}
	m, _ := testModel(t, cfg)
	m.deps.Ticket = ticket
	now := testToday
	m.now = func() time.Time { return now }
	m.Init()
	m.loading = false
	m.Update(agentsMsg{seq: m.agentSeq})
	return m, &now
}

// agentTick sends the current chain's tick and reports whether it polled.
func agentTick(m *Model) bool {
	m.Update(agentTickMsg{seq: m.agentSeq})
	return m.agentPolling
}

func TestAgentPollingPausesAndCatchesUpOnFocus(t *testing.T) {
	for name, ticket := range map[string]string{"list": "", "ticket-only": "1"} {
		t.Run(name, func(t *testing.T) {
			m, now := agentPollModel(t, ticket, "")
			*now = now.Add(agentRefresh)
			if !agentTick(m) {
				t.Fatal("a focused tick must poll")
			}
			m.Update(agentsMsg{seq: m.agentSeq})

			m.Update(tea.BlurMsg{})
			*now = now.Add(time.Hour)
			_, cmd := m.Update(agentTickMsg{seq: m.agentSeq})
			if m.agentPolling {
				t.Fatal("an unfocused tick must not poll by default")
			}
			if cmd == nil {
				t.Fatal("a paused chain must keep ticking")
			}

			paused := m.agentSeq
			m.Update(tea.FocusMsg{})
			if !m.agentPolling {
				t.Fatal("regaining focus must poll when the interval has passed")
			}
			m.Update(agentsMsg{seq: m.agentSeq})
			if _, cmd := m.Update(agentTickMsg{seq: paused}); cmd != nil || m.agentPolling {
				t.Fatal("the paused chain's tick must stop once focus started a new chain")
			}
			if !agentTick(m) {
				t.Fatal("the resumed chain must keep polling")
			}
		})
	}
}

func TestAgentBackgroundIntervalSlowsPolling(t *testing.T) {
	m, now := agentPollModel(t, "1", "10m")
	m.Update(tea.BlurMsg{})
	*now = now.Add(5 * time.Minute)
	if agentTick(m) {
		t.Fatal("polled before agents.background_interval")
	}
	*now = now.Add(5 * time.Minute)
	if !agentTick(m) {
		t.Fatal("did not poll after agents.background_interval")
	}
}

func TestRepeatedFocusChangesKeepOneAgentChain(t *testing.T) {
	m, now := agentPollModel(t, "1", "")
	flicker := func() {
		for range 5 {
			m.Update(tea.BlurMsg{})
			m.Update(tea.FocusMsg{})
		}
	}
	seq := m.agentSeq
	*now = now.Add(agentRefresh - time.Second)
	flicker()
	if m.agentPolling || m.agentSeq != seq {
		t.Fatal("focus before the interval must leave the pending tick to poll")
	}
	*now = now.Add(time.Second)
	flicker()
	if !m.agentPolling || m.agentSeq != seq+1 {
		t.Fatalf("polling = %v after %d new chains, want one", m.agentPolling, m.agentSeq-seq)
	}
	// The command is still running: however long it takes, focus must not
	// start another beside it.
	*now = now.Add(time.Minute)
	flicker()
	if m.agentSeq != seq+1 {
		t.Fatal("focus started a poll while one was running")
	}
	m.Update(agentsMsg{seq: m.agentSeq})
	flicker()
	if m.agentPolling || m.agentSeq != seq+1 {
		t.Fatal("the interval must count from the end of a poll")
	}
}

func TestSpinnerPausesWhileUnfocused(t *testing.T) {
	for name, ticket := range map[string]string{"list": "", "ticket-only": "1"} {
		t.Run(name, func(t *testing.T) {
			m, _ := agentPollModel(t, ticket, "")
			working := agentsMsg{list: []agents.Agent{onBranch(agents.Working, "")}}
			m.Update(working)
			if !m.spinning {
				t.Fatal("a working agent must spin")
			}
			m.Update(tea.BlurMsg{})
			if _, cmd := m.Update(spinnerTickMsg{}); cmd != nil || m.spinning {
				t.Fatal("the spinner must stop while unfocused")
			}
			m.Update(working)
			if m.spinning {
				t.Fatal("a poll must not restart the spinner while unfocused")
			}
			if _, cmd := m.Update(tea.FocusMsg{}); cmd == nil || !m.spinning {
				t.Fatal("regaining focus must restart the spinner")
			}
		})
	}
}

func TestPaneUnfocusedAtStartup(t *testing.T) {
	t.Run("unfocused", func(t *testing.T) {
		m, now := agentPollModel(t, "1", "")
		m.Update(paneFocusMsg{unfocused: true})
		*now = now.Add(time.Hour)
		if agentTick(m) {
			t.Fatal("a pane that started unfocused must not poll")
		}
		m.Update(tea.FocusMsg{})
		if !m.agentPolling {
			t.Fatal("focusing the pane must resume polling")
		}
	})
	t.Run("focused", func(t *testing.T) {
		m, _ := agentPollModel(t, "1", "")
		m.Update(paneFocusMsg{})
		if !agentTick(m) {
			t.Fatal("a pane that started focused must keep polling")
		}
	})
	t.Run("focus event came first", func(t *testing.T) {
		m, _ := agentPollModel(t, "1", "")
		m.Update(tea.FocusMsg{})
		m.Update(paneFocusMsg{unfocused: true})
		if !agentTick(m) {
			t.Fatal("a focus event must outrank the older check")
		}
	})
}

func TestPaneUnfocused(t *testing.T) {
	for out, want := range map[string]bool{
		"1|0|1\n": true,  // shown by no client
		"1|1|0\n": true,  // on screen beside the active pane
		"1|0|0\n": true,  // neither
		"1|1|1\n": false, // on screen and active
		"0|0|0\n": false, // focus-events off: no event would ever resume it
		"1||1\n":  false, // tmux without window_active_clients
		"":        false,
	} {
		if got := paneUnfocused(out); got != want {
			t.Errorf("paneUnfocused(%q) = %v, want %v", out, got, want)
		}
	}
}
