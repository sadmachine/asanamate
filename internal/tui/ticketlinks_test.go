package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sadmachine/asanamate/internal/asana"
	"github.com/sadmachine/asanamate/internal/config"
)

// linkedModel is editModel whose ticket is a subtask with subtasks and
// dependencies of its own.
func linkedModel(t *testing.T) (*Model, *[]string) {
	t.Helper()
	m, writes := editModel(t)
	tk := m.details["1"]
	due := "2099-01-02"
	tk.Parent = &asana.Ref{GID: "p", Name: "Login epic"}
	tk.Subtasks = []asana.Task{
		{GID: "s1", Name: "Repro", Completed: true},
		{GID: "s2", Name: "Patch", StartOn: new("2099-01-01"), DueOn: &due, Assignee: &asana.Ref{GID: "u1", Name: "Amy Lee"}},
	}
	tk.Dependencies = []asana.Ref{{GID: "d1", Name: "Migrate users"}}
	tk.Dependents = []asana.Ref{{GID: "d2", Name: "Drop SSO", Completed: true}}
	m.details["1"] = tk
	return m, writes
}

func TestReaderLinksEveryLayout(t *testing.T) {
	names := map[string]string{
		parentKey:                 "Subtask of Login epic",
		subtaskKeyPrefix + "s1":   "✓ Repro",
		subtaskKeyPrefix + "s2":   "Patch",
		blockedByKeyPrefix + "d1": "Migrate users",
		blockingKeyPrefix + "d2":  "✓ Drop SSO",
	}
	for _, view := range []string{config.ViewCards, config.ViewStreamlined} {
		for _, width := range []int{60, 120} {
			m, _ := linkedModel(t)
			m.readerView = view
			tk := m.details["1"]
			lines := cardLines(t, m, tk, width)
			for key, want := range names {
				i := slices.Index(m.cardTargets, key)
				if i < 0 || !strings.Contains(lines[m.fieldLines[key]], want) {
					t.Errorf("%s %d: %s at %d (target %d), want %q in:\n%s", view, width, key, m.fieldLines[key], i, want, strings.Join(lines, "\n"))
				}
			}
			if slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, "Parent ") }) {
				t.Errorf("%s %d: the details repeat the parent line:\n%s", view, width, strings.Join(lines, "\n"))
			}
			if m.cardTargets[0] != parentKey {
				t.Errorf("%s %d: first target = %q, want the parent", view, width, m.cardTargets[0])
			}
			if line := lines[m.fieldLines[subtaskKeyPrefix+"s2"]]; !strings.Contains(line, "Jan 1 2099–Jan 2 2099  AL") {
				t.Errorf("%s %d: subtask row %q lacks its schedule and assignee", view, width, line)
			}
		}
	}
}

func TestEnterOpensLinkedTicket(t *testing.T) {
	m, _ := linkedModel(t)
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	m.focusReaderPane()
	for key, gid := range map[string]string{parentKey: "p", subtaskKeyPrefix + "s2": "s2", blockingKeyPrefix + "d2": "d2"} {
		m.focusReader, m.fieldKey, m.openGID = true, key, ""
		if m.open(tea.KeyPressMsg{}) == nil || m.openGID != gid {
			t.Errorf("%s: openGID = %q, want %q", key, m.openGID, gid)
		}
	}
	m.focusReader, m.fieldKey = true, subtaskKeyPrefix+"s2"
	if _, _, hints := m.mode(); !slices.ContainsFunc(hints, func(h [2]string) bool { return h[1] == "open ticket" }) {
		t.Fatalf("hints = %q", hints)
	}
	m.fieldKey = parentKey
	if _, _, hints := m.mode(); !slices.ContainsFunc(hints, func(h [2]string) bool { return h[1] == "open parent" }) {
		t.Fatalf("hints = %q", hints)
	}
}

