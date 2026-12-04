package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/sadmachine/asanamate/internal/filter"
)

// filterGuide is the hint for the filter guide key, or "" when unbound.
func filterGuide() string {
	if k := typedLabel("filter", "help"); k != "" {
		return k + " guide"
	}
	return ""
}

// filterHints keeps available fields visible next to the filter editor.
func (m *Model) filterHints() []string {
	if m.activityOpen {
		return nil
	}
	if !m.filtering || m.width < 1 || m.bodyHeight() < 4 {
		return nil
	}
	parts := []string{"FILTER BY"}
	for _, key := range filter.Keys() {
		parts = append(parts, key+":")
	}
	if g := filterGuide(); g != "" {
		parts = append(parts, g)
	}
	var lines []string
	var line []string
	width := 0
	for _, part := range parts {
		gap := 0
		if len(line) > 0 {
			gap = 2
		}
		if width+gap+ansi.StringWidth(part) > m.width && len(line) > 0 {
			lines = append(lines, m.styleFilterHint(line))
			line, width, gap = nil, 0, 0
		}
		line = append(line, part)
		width += gap + ansi.StringWidth(part)
	}
	if len(line) > 0 {
		lines = append(lines, m.styleFilterHint(line))
	}
	if maxLines := m.bodyHeight() - 3; len(lines) > maxLines {
		lines = lines[:maxLines]
		if g := filterGuide(); g != "" {
			lines[maxLines-1] = m.styleFilterHint([]string{g})
		}
	}
	return lines
}

func (m *Model) filterHintHeight() int { return len(m.filterHints()) }

func (m *Model) styleFilterHint(parts []string) string {
	styled := make([]string, len(parts))
	for i, part := range parts {
		switch part {
		case "FILTER BY":
			styled[i] = dimStyle.Render(part)
		case filterGuide():
			styled[i] = m.accentStyle.Render(typedLabel("filter", "help")) + dimStyle.Render(" guide")
		default:
			styled[i] = m.accentStyle.Render(part)
		}
	}
	return strings.Join(styled, "  ")
}

func (m *Model) filterHelpView() string {
	key := func(s string) string { return m.accentStyle.Render(s) }
	if m.width < 72 {
		return key("Filters") + "\n" +
			key("words") + " search titles\n" +
			key("section:  project:  assignee:  tag:") + "\n" +
			key("is:open  is:done  is:subtask") + "\n" +
			key("due:") + " overdue today week none\n" +
			key("start:") + " past today week future none\n" +
			key("schedule:active") + " within date window\n" +
			key("agent:any  agent:none  agent:<state>") + "\n" +
			dimStyle.Render("waiting working completed idle unknown") + "\n" +
			key("branch:  git:  blocked:") + " any none\n" +
			key("new:") + " ticket change comment\n" +
			"  mention assigned  " + key("waiting:reply") + "\n" +
			key("pr:") + " open draft merged closed\n" +
			key("checks:") + " passing failing pending\n" +
			key("review:") + " approved changes pending\n" +
			"Spaces combine; " + key("-term") + " excludes;\n" +
			key(`"two words"`) + " groups. " + dimStyle.Render("any key closes")
	}
	return key("Filters") + "\n\n" +
		key("words") + " search titles\n" +
		key("section:  project:  assignee:  tag:") + " match names\n" +
		key("project:<name>[<a>|<b>]") + " matches named sections of that project\n" +
		key("is:open  is:done  is:subtask") + " filter completion and subtasks\n" +
		key("due:overdue  due:today  due:week  due:none") + " filter due dates\n" +
		key("start:") + " past today week future none YYYY-MM-DD\n" +
		key("schedule:active  schedule:YYYY-MM-DD") + " today or a date in the window\n" +
		key("agent:any  agent:none  agent:<state>") + " filter linked agents\n" +
		dimStyle.Render("States: waiting, working, completed, idle, unknown") + "\n" +
		key("branch:any  branch:none  branch:<name>") + " filter saved branches\n" +
		key("git:dirty  git:unpushed  git:gone  git:any  git:none") + " filter branch state\n" +
		key("blocked:any  blocked:none") + " filter open dependencies\n" +
		key("new:ticket  new:change  new:comment  new:mention  new:assigned") + " since you looked\n" +
		key("waiting:reply") + " your comment is the newest\n" +
		key("pr:open  pr:draft  pr:merged  pr:closed") + " filter pull requests\n" +
		key("checks:passing  checks:failing  checks:pending") + " checks of open pull requests\n" +
		key("review:approved  review:changes  review:pending") + " reviews of open pull requests\n\n" +
		"Spaces combine terms. " + key("-term") + " excludes. " + key(`"two words"`) + " groups words.\n\n" +
		dimStyle.Render(`is:open section:"in progress" -tag:blocked`) + "\n\n" +
		dimStyle.Render("any key closes · return to filter")
}
