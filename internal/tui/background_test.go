package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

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