func TestCompleteKeyTogglesLinkedTicket(t *testing.T) {
	for key, want := range map[string]string{
		subtaskKeyPrefix + "s2":   `PUT /tasks/s2 {"data":{"completed":true}}`,
		subtaskKeyPrefix + "s1":   `PUT /tasks/s1 {"data":{"completed":false}}`,
		blockingKeyPrefix + "d2":  `PUT /tasks/d2 {"data":{"completed":false}}`,
		blockedByKeyPrefix + "d1": `PUT /tasks/d1 {"data":{"completed":true}}`,
		// The parent row has no check mark, so x completes the shown ticket.
		parentKey: `PUT /tasks/1 {"data":{"completed":true}}`,
	} {
		m, writes := linkedModel(t)
		m.focusReader, m.fieldKey = true, key
		press(m, "x")
		if len(*writes) != 1 || !sameWrite((*writes)[0], want) {
			t.Errorf("%s: writes = %q, want %q (status %q)", key, *writes, want, m.status)
		}
	}
}

func TestListRowMarksSubtask(t *testing.T) {
	for name, set := range symbolSets {
		m, _ := editModel(t)
		m.sym = set
		sub := asana.Task{GID: "2", Name: "Patch", Parent: &asana.Ref{GID: "1", Name: "Fix"}}
		m.tasks, m.visible = append(m.tasks, sub), append(m.visible, sub)
		m.measureColumns()
		row, _ := m.listRow(1, m.rowCols(80))
		if got, want := ansi.Strip(row[0]), set.open+"  "+set.subtask+" Patch  part of Fix"; got != want {
			t.Errorf("%s: row title = %q, want %q", name, got, want)
		}
		if row, _ := m.listRow(0, m.rowCols(80)); strings.Contains(ansi.Strip(row[0]), set.subtask) {
			t.Errorf("%s: top-level row title = %q", name, ansi.Strip(row[0]))
		}
	}
}

func TestLongSubtaskTitleKeepsMarker(t *testing.T) {
	m, _ := editModel(t)
	sub := asana.Task{GID: "2", Name: strings.Repeat("long ", 30), Parent: &asana.Ref{GID: "1", Name: "Fix"}}
	m.visible = []asana.Task{sub}
	m.measureColumns()
	row, tail := m.listRow(0, m.rowCols(60))
	got := ansi.Strip(m.renderRowLine(row[0], "", tail, 60, false))
	if !strings.HasPrefix(got, m.sym.open+"  "+m.sym.subtask+" long") || strings.Contains(got, "part of") {
		t.Fatalf("row = %q", got)
	}
}

func TestSubtaskMarkerKeepsTitleRoom(t *testing.T) {
	m, _ := editModel(t)
	m.visible = []asana.Task{{GID: "2", Name: strings.Repeat("x", 50)}}
	m.deps.Config.List.Fields = []string{"tags"}
	m.cols, m.badgeW, m.titleW = []int{10}, 0, 50
	// Exactly wide enough for a top-level title beside the column.
	width := minTitleW + ansi.StringWidth(m.sym.open) + 2 + 1 + 10
	if m.rowCols(width)[0] == 0 {
		t.Fatal("column hidden without subtasks")
	}
	m.visible[0].Parent = &asana.Ref{GID: "1", Name: "Fix"}
	if m.rowCols(width)[0] != 0 {
		t.Fatal("column kept although the marker takes title room")
	}
}

func TestSubtaskParentStandsOut(t *testing.T) {
	m, _ := editModel(t)
	sub := asana.Task{GID: "2", Name: "Patch", Parent: &asana.Ref{GID: "1", Name: "Fix"}}
	m.visible = []asana.Task{sub}
	row, _ := m.listRow(0, make([]int, len(m.listColumns())))
	if want := subtaskStyle.Italic(true).Render("Fix"); !strings.HasSuffix(row[0], want) {
		t.Fatalf("open row = %q, want suffix %q", row[0], want)
	}
	// A faded No due date title keeps its parent's color.
	m.groupBy, m.groups = "due", []string{"No due date"}
	if !m.distant(0) {
		t.Fatal("row is not distant")
	}
	row, _ = m.listRow(0, make([]int, len(m.listColumns())))
	if want := subtaskStyle.Italic(true).Render("Fix"); !strings.HasSuffix(row[0], want) {
		t.Fatalf("distant row = %q, want suffix %q", row[0], want)
	}
	m.visible[0].Completed = true
	row, _ = m.listRow(0, make([]int, len(m.listColumns())))
	if want := dimStyle.Italic(true).Render("Fix"); !strings.HasSuffix(row[0], want) {
		t.Fatalf("completed row = %q, want suffix %q", row[0], want)
	}
}
