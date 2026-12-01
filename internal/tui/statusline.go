package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sadmachine/asanamate/internal/agents"
	"github.com/sadmachine/asanamate/internal/config"
	"github.com/sadmachine/asanamate/internal/keymap"
	"github.com/sadmachine/asanamate/internal/ticket"
)

// mode returns the statusline's mode name and pill style, and the key hints
// for what has focus.
func (m *Model) mode() (name string, pill lipgloss.Style, hints [][2]string) {
	defer func() {
		if name == "READ" || name == "EDIT" {
			hints = append(hints, m.keyHints("yank")...)
			if !m.readerHidden && m.copySelection().text != "" {
				hints = append(hints, m.keyHints("copy_selection")...)
			}
		}
	}()
	targets := [2]string{keyLabel("main", "down", "up"), "targets"}
	scroll := [2]string{keyLabel("main", "scroll_down", "scroll_up"), "scroll"}
	pane := [2]string{keyLabel("main", "next_pane"), "pane"}
	list := [2]string{keyLabel("main", "focus_list"), "list"}
	if m.ticketOnly() {
		pane, list = [2]string{}, [2]string{} // unbound, so hidden
	}
	switch {
	case m.activityOpen:
		return m.activityMode()
	case m.loading && m.tasks == nil:
		// Only quit works until the first tasks land.
		return "NORMAL", normalPill, [][2]string{{keyLabel("main", "quit"), "quit"}}
	case m.filtering:
		return "FILTER", filterPill, [][2]string{{typedLabel("filter", "done"), "apply"}, {typedLabel("filter", "cancel"), "cancel"}, {typedLabel("filter", "help"), "guide"}}
	case m.composerFocused():
		return "INSERT", editPill, nil
	case m.composerPane():
		return "READ", readPill, [][2]string{scroll, {keyLabel("main", "comment"), "back to comment"}, list}
	case m.focusReader && m.fieldKey == commentKey:
		return "EDIT", editPill, [][2]string{targets, {keyLabel("main", "open"), "add comment"}, scroll, list}
	case m.focusReader && m.editableTarget():
		return "EDIT", editPill, [][2]string{targets, {keyLabel("main", "open"), "edit"}, scroll, list}
	case m.focusReader:
		if m.readerView != config.ViewMarkdown {
			hints := [][2]string{targets}
			open := keyLabel("main", "open")
			if m.fieldKey == tabsKey {
				hints = append(hints, [2]string{open, "switch tab"})
			} else if m.fieldKey == allCommentsKey {
				hints = append(hints, [2]string{open, "show all"})
			} else if strings.HasPrefix(m.fieldKey, prKeyPrefix) {
				hints = append(hints, [2]string{open, "open pull request"})
			} else if m.fieldKey == parentKey {
				hints = append(hints, [2]string{open, "open parent"})
			} else if isLinkKey(m.fieldKey) {
				hints = append(hints, [2]string{open, "open ticket"}, [2]string{keyLabel("main", "complete"), "complete / reopen"})
			} else if t, ok := m.selectedDetail(); ok && m.selectedComment(t) != nil {
				hint := "comment menu"
				if m.clipped[m.fieldKey] {
					hint = "see more"
				}
				hints = append(hints, [2]string{open, hint})
			}
			return "READ", readPill, append(hints, scroll, pane, list)
		}
		return "READ", readPill, [][2]string{{keyLabel("main", "down", "up"), "scroll"}, pane, list}
	case m.focusFeed:
		return "FEED", normalPill, [][2]string{{keyLabel("views", "down", "up"), "move"}, {keyLabel("views", "open"), "open"}, {keyLabel("feed", "prev_source", "next_source"), "source"}, list, {keyLabel("main", "toggle_feed"), "collapse"}}
	case m.focusNav:
		return "PLACES", normalPill, [][2]string{{keyLabel("views", "down", "up"), "move"}, {keyLabel("views", "open"), "open"}, list, {keyLabel("main", "help"), "keys"}}
	}
	return "NORMAL", normalPill, m.keyHints("action", "edit", "log_time", "yank", "filter", "search", "projects", "help")
}

// statusline is the bottom bar: a mode pill, where the list is and what it
// shows, then the key hints for what has focus, or the latest status message
// in their place.
func (m *Model) statusline() string {
	return m.renderStatusline(true)
}

// renderStatusline hides the right side while a toast covers it, so a long
// message cannot peek out from beside the toast. The left side stays in place.
func (m *Model) renderStatusline(showMessage bool) string {
	line, _, _ := m.statuslineLayout(showMessage)
	return line
}

// statusHint is a statusline key hint as drawn, and the one key it shows, or
// "" when it shows several.
type statusHint struct{ text, key string }

