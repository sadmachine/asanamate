package tui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sadmachine/asanamate/internal/asana"
	"github.com/sadmachine/asanamate/internal/config"
)

type refreshTickMsg struct{ seq uint64 }

// detailCheckMsg carries a ticket-only view's task, loaded on its own to
// decide whether the full ticket needs reloading.
type detailCheckMsg struct {
	task asana.Task
	err  error
}

// refreshWithImages also invalidates loaded and failed inline images. Reload
// the displayed images immediately, even if the task refresh fails.
func (m *Model) refreshWithImages() tea.Cmd {
	m.imageEpoch++
	drop := m.dropImages(nil)
	var images tea.Cmd
	if t, ok := m.selectedDetail(); ok {
		images = m.loadInlineImages(t)
		m.renderDetail(true)
	}
	return tea.Batch(m.refresh(), drop, images)
}

// refresh updates the current view without covering it with a loading modal.
func (m *Model) refresh() tea.Cmd {
	cmd := m.reload()
	m.background = true
	return cmd
}

func (m *Model) scheduleRefresh() tea.Cmd {
	seq := m.refreshSeq
	return tea.Tick(m.refreshInterval, func(time.Time) tea.Msg { return refreshTickMsg{seq: seq} })
}

// autoRefresh keeps one timer chain. A skipped refresh retries next interval.
func (m *Model) autoRefresh(msg refreshTickMsg) tea.Cmd {
	if msg.seq != m.refreshSeq {
		return nil
	}
	next := m.scheduleRefresh()
	if !m.timers.list.tick(m.now(), m.unfocused) {
		return next
	}
	return tea.Batch(next, m.timedRefresh())
}

// timedRefresh is the timer's refresh. It avoids changing the list during
// input or overlapping a task request.
func (m *Model) timedRefresh() tea.Cmd {
	// Activity has its own background timer; tickets pause while it is open.
	if m.activityOpen {
		return nil
	}
	blockedPicker := m.modal != nil && m.modal != m.connectionMenu
	if m.loading || m.waiting != "" || len(m.detailRequests) > 0 || m.filtering || m.help || blockedPicker || m.input != nil || m.form != nil || m.builder != nil ||
		m.run != nil || m.edit != nil || m.timeEntry != nil || m.menuFor != "" {
		return nil
	}
	if m.ticketOnly() {
		return m.checkDetail(m.deps.Ticket)
	}
	cmd := m.refresh()
	m.timerRefresh = true
	return cmd
}

// detailChanged reports whether t, from a newer load, may differ from its
// cached details. Asana bumps modified_at for every new story and field
// change, so an equal value means only reactions can be stale.
func (m *Model) detailChanged(t asana.Task) bool {
	d, ok := m.details[t.GID]
	return !ok || t.ModifiedAt == "" || d.ModifiedAt != t.ModifiedAt || d.NumSubtasks != t.NumSubtasks
}

// checkDetail loads only the task, one request instead of a full ticket's
// three or four.
func (m *Model) checkDetail(gid string) tea.Cmd {
	c := m.deps.Client
	return request(func(ctx context.Context) tea.Msg {
		t, err := c.Task(ctx, gid)
		return detailCheckMsg{task: t, err: err}
	})
}

// gotDetailCheck reloads the ticket when it changed or the check failed, so
// a full load reports the error.
func (m *Model) gotDetailCheck(msg detailCheckMsg) tea.Cmd {
	if msg.err == nil && !m.detailChanged(msg.task) {
		return m.loadTimeSummary(msg.task)
	}
	return m.refresh()
}

func (m *Model) openRefreshInterval() {
	b := newInputBox("Auto-update interval (e.g. 15s or 1m)", "")
	b.area.SetValue(shortDuration(m.refreshInterval))
	b.onSubmit = func(value string) tea.Cmd {
		interval, err := config.ParseRefreshInterval(value)
		if err != nil {
			b.err = err.Error()
			return nil
		}
		m.refreshInterval = interval
		m.refreshSeq++
		m.input = nil
		m.setStatus(statusInfo, "auto-update: "+shortDuration(interval))
		m.saveSetting("list.refresh_interval", shortDuration(interval))
		return m.scheduleRefresh()
	}
	m.input = b
}

// refreshLabel is the statusline's auto-update interval, led by the refresh
// icon, or by "auto" when the symbol set has no icons.
func (m *Model) refreshLabel() string {
	lead := m.sym.icon(iconRefresh)
	if lead == "" {
		lead = "auto "
	}
	return lead + shortDuration(m.refreshInterval)
}

// shortDuration drops a duration's zero trailing units: 1m, not 1m0s.
func shortDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}
