package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sadmachine/asanamate/internal/asana"
	"github.com/sadmachine/asanamate/internal/ticket"
)

// Ticket links are cards view targets that open another ticket: the parent
// line above the title, and each row of the Subtasks, Blocked by, and
// Blocking sections. Each section has its own key prefix, followed by the
// linked ticket's gid, since one ticket can sit in two sections.
const (
	parentKey          = "parent"
	subtaskKeyPrefix   = "subtask:"
	blockedByKeyPrefix = "blocked-by:"
	blockingKeyPrefix  = "blocking:"
)

// linkRows returns a reader line per linked ticket, width wide, with the
// target key prefix and the ticket's gid.
func (m *Model) linkRows(prefix string, tasks []asana.Task, width int) string {
	lines := make([]string, len(tasks))
	for i, t := range tasks {
		lines[i] = m.linkRow(prefix+t.GID, t, width)
	}
	return strings.Join(lines, "\n")
}

// linkRow is a linked ticket's reader line, width wide: its check mark and
// name, then its due date, while open, and assignee initials at the right.
// The selected one is marked.
func (m *Model) linkRow(key string, t asana.Task, width int) string {
	mark, name := dimStyle.Render(m.sym.open), ticket.OneLine(t.Name)
	if t.Completed {
		mark, name = okStyle.Render(m.sym.done), dimStyle.Strikethrough(true).Render(name)
	}
	var tail []string
	if label, style := dueLabel(t.DueOn, m.now()); label != "" && !t.Completed {
		tail = append(tail, style.Render(label))
	}
	if v, style := cellValue(t, initialsField, m.rowContext(), m.now()); v != "" {
		tail = append(tail, style.Render(v))
	}
	right := strings.Join(tail, " ")
	rightW := ansi.StringWidth(right)
	if rightW > 0 && width-rightW-1 < 8 {
		right, rightW = "", 0
	}
	line := ansi.Truncate(mark+" "+name, width-rightW-min(rightW, 1), "…")
	if m.fieldKey == key {
		line = m.fieldStyle().Render(ansi.Strip(line))
	}
	if right == "" {
		return line
	}
	return line + strings.Repeat(" ", max(width-ansi.StringWidth(line)-rightW, 1)) + right
}

// markLinks records each linked ticket's row as a target, the first on line.
func (m *Model) markLinks(prefix string, tasks []asana.Task, line int) {
	for i, t := range tasks {
		key := prefix + t.GID
		m.fieldLines[key], m.fieldEnds[key] = line+i, line+i
		m.cardTargets = append(m.cardTargets, key)
	}
}

// parentLine is the line above a subtask's title linking to its parent,
// cut to width; the selected one is marked.
func (m *Model) parentLine(parent asana.Ref, width int) string {
	lead := m.sym.parent + " Subtask of "
	if m.fieldKey == parentKey {
		return m.fieldStyle().Render(ansi.Truncate(lead+ticket.OneLine(parent.Name), width, "…"))
	}
	return ansi.Truncate(dimStyle.Render(lead)+ticket.OneLine(parent.Name), width, "…")
}

// refTasks returns refs as tasks, for linkRows.
func refTasks(refs []asana.Ref) []asana.Task {
	tasks := make([]asana.Task, len(refs))
	for i, r := range refs {
		tasks[i] = asana.Task{GID: r.GID, Name: r.Name, Completed: r.Completed}
	}
	return tasks
}

// isLinkKey reports whether key is a ticket link target.
func isLinkKey(key string) bool {
	return key == parentKey || strings.HasPrefix(key, subtaskKeyPrefix) ||
		strings.HasPrefix(key, blockedByKeyPrefix) || strings.HasPrefix(key, blockingKeyPrefix)
}

// linkedTicket returns the ticket the selected target links to. checked
// reports whether its row shows a check mark, which complete toggles: every
// link but the parent.
func (m *Model) linkedTicket() (linked asana.Task, checked, ok bool) {
	t, ok := m.selectedDetail()
	if !ok || !isLinkKey(m.fieldKey) {
		return asana.Task{}, false, false
	}
	if m.fieldKey == parentKey {
		if t.Parent == nil {
			return asana.Task{}, false, false
		}
		return asana.Task{GID: t.Parent.GID, Name: t.Parent.Name}, false, true
	}
	var tasks []asana.Task
	gid := m.fieldKey[strings.Index(m.fieldKey, ":")+1:]
	switch {
	case strings.HasPrefix(m.fieldKey, subtaskKeyPrefix):
		tasks = t.Subtasks
	case strings.HasPrefix(m.fieldKey, blockedByKeyPrefix):
		tasks = refTasks(t.Dependencies)
	default:
		tasks = refTasks(t.Dependents)
	}
	i := slices.IndexFunc(tasks, func(s asana.Task) bool { return s.GID == gid })
	if i < 0 {
		return asana.Task{}, false, false
	}
	return tasks[i], true, true
}

// openLinked opens the ticket the selected target links to in the reader.
func (m *Model) openLinked() tea.Cmd {
	linked, _, ok := m.linkedTicket()
	if !ok {
		return nil
	}
	return m.openTicket(linked.GID, linked.Name)
}

// completeTarget completes or reopens the linked ticket under the reader's
// cursor, reporting false when the target is not a checked link.
func (m *Model) completeTarget() (tea.Cmd, bool) {
	if !m.focusReader {
		return nil, false
	}
	linked, checked, ok := m.linkedTicket()
	if !ok || !checked {
		return nil, false
	}
	m.edit, m.run = &pendingEdit{ticket: ticket.Ticket{Task: linked}}, nil
	return m.writeComplete(), true
}