// statuslineLayout is renderStatusline's line, with the column its key hints
// start at and the hints, or -1 and nil when they do not show.
func (m *Model) statuslineLayout(showMessage bool) (line string, hintsX int, shown []statusHint) {
	name, pillStyle, hints := m.mode()
	pill := pillStyle.Render(" " + name + " ")
	var segs []string
	switch {
	case m.activityOpen:
		segs = m.activitySegs()
	case m.ticketOnly():
		segs = []string{dimStyle.Render(m.refreshLabel())}
	default:
		segs = m.listSegs()
	}
	connection := m.connectionIndicator()
	segs = append(segs, connection)
	left := pill + " " + strings.Join(segs, dimStyle.Render(" │ "))

	status, level := m.status, m.statusLevel
	if len(m.notices) > 0 {
		status, level = m.notices[0].text, m.notices[0].level
	}
	right := m.renderStatus(level, status)
	if status == "" {
		var parts []string
		for _, h := range hints {
			if h[0] != "" { // unbound
				text := m.accentStyle.Render(h[0]) + " " + dimStyle.Render(h[1])
				key, _ := keymap.Unlabel(h[0])
				parts, shown = append(parts, text), append(shown, statusHint{text, key})
			}
		}
		right = strings.Join(parts, "  ")
	}
	if !showMessage {
		right, shown = "", nil
	}
	gap := m.width - ansi.StringWidth(left) - ansi.StringWidth(right)
	if gap < 2 {
		// Status messages matter more than where the list is.
		if status == "" {
			return ansi.Truncate(pill+" "+connection+" "+strings.Join(segs[:len(segs)-1], dimStyle.Render(" │ ")), m.width, "…"), -1, nil
		}
		return ansi.Truncate(pill+" "+connection+" "+right, m.width, "…"), -1, nil
	}
	if len(shown) == 0 {
		return left + strings.Repeat(" ", gap) + right, -1, nil
	}
	return left + strings.Repeat(" ", gap) + right, m.width - ansi.StringWidth(right), shown
}

// listSegs are the statusline segments for the ticket list: where it is,
// what it shows, and linked agents.
func (m *Model) listSegs() []string {
	segs := []string{m.sym.icon(iconView) + m.viewName()}
	if _, _, split := m.paneWidths(); !split && len(m.deps.State.SavedViews) > 0 {
		segs = append(segs, m.savedViewLabel())
	}
	if m.filtering {
		segs = append(segs, m.filterInput.View())
	} else if f := m.filterInput.Value(); f != "" {
		segs = append(segs, warnStyle.Render(m.sym.icon(iconFilter)+f))
	}
	if m.groupBy != "" {
		segs = append(segs, m.sym.icon(iconGroup)+m.groupBy)
	}
	if m.sortBy.By != "" {
		segs = append(segs, "sort: "+sortLabel(m.sortBy))
	}
	segs = append(segs, fmt.Sprintf("%d/%d", len(m.visible), len(m.tasks)), dimStyle.Render(m.refreshLabel()))
	if s := m.sym.summary(m.linkedAgents(), m.frame); s != "" {
		segs = append(segs, s)
	}
	return segs
}

// viewName is the viewed project's name, Now, or My Tasks.
func (m *Model) viewName() string {
	if m.viewProject != nil {
		return ticket.Clean(m.viewProject.Name)
	}
	if m.nowOpen {
		return "Now"
	}
	return "My Tasks"
}

// linkedAgents returns the agents linked to any loaded ticket, each once:
// tickets can share a branch.
func (m *Model) linkedAgents() []agents.Agent {
	var linked []agents.Agent
	seen := map[agents.Agent]bool{}
	for _, t := range m.tasks {
		for _, a := range m.viewAgents(t) {
			if !seen[a] {
				seen[a] = true
				linked = append(linked, a)
			}
		}
	}
	return linked
}

// helpView renders the key help in one column per help group.
func (m *Model) helpView() string {
	all := m.bindings
	partner, byName := map[string]binding{}, map[string]binding{}
	for _, b := range all {
		if b.Pair != "" {
			partner[b.Pair] = b
		}
		byName[b.Name] = b
	}
	type row struct{ label, desc, group string }
	var rows []row
	keyW := 0
	for _, b := range all {
		// A paired binding shares its partner's row, or takes the partner's
		// place in its group when the partner is unbound.
		if !m.available(b) {
			continue
		}
		if p, ok := byName[b.Pair]; ok {
			if m.available(p) {
				continue
			}
			b.Group = p.Group
		}
		label := keymap.Label(b.keys...)
		if p, ok := partner[b.Name]; ok && m.available(p) {
			label = keymap.Label(b.keys[0], p.keys[0])
		}
		rows = append(rows, row{label, b.Desc, b.Group})
		keyW = max(keyW, ansi.StringWidth(label))
	}
	keyStyle := m.accentStyle.Width(keyW + 2)
	head := editPill.Reverse(false)
	cols := make([]string, len(helpGroups))
	for i, g := range helpGroups {
		lines := []string{head.Render(g)}
		for _, r := range rows {
			if r.group == g {
				lines = append(lines, keyStyle.Render(r.label)+r.desc)
			}
		}
		cols[i] = lipgloss.NewStyle().PaddingRight(4).Render(strings.Join(lines, "\n"))
	}
	body := lipgloss.JoinHorizontal(lipgloss.Top, cols...)
	return m.accentStyle.Render("Keys") + "\n\n" + body + "\n\n" + dimStyle.Render("any key closes")
}
