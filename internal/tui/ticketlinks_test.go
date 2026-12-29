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

// subtaskModel lists one subtask, named name, of "Checkout redesign".
func subtaskModel(t *testing.T, name string) *Model {
	t.Helper()
	m, _ := editModel(t)
	m.visible = []asana.Task{{GID: "2", Name: name, Parent: &asana.Ref{GID: "1", Name: "Checkout redesign"}}}
	m.measureColumns()
	return m
}

func TestListRowMarksSubtask(t *testing.T) {
	for name, set := range symbolSets {
		m := subtaskModel(t, "Patch")
		m.sym = set
		row, _ := m.listRow(0, nil)
		got := ansi.Strip(m.renderRowLine(row[0], "", m.rowParent(0), " tail", 60, false))
		if !strings.HasPrefix(got, set.open+"  "+set.subtask+"  Patch  ") || !strings.HasSuffix(got, "  "+set.parent+" Checkout redesign  tail") || ansi.StringWidth(got) != 60 {
			t.Errorf("%s: row = %q", name, got)
		}
		m.visible[0].Parent = nil
		if row, _ := m.listRow(0, nil); ansi.Strip(row[0]) != set.open+"  Patch" || m.rowParent(0) != "" {
			t.Errorf("%s: top-level row = %q, parent %q", name, ansi.Strip(row[0]), m.rowParent(0))
		}
	}
}

func TestRowParentTakesOnlySpareRoom(t *testing.T) {
	for _, tt := range []struct {
		title  int // title width in a 60-column row
		parent string
	}{{20, "↑ Checkout redesign"}, {38, "↑ Checkout re…"}, {42, "↑ Checkou…"}, {43, ""}, {100, ""}} {
		title := strings.Repeat("x", tt.title)
		m := subtaskModel(t, title)
		m.sym = unicodeSymbols
		row, _ := m.listRow(0, nil)
		for _, selected := range []bool{false, true} {
			for _, style := range []string{config.StyleBar, config.StyleMarker} {
				m.selectionStyle = style
				got := strings.TrimRight(ansi.Strip(m.renderRowLine(row[0], "", m.rowParent(0), "", 60, selected)), " ")
				if !strings.HasPrefix(got, "□  ⊂  xxx") || !strings.HasSuffix(got, tt.parent) || tt.parent == "" && strings.Contains(got, "↑") || ansi.StringWidth(got) > 60 {
					t.Errorf("title %d, %s, selected %v: row = %q, want parent %q", tt.title, style, selected, got, tt.parent)
				}
				if tt.parent != "" && ansi.StringWidth(got) != 60 {
					t.Errorf("title %d, %s, selected %v: parent is not right-aligned in %q", tt.title, style, selected, got)
				}
			}
		}
	}
}

func TestRowParentSharesRowWithBadges(t *testing.T) {
	m := subtaskModel(t, "Patch")
	row, _ := m.listRow(0, nil)
	for _, selected := range []bool{false, true} {
		got := ansi.Strip(m.renderRowLine(row[0], newPill(selected), m.rowParent(0), "tail", 60, selected))
		if !strings.Contains(got, "Patch  NEW  ") || !strings.HasSuffix(got, " Checkout redesign tail") || ansi.StringWidth(got) != 60 {
			t.Errorf("selected %v: row = %q", selected, got)
		}
	}
}

func TestFitListHoldsParent(t *testing.T) {
	m := subtaskModel(t, strings.Repeat("x", 60))
	m.fitList()
	with := m.listW
	parent := ansi.StringWidth(m.rowParent(0))
	m.visible[0].Parent = nil
	m.fitList()
	if marker := ansi.StringWidth(m.sym.subtask) + 2; with-m.listW != marker+2+parent {
		t.Fatalf("list width grew by %d, want %d", with-m.listW, marker+2+parent)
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
	m := subtaskModel(t, "Patch")
	want := subtaskStyle.Italic(true).Render("Checkout redesign")
	if got := m.rowParent(0); !strings.HasSuffix(got, want) {
		t.Fatalf("open parent = %q, want suffix %q", got, want)
	}
	// A faded No due date title keeps its parent's color.
	m.groupBy, m.groups = "due", []string{dueNone}
	if got := m.rowParent(0); !m.distant(0) || !strings.HasSuffix(got, want) {
		t.Fatalf("distant parent = %q, want suffix %q", got, want)
	}
	m.visible[0].Completed = true
	want = dimStyle.Italic(true).Render("Checkout redesign")
	if got := m.rowParent(0); !strings.HasSuffix(got, want) {
		t.Fatalf("completed parent = %q, want suffix %q", got, want)
	}
}
