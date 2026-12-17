package tui

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sadmachine/asanamate/internal/asana"
	"github.com/sadmachine/asanamate/internal/config"
	"github.com/sadmachine/asanamate/internal/ticket"
)

var ctrlS = tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}

func TestTextEditCancelUnchangedAndInvalid(t *testing.T) {
	for _, shortcut := range []string{"t", "n"} {
		m, writes := editModel(t)
		press(m, "e", shortcut)
		send(m, ctrlS)
		if m.input != nil || len(*writes) != 0 {
			t.Fatalf("unchanged %s wrote or left input open: %v", shortcut, *writes)
		}
		press(m, "e", shortcut)
		m.input.area.SetValue("Changed")
		press(m, "esc")
		if m.input != nil || len(*writes) != 0 {
			t.Fatalf("cancelled %s wrote or left input open: %v", shortcut, *writes)
		}
	}
	for _, value := range []string{"", "two\nlines"} {
		m, writes := editModel(t)
		press(m, "e", "t")
		m.input.area.SetValue(value)
		send(m, ctrlS)
		if m.input == nil || m.input.err == "" || len(*writes) != 0 {
			t.Fatalf("invalid title closed input or wrote: %v", *writes)
		}
	}
}

func TestDescriptionEditKeepsLongText(t *testing.T) {
	m, writes := editModel(t)
	text := strings.Repeat("line\n", 200)
	tk := m.details["1"]
	tk.HTMLNotes = "<body>" + text + "</body>"
	m.details["1"] = tk
	press(m, "e", "n")
	if m.input == nil || m.input.area.Value() != tk.DescriptionMarkdown() || strings.Count(m.input.area.Value(), "line") != 200 {
		t.Fatal("description was truncated")
	}
	send(m, ctrlS)
	if len(*writes) != 0 {
		t.Fatal("unchanged rich text was rewritten")
	}
}

// editModel is a model on one ticket of yours, backed by a fake Asana that
// records every write as "METHOD path body".
func editModel(t *testing.T) (*Model, *[]string) {
	t.Helper()
	var writes []string
	dueOn, startOn := json.RawMessage("null"), json.RawMessage("null")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/users/me":
			io.WriteString(w, `{"data":{"gid":"u1"}}`)
		case r.URL.Path == "/stories/9" && r.Method == http.MethodGet:
			io.WriteString(w, `{"data":{"gid":"9","type":"comment","is_editable":true,"target":{"gid":"1"}}}`)
		case r.URL.Path == "/projects":
			io.WriteString(w, `{"data":[{"gid":"p1","name":"Web","members":[{"gid":"u1"}]},{"gid":"p2","name":"API","members":[{"gid":"u2"}]}]}`)
		case r.URL.Path == "/workspaces/w/users":
			io.WriteString(w, `{"data":[{"gid":"u2","name":"zed"},{"gid":"u1","name":"Amy"}]}`)
		case r.URL.Path == "/tasks/1" && r.Method == http.MethodGet:
			io.WriteString(w, `{"data":{"gid":"1","name":"Fix","due_on":`+string(dueOn)+`,"start_on":`+string(startOn)+`,
				"assignee_section":{"gid":"m1","name":"Inbox"},
				"memberships":[{"project":{"gid":"p1","name":"Web"}}],
				"custom_fields":[
					{"gid":"f1","name":"Branch","resource_subtype":"text"},
					{"gid":"f2","name":"Due","resource_subtype":"date"},
					{"gid":"f3","name":"Scope","resource_subtype":"multi_enum","enum_options":[{"gid":"o1","name":"FE"},{"gid":"o2","name":"BE"}]},
					{"gid":"f4","name":"Reviewers","resource_subtype":"people"}]}}`)
		case r.URL.Path == "/users/me/user_task_list":
			io.WriteString(w, `{"data":{"gid":"mt"}}`)
		case r.URL.Path == "/projects/mt/sections":
			io.WriteString(w, `{"data":[{"gid":"m1","name":"Inbox"},{"gid":"m2","name":"Later"}]}`)
		case r.URL.Path == "/projects/p1/sections":
			io.WriteString(w, `{"data":[{"gid":"s1","name":"Todo"},{"gid":"s2","name":"Done"}]}`)
		case r.Method != http.MethodGet:
			b, _ := io.ReadAll(r.Body)
			writes = append(writes, r.Method+" "+r.URL.Path+" "+string(b))
			if r.Method == http.MethodPut && r.URL.Path == "/tasks/1" {
				var body struct {
					Data map[string]json.RawMessage `json:"data"`
				}
				if err := json.Unmarshal(b, &body); err != nil {
					t.Error(err)
				}
				if date, ok := body.Data["due_on"]; ok {
					dueOn = date
				}
				if date, ok := body.Data["start_on"]; ok {
					startOn = date
				}
			}
			io.WriteString(w, `{"data":{"gid":"9","name":"New"}}`)
		case r.URL.Path == "/tasks/9":
			io.WriteString(w, `{"data":{"gid":"9","name":"New"}}`)
		default:
			io.WriteString(w, `{"data":[]}`)
		}
	}))
	t.Cleanup(srv.Close)
	m, _ := testModel(t, config.Config{Workspace: "w"})
	m.deps.Client = asana.New("tok")
	m.deps.Client.BaseURL = srv.URL
	branch := "old"
	tk := ticket.Ticket{Task: asana.Task{
		GID: "1", Name: "Fix",
		Assignee:        &asana.Ref{GID: "u1", Name: "Amy"},
		AssigneeSection: &asana.Ref{GID: "m1", Name: "Inbox"},
		Memberships:     []asana.Membership{{Project: asana.Ref{GID: "p1", Name: "Web"}, Section: &asana.Ref{GID: "s1", Name: "Todo"}}},
		CustomFields: []asana.CustomField{
			{GID: "f1", Name: "Branch", ResourceSubtype: "text", DisplayValue: &branch},
			{GID: "f2", Name: "Due", ResourceSubtype: "date"},
			{GID: "f3", Name: "Scope", ResourceSubtype: "multi_enum",
				EnumOptions:     []asana.EnumOption{{GID: "o1", Name: "FE"}, {GID: "o2", Name: "BE"}},
				MultiEnumValues: []asana.EnumOption{{GID: "o1", Name: "FE"}}},
			{GID: "f4", Name: "Reviewers", ResourceSubtype: "people"},
			{GID: "f5", Name: "Formula", ResourceSubtype: "formula"},
		},
	}}
	m.tasks, m.visible, m.loading = []asana.Task{tk.Task}, []asana.Task{tk.Task}, false
	m.details["1"] = tk
	return m, &writes
}

// send delivers msg and then the messages its commands produce, stopping at
// the list reload a finished write starts and its loading spinner.
func send(m *Model, msg tea.Msg) {
	_, cmd := m.Update(msg)
	drain(m, cmd)
}

func drain(m *Model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil, tasksMsg, spinnerTickMsg, toastTickMsg:
	case tea.BatchMsg:
		for _, c := range msg {
			drain(m, c)
		}
	default:
		send(m, msg)
	}
}

// sameWrite reports whether a recorded request, "METHOD /path body", is want:
// the same method and path, and a body with the same JSON value however it
// is encoded.
func sameWrite(got, want string) bool {
	gotLine, gotBody, _ := strings.Cut(strings.TrimSpace(got), " {")
	wantLine, wantBody, _ := strings.Cut(want, " {")
	var g, w any
	if json.Unmarshal([]byte("{"+gotBody), &g) != nil || json.Unmarshal([]byte("{"+wantBody), &w) != nil {
		return strings.TrimSpace(got) == want
	}
	return gotLine == wantLine && reflect.DeepEqual(g, w)
}

func press(m *Model, keys ...string) {
	for _, k := range keys {
		send(m, key(k))
	}
}

func TestEditPickerBackspace(t *testing.T) {
	m, writes := editModel(t)
	back := tea.KeyPressMsg{Code: tea.KeyBackspace}
	backHint := func() bool { return strings.Contains(ansi.Strip(m.View().Content), "backspace back") }
	send(m, tea.WindowSizeMsg{Width: 160, Height: 40})
	press(m, "e")
	menu := m.modal
	if backHint() {
		t.Fatal("edit menu has nothing to go back to")
	}
	press(m, "s", "down")
	projects := m.modal
	if !backHint() {
		t.Fatal("project picker should show the back hint")
	}
	press(m, "enter")
	sections := m.modal
	press(m, "/", "a")
	if backHint() {
		t.Fatal("backspace edits search, so the back hint should hide")
	}
	send(m, back)
	if m.modal != sections || !sections.searching || sections.input.Value() != "" {
		t.Fatal("backspace should edit search")
	}
	press(m, "esc")
	send(m, back)
	if m.modal != projects || projects.cursor != 1 {
		t.Fatal("expected previous project selection")
	}
	send(m, back)
	send(m, back)
	if m.modal != menu || len(*writes) != 0 {
		t.Fatal("backspace should stop at edit menu without writing")
	}
}

func TestEditWrites(t *testing.T) {
	cases := []struct {
		name string
		do   func(m *Model)
		want string
	}{
		{"title", func(m *Model) {
			press(m, "e", "t")
			if m.input == nil || m.input.area.Value() != "Fix" || !m.input.oneLine {
				t.Fatal("title editor did not prefill the title")
			}
			m.input.area.SetValue("New title")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"name":"New title"}}`},
		{"description", func(m *Model) {
			tk := m.details["1"]
			tk.HTMLNotes = "<body><strong>Before</strong></body>"
			m.details["1"] = tk
			press(m, "e", "n")
			if m.input == nil || m.input.area.Value() != "**Before**" {
				t.Fatal("description editor did not prefill Markdown")
			}
			m.input.area.SetValue("**After**")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"html_notes":"<body><strong>After</strong></body>"}}`},
		{"clear description", func(m *Model) {
			tk := m.details["1"]
			tk.HTMLNotes = "<body>Before</body>"
			m.details["1"] = tk
			press(m, "e", "n")
			m.input.area.SetValue("")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"html_notes":"<body></body>"}}`},
		{"comment", func(m *Model) {
			press(m, "e", "c")
			m.input.area.SetValue(" hello ")
			send(m, ctrlS)
		}, `POST /tasks/1/stories {"data":{"text":"hello"}}`},
		{"project section", func(m *Model) {
			m.viewProject = &asana.Ref{GID: "p1"}
			press(m, "e", "s", "enter", "down", "enter")
		}, `POST /sections/s2/addTask {"data":{"task":"1"}}`},
		{"my tasks section", func(m *Model) {
			press(m, "e", "s", "enter", "down", "enter")
		}, `PUT /tasks/1 {"data":{"assignee_section":"m2"}}`},
		{"add to project", func(m *Model) {
			press(m, "e", "p", "enter")
		}, `POST /tasks/1/addProject {"data":{"project":"p2"}}`},
		{"remove from project", func(m *Model) {
			press(m, "e", "r", "enter")
		}, `POST /tasks/1/removeProject {"data":{"project":"p1"}}`},
		{"text field", func(m *Model) {
			press(m, "e", "f", "enter")
			if got := m.input.area.Value(); got != "old" {
				t.Errorf("prefill = %q", got)
			}
			m.input.area.SetValue("feat/x")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"custom_fields":{"f1":"feat/x"}}}`},
		{"date field", func(m *Model) {
			press(m, "e", "f", "down", "enter")
			m.input.area.SetValue("2026-10-01")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"custom_fields":{"f2":{"date":"2026-10-01"}}}}`},
		{"due date", func(m *Model) {
			press(m, "e", "d")
			m.input.area.SetValue("2026-10-01")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"due_on":"2026-10-01"}}`},
		{"clear due date", func(m *Model) {
			date := "2026-09-30"
			tk := m.details["1"]
			tk.DueOn = &date
			m.details["1"] = tk
			press(m, "e", "d")
			if got := m.input.area.Value(); got != date {
				t.Errorf("prefill = %q", got)
			}
			m.input.area.SetValue("")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"due_on":null}}`},
		{"multi-select field", func(m *Model) {
			press(m, "e", "f", "down", "down", "enter", "down", "space", "enter")
		}, `PUT /tasks/1 {"data":{"custom_fields":{"f3":["o1","o2"]}}}`},
		{"people field", func(m *Model) {
			press(m, "e", "f", "down", "down", "down", "enter", "down", "space", "enter")
		}, `PUT /tasks/1 {"data":{"custom_fields":{"f4":["u2"]}}}`},
		{"assign", func(m *Model) {
			press(m, "e", "a", "down", "down", "enter")
		}, `PUT /tasks/1 {"data":{"assignee":"u2"}}`},
		{"unassign", func(m *Model) {
			press(m, "e", "a", "enter")
		}, `PUT /tasks/1 {"data":{"assignee":null}}`},
		{"due date key", func(m *Model) {
			press(m, "d")
			m.input.area.SetValue("2026-10-01")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"due_on":"2026-10-01"}}`},
		{"move key", func(m *Model) {
			press(m, "m", "enter", "down", "enter")
		}, `PUT /tasks/1 {"data":{"assignee_section":"m2"}}`},
		{"assign key", func(m *Model) {
			press(m, "@", "down", "down", "enter")
		}, `PUT /tasks/1 {"data":{"assignee":"u2"}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, writes := editModel(t)
			tc.do(m)
			if len(*writes) != 1 || !sameWrite((*writes)[0], tc.want) {
				t.Fatalf("writes = %q, want %q (status %q)", *writes, tc.want, m.status)
			}
			if !strings.HasSuffix(m.status, ": done") {
				t.Errorf("status = %q", m.status)
			}
		})
	}
}

func TestCompleteKeyKeepsTicketInViewing(t *testing.T) {
	m, writes := editModel(t)
	m.filterInput.SetValue("is:open")
	m.applyFilter()
	press(m, "x")
	if want := `PUT /tasks/1 {"data":{"completed":true}}`; len(*writes) != 1 || !sameWrite((*writes)[0], want) {
		t.Fatalf("writes = %q, want %q (status %q)", *writes, want, m.status)
	}
	if m.status != "Completed Fix" {
		t.Errorf("status = %q", m.status)
	}
	done := m.tasks[0]
	done.Completed = true
	m.Update(tasksMsg{seq: m.taskSeq, tasks: []asana.Task{done}})
	if got, _ := m.selected(); got.GID != "1" || !got.Completed || !m.viewingRow {
		t.Fatalf("selected = %+v, viewingRow = %v; want the completed ticket kept in Viewing", got, m.viewingRow)
	}
}

func TestCompleteTogglesByState(t *testing.T) {
	for _, done := range []bool{false, true} {
		m, writes := editModel(t)
		tk := m.details["1"]
		tk.Completed = done
		m.details["1"] = tk
		press(m, "e")
		label, want := "Complete", `PUT /tasks/1 {"data":{"completed":true}}`
		if done {
			label, want = "Reopen", `PUT /tasks/1 {"data":{"completed":false}}`
		}
		if !slices.ContainsFunc(m.modal.items, func(it pickItem) bool { return it.Label == label && it.Key == "x" }) {
			t.Fatalf("completed = %v: edit menu = %+v, want %q on x", done, m.modal.items, label)
		}
		press(m, "x")
		if len(*writes) != 1 || !sameWrite((*writes)[0], want) {
			t.Fatalf("completed = %v: writes = %q, want %q", done, *writes, want)
		}
	}
}

func TestAddProjectExcludesExistingMemberships(t *testing.T) {
	m, _ := editModel(t)
	press(m, "e", "p")
	if m.modal == nil || len(m.modal.items) != 1 || m.modal.items[0].Value.(asana.Ref).GID != "p2" {
		t.Fatalf("add project choices = %v", m.modal)
	}
	if len(m.projects) != 1 || m.projects[0].GID != "p1" || len(m.deps.State.Projects) != 1 || m.deps.State.Projects[0].GID != "p1" {
		t.Fatalf("non-member project leaked into navigation/cache: %+v, %+v", m.projects, m.deps.State.Projects)
	}
}

func TestAddProjectWaitsForAccessibleProjectsDespiteNavigationCache(t *testing.T) {
	m, _ := editModel(t)
	m.projects = []asana.Project{{GID: "p1", Name: "Web"}}
	press(m, "e", "p")
	if m.modal == nil || len(m.modal.items) != 1 || m.modal.items[0].Value.(asana.Ref).GID != "p2" {
		t.Fatalf("cached navigation hid accessible project: %v (status %q)", m.modal, m.status)
	}
	press(m, "esc", "e", "p")
	if m.modal == nil || len(m.modal.items) != 1 || m.loadingProjects {
		t.Fatal("accessible projects should be reused within the session")
	}
}

func TestEditRejectsBadDates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		keys  []string
		value string
	}{
		{"date field", []string{"e", "f", "down", "enter"}, "nonsense"},
		{"due date word", []string{"e", "d"}, "nonsense"},
		{"due date impossible", []string{"e", "d"}, "2026-02-30"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, writes := editModel(t)
			press(m, tc.keys...)
			m.input.area.SetValue(tc.value)
			send(m, ctrlS)
			if len(*writes) != 0 || !strings.Contains(m.status, tc.value) {
				t.Fatalf("writes = %q, status = %q", *writes, m.status)
			}
		})
	}
}

func TestEditCancelWritesNothing(t *testing.T) {
	m, writes := editModel(t)
	press(m, "e", "c")
	send(m, key("esc"))
	if len(*writes) != 0 || m.edit != nil || m.input != nil {
		t.Fatalf("writes = %q, edit = %v, input = %v", *writes, m.edit, m.input)
	}
}

func TestEditSkipsUnsupportedFields(t *testing.T) {
	m, _ := editModel(t)
	press(m, "e", "f")
	for _, it := range m.modal.items {
		if it.Label == "Formula" {
			t.Fatal("formula fields are read-only")
		}
	}
}

func TestTabCyclesPanes(t *testing.T) {
	m, _ := editModel(t)
	press(m, "tab")
	if !m.focusReader || m.fieldKey != titleKey {
		t.Fatalf("tab from list: focusReader = %v, fieldKey = %q", m.focusReader, m.fieldKey)
	}
	press(m, "j", "tab")
	if m.focusReader || m.fieldKey != "" {
		t.Fatalf("tab from reader: focusReader = %v, fieldKey = %q", m.focusReader, m.fieldKey)
	}
	press(m, "shift+tab")
	if !m.focusReader {
		t.Fatal("shift+tab from list should focus the reader")
	}
	m.Update(tea.WindowSizeMsg{Width: wideWidth, Height: 20})
	press(m, "tab")
	if !m.focusNav || m.focusReader {
		t.Fatalf("tab from reader on a wide screen: focusNav = %v, focusReader = %v", m.focusNav, m.focusReader)
	}
	press(m, "shift+tab")
	if !m.focusReader || m.focusNav {
		t.Fatalf("shift+tab from views: focusNav = %v, focusReader = %v", m.focusNav, m.focusReader)
	}
}

// cardLines renders the cards at width and checks each field target's
// recorded line holds that field's row.
func cardLines(t *testing.T, m *Model, tk ticket.Ticket, width int) []string {
	t.Helper()
	lines := strings.Split(ansi.Strip(m.renderCards(tk, width)), "\n")
	labels := map[string]string{titleKey: "Fix", "assignee": "Assignee", "project:p1": "Project", addProjectKey: "+ Add project", "my_tasks": "My Tasks", "field:f1": "Branch", commentKey: "Add comment"}
	for _, key := range m.fieldTargets(tk) {
		if l := lines[m.fieldLines[key]]; !strings.Contains(l, labels[key]) {
			t.Errorf("%s line %d = %q", key, m.fieldLines[key], l)
		}
	}
	return lines
}

func TestFieldLinesMatchRows(t *testing.T) {
	m, _ := editModel(t)
	tk := m.details["1"]
	cardLines(t, m, tk, 60)
	m.fieldKey = commentKey
	selected := strings.Split(ansi.Strip(m.renderCards(tk, 60)), "\n")
	line := m.fieldLines[commentKey]
	if !strings.Contains(selected[line-1], "Comments 0") || !strings.Contains(selected[line], "+ Add comment") {
		t.Fatalf("heading = %q, add row = %q", selected[line-1], selected[line])
	}
}

func TestWideCardsPutSubtasksBesideDetails(t *testing.T) {
	m, _ := editModel(t)
	tk := m.details["1"]
	tk.Subtasks = []asana.Task{{Name: "Repro", Completed: true}, {Name: "Patch"}}
	lines := cardLines(t, m, tk, 120)
	edge := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Details") })
	if edge < 0 || !strings.Contains(lines[edge], "Subtasks ▰▰▱▱▱ 1/2") || !strings.Contains(lines[edge+1], "✓ Repro") {
		t.Fatalf("subtasks not beside details:\n%s", strings.Join(lines, "\n"))
	}
	if !slices.Contains(m.cardTargets, "section:subtasks") || !strings.Contains(lines[m.fieldLines["section:subtasks"]], "Subtasks") {
		t.Fatal("side-by-side subtasks heading is not selectable")
	}
}

// The hooks time_tracking.prompt_after = ["assign", "complete"] became.
var (
	assignLogTime   = config.Hook{On: config.HookAssign, When: "-assignee:@me -assignee:none", Run: config.HookLogTime}
	completeLogTime = config.Hook{On: config.HookComplete, Run: config.HookLogTime}
)

func TestLogTimeHooksAfterHandoff(t *testing.T) {
	for _, tc := range []struct {
		name  string
		hooks []config.Hook
		keys  []string
		want  bool
	}{
		{"assign to someone else", []config.Hook{assignLogTime}, []string{"@", "j", "j", "enter"}, true},
		{"assign to yourself", []config.Hook{assignLogTime}, []string{"@", "j", "enter"}, false},
		{"unassign", []config.Hook{assignLogTime}, []string{"@", "enter"}, false},
		{"complete", []config.Hook{completeLogTime}, []string{"x"}, true},
		{"assign without the hook", []config.Hook{completeLogTime}, []string{"@", "j", "j", "enter"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, writes := editModel(t)
			m.deps.Config.ConfirmWrites = false
			m.deps.Config.TimeTracking = config.TimeTracking{ID: "hrvst", Command: "printf '%s' '" + timeFormJSON + "'"}
			m.deps.Config.Hooks = tc.hooks
			tk := m.details["1"]
			tk.PermalinkURL = "https://app.asana.com/0/p1/1"
			m.details["1"] = tk
			press(m, tc.keys...)
			if len(*writes) != 1 {
				t.Fatalf("writes = %q", *writes)
			}
			if got := m.form != nil && strings.HasPrefix(m.form.title, "Log time"); got != tc.want {
				t.Fatalf("log time form open = %v, want %v (status %q)", got, tc.want, m.status)
			}
		})
	}
}

func TestDetailsCardLeavesOutNoise(t *testing.T) {
	m, _ := editModel(t)
	tk := m.details["1"]
	tk.PermalinkURL = "https://app.asana.com/0/p1/1"
	tk.Memberships[0].Project.Name = strings.Repeat("Long project name ", 5)
	m.fieldLines = map[string]int{}
	body := ansi.Strip(m.detailsBody(tk, 56, 0))
	if strings.Contains(body, "URL") || strings.Contains(body, "Status") {
		t.Fatalf("open ticket shows URL or Status:\n%s", body)
	}
	row := slices.IndexFunc(strings.Split(body, "\n"), func(l string) bool { return strings.Contains(l, "Project") })
	if lines := strings.Split(body, "\n"); row < 0 || !strings.Contains(lines[row], "… / Todo") {
		t.Fatalf("project row must cut the name and keep the section on one line:\n%s", body)
	}
	tk.Completed = true
	if body := ansi.Strip(m.detailsBody(tk, 56, 0)); !strings.Contains(body, "Status") {
		t.Fatalf("complete ticket hides Status:\n%s", body)
	}
	cardLines(t, m, tk, 60)
}

func TestAttachmentsListNamesOnly(t *testing.T) {
	m, _ := editModel(t)
	tk := m.details["1"]
	tk.Attachments = []asana.Attachment{{GID: "a", Name: "setup.pdf", Host: "asana", PermanentURL: "https://app.asana.com/app/asana/-/get_asset?asset_id=a"}}
	body := ansi.Strip(m.renderCards(tk, 60))
	if !strings.Contains(body, "1. setup.pdf") || strings.Contains(body, "get_asset") {
		t.Fatalf("attachments must list names without URLs:\n%s", body)
	}
}

func TestInlineAddProjectRow(t *testing.T) {
	for _, tc := range []struct {
		count   int
		myTasks bool
	}{{0, false}, {0, true}, {1, true}, {2, true}} {
		count := tc.count
		for _, width := range []int{60, 120} {
			m, _ := editModel(t)
			tk := m.details["1"]
			if !tc.myTasks {
				tk.AssigneeSection = nil
			}
			tk.Memberships = nil
			for i := 0; i < count; i++ {
				tk.Memberships = append(tk.Memberships, asana.Membership{Project: asana.Ref{GID: []string{"p1", "p2"}[i], Name: "Web"}})
			}
			tk.Subtasks = []asana.Task{{Name: "Patch"}}
			m.details["1"] = tk
			m.fieldKey = addProjectKey
			lines := strings.Split(ansi.Strip(m.renderCards(tk, width)), "\n")
			line, ok := m.fieldLines[addProjectKey]
			if !ok || !strings.Contains(lines[line], "+ Add project") {
				t.Fatalf("%d projects, width %d: add row missing", count, width)
			}
			if count > 0 {
				last := ticket.ProjectKey(tk.Memberships[count-1].Project.GID)
				if line != m.fieldLines[last]+1 {
					t.Fatalf("add row at %d, last project at %d", line, m.fieldLines[last])
				}
				if strings.Index(lines[line], "+ Add project") != strings.Index(lines[m.fieldLines[last]], "Web") {
					t.Fatalf("add row must align with project name: %q", lines[line])
				}
			}
			if (tc.myTasks && line <= m.fieldLines[ticket.KeyMyTasks]) || !m.editableTarget() {
				t.Fatal("add row must be editable and follow My Tasks")
			}
			keys := m.fieldTargets(tk)
			index := slices.Index(keys, addProjectKey)
			if index < 0 || slices.Index(m.cardTargets, addProjectKey) != index {
				t.Fatal("add row missing from navigation order")
			}
			m.openField(addProjectKey)
			if m.edit == nil || m.afterProjects == nil {
				t.Fatal("add row must load projects before opening picker")
			}
		}
	}
}

func TestReaderFieldEdits(t *testing.T) {
	cases := []struct {
		name string
		do   func(m *Model)
		want string
	}{
		{"title", func(m *Model) {
			press(m, "2", "enter")
			if got := m.input.area.Value(); got != "Fix" {
				t.Errorf("prefill = %q", got)
			}
			m.input.area.SetValue("New title")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"name":"New title"}}`},
		{"assign", func(m *Model) {
			press(m, "2", "j", "enter", "down", "down", "enter")
		}, `PUT /tasks/1 {"data":{"assignee":"u2"}}`},
		{"project section", func(m *Model) {
			press(m, "2", "j", "j", "j", "enter", "down", "enter")
		}, `POST /sections/s2/addTask {"data":{"task":"1"}}`},
		{"due date", func(m *Model) {
			date := "2026-09-30"
			tk := m.details["1"]
			tk.DueOn = &date
			m.details["1"] = tk
			press(m, "2", "j", "j", "j", "enter")
			if got := m.input.area.Value(); got != date {
				t.Errorf("prefill = %q", got)
			}
			m.input.area.SetValue("2026-10-01")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"due_on":"2026-10-01"}}`},
		{"my tasks section", func(m *Model) {
			press(m, "2", "j", "j", "enter", "down", "enter")
		}, `PUT /tasks/1 {"data":{"assignee_section":"m2"}}`},
		{"text field", func(m *Model) {
			press(m, "2", "j", "j", "j", "j", "j", "enter")
			if got := m.input.area.Value(); got != "old" {
				t.Errorf("prefill = %q", got)
			}
			m.input.area.SetValue("feat/x")
			send(m, ctrlS)
		}, `PUT /tasks/1 {"data":{"custom_fields":{"f1":"feat/x"}}}`},
		{"add project", func(m *Model) {
			press(m, "2", "j", "j", "j", "j", "enter")
			if m.modal == nil || len(m.modal.items) != 1 || m.modal.items[0].Value.(asana.Ref).GID != "p2" {
				t.Fatalf("add project choices = %v", m.modal)
			}
			press(m, "enter")
		}, `POST /tasks/1/addProject {"data":{"project":"p2"}}`},
		{"comment", func(m *Model) {
			press(m, "2", "G", "enter")
			m.input.area.SetValue("hello")
			send(m, ctrlS)
		}, `POST /tasks/1/stories {"data":{"text":"hello"}}`},
		{"comment key", func(m *Model) {
			press(m, "2", "c")
			m.input.area.SetValue("hello")
			send(m, ctrlS)
		}, `POST /tasks/1/stories {"data":{"text":"hello"}}`},
	}
	// Both card views share their targets, so the same keys make the same
	// edits.
	for _, view := range []string{config.ViewCards, config.ViewStreamlined} {
		for _, tc := range cases {
			t.Run(view+"/"+tc.name, func(t *testing.T) {
				m, writes := editModel(t)
				m.readerView = view
				tc.do(m)
				if len(*writes) != 1 || !sameWrite((*writes)[0], tc.want) {
					t.Fatalf("writes = %q, want %q (status %q)", *writes, tc.want, m.status)
				}
			})
		}
	}
}

func TestReaderOffersStartDateOnTaskWithDeadline(t *testing.T) {
	for _, view := range []string{config.ViewCards, config.ViewStreamlined} {
		t.Run(view, func(t *testing.T) {
			m, _ := editModel(t)
			m.readerView = view
			tk := m.details["1"]
			tk.DueOn = new("2026-10-01")
			m.details["1"] = tk
			press(m, "2", "j", "j")
			lines := cardLines(t, m, tk, 80)
			if m.fieldKey != ticket.KeyStart || !strings.Contains(lines[m.fieldLines[ticket.KeyStart]], "Set date…") {
				t.Fatalf("start date row is missing or unreachable: %s", strings.Join(lines, "\n"))
			}
			press(m, "enter")
			if m.input == nil || m.input.title != "Start date" || m.input.area.Value() != "" {
				t.Fatalf("empty start date did not open for editing: %+v", m.input)
			}
		})
	}
}

func TestUnchangedDueDatePreservesTimedDeadline(t *testing.T) {
	m, writes := editModel(t)
	tk := m.details["1"]
	tk.DueAt = new("2026-09-30T12:00:00Z")
	m.details["1"] = tk
	m.now = func() time.Time { return testToday.UTC() }
	press(m, "e", "d")
	if m.input == nil || m.input.area.Value() != "2026-09-30" {
		t.Fatal("due date editor did not prefill the timed deadline's date")
	}
	send(m, ctrlS)
	if len(*writes) != 0 || m.input != nil {
		t.Fatalf("unchanged deadline wrote or left editor open: %v", *writes)
	}
}

func TestStreamlinedFieldLinesMatchChips(t *testing.T) {
	m, _ := editModel(t)
	m.readerView = config.ViewStreamlined
	tk := m.details["1"]
	for _, width := range []int{120, 50} {
		lines := cardLines(t, m, tk, width)
		if text := strings.Join(lines, "\n"); strings.Contains(text, "Details") || !strings.Contains(text, "Fields") {
			t.Fatalf("streamlined view at %d must put fields in chips, not a Details card:\n%s", width, text)
		}
		if line := lines[m.fieldLines[emptyFieldsKey]]; !strings.HasPrefix(line, "+ Show ") {
			t.Fatalf("empty fields row = %q, want a row of its own", line)
		}
	}
	m.fieldKey = emptyFieldsKey
	m.showEmptyFields()
	lines := cardLines(t, m, tk, 120)
	if line := lines[m.fieldLines[ticket.FieldKey("f2")]]; !strings.Contains(line, "Due —") {
		t.Fatalf("shown empty field line = %q", line)
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m.jumpTo(tk, detailsKey)
	if m.fieldKey != "assignee" || m.flashLines[0] != m.fieldLines["assignee"] || m.flashLines[1] < m.fieldLines[ticket.FieldKey("f2")] {
		t.Fatalf("jump to details: target %q, flash %v, want the chips from line %d", m.fieldKey, m.flashLines, m.fieldLines["assignee"])
	}
}

func TestStreamlinedBuiltInFieldsStackWhileSelected(t *testing.T) {
	m, _ := editModel(t)
	m.readerView = config.ViewStreamlined
	tk := m.details["1"]
	lines := cardLines(t, m, tk, 120)
	if m.fieldLines["assignee"] != m.fieldLines["project:p1"] || !strings.Contains(lines[m.fieldLines["assignee"]], " · ") {
		t.Fatalf("unselected built-in fields should share a dotted row:\n%s", strings.Join(lines, "\n"))
	}
	m.focusReader, m.fieldKey = true, "assignee"
	lines = cardLines(t, m, tk, 120)
	assignee, project := lines[m.fieldLines["assignee"]], lines[m.fieldLines["project:p1"]]
	if m.fieldLines["project:p1"] <= m.fieldLines["assignee"] || strings.Contains(assignee, " · ") {
		t.Fatalf("selected built-in fields should stack one to a row:\n%s", strings.Join(lines, "\n"))
	}
	if a, p := strings.Index(assignee, "Amy"), strings.Index(project, "Web"); a < 0 || a != p {
		t.Fatalf("stacked values should align: assignee %q, project %q", assignee, project)
	}
	plain := m.sym
	m.sym = nerdSymbols
	lines = cardLines(t, m, tk, 120)
	if project := lines[m.fieldLines["project:p1"]]; !strings.HasPrefix(project, m.sym.icon(iconProject)+" Project ") {
		t.Fatalf("stacked project row = %q, want its icon, two spaces, then its label", project)
	}
	m.sym, m.focusReader = plain, false
	cardLines(t, m, tk, 120)
	if m.fieldLines["project:p1"] != m.fieldLines["assignee"] {
		t.Fatal("built-in fields should return to one row when the reader loses focus")
	}
}

func TestStreamlinedCustomFieldsStackWhileSelected(t *testing.T) {
	m, _ := editModel(t)
	m.readerView = config.ViewStreamlined
	tk := m.details["1"]
	for i, v := range map[int]string{0: "feat/x", 2: "FE"} {
		tk.CustomFields[i].DisplayValue = &v
	}
	f1, f2, f3 := ticket.FieldKey("f1"), ticket.FieldKey("f2"), ticket.FieldKey("f3")
	m.focusReader, m.fieldKey = true, emptyFieldsKey
	lines := cardLines(t, m, tk, 120)
	if m.fieldLines[f1] != m.fieldLines[f3] {
		t.Fatalf("custom fields should share a row while the hidden ones' row is selected:\n%s", strings.Join(lines, "\n"))
	}
	m.fieldKey = f1
	lines = cardLines(t, m, tk, 120)
	branch, scope := lines[m.fieldLines[f1]], lines[m.fieldLines[f3]]
	if m.fieldLines[f3] <= m.fieldLines[f1] || strings.Contains(branch, " · ") {
		t.Fatalf("selected custom fields should stack one to a row:\n%s", strings.Join(lines, "\n"))
	}
	if b, s := strings.Index(branch, "feat/x"), strings.Index(scope, "FE"); b < 0 || b != s {
		t.Fatalf("stacked values should align: branch %q, scope %q", branch, scope)
	}
	if _, ok := m.fieldLines[f2]; ok {
		t.Fatal("hidden custom fields should stay hidden")
	}
	m.showEmpty, m.fieldKey = true, f2
	lines = cardLines(t, m, tk, 120)
	branch, due := lines[m.fieldLines[f1]], lines[m.fieldLines[f2]]
	if m.fieldLines[f2] == m.fieldLines[f1] || m.fieldLines[f2] == m.fieldLines[f3] || strings.Index(due, "—") != strings.Index(branch, "feat/x") {
		t.Fatalf("shown empty fields should stack with the others:\n%s", strings.Join(lines, "\n"))
	}
}

func TestEscLeavesFields(t *testing.T) {
	m, _ := editModel(t)
	press(m, "2", "esc")
	if m.focusReader || m.fieldKey != "" {
		t.Fatalf("focusReader = %v, fieldKey = %q", m.focusReader, m.fieldKey)
	}
}

func TestTabTogglesInMarkdownView(t *testing.T) {
	m, _ := editModel(t)
	m.readerView = config.ViewMarkdown
	press(m, "tab")
	if !m.focusReader || m.fieldKey != "" {
		t.Fatalf("focusReader = %v, fieldKey = %q", m.focusReader, m.fieldKey)
	}
	press(m, "tab")
	if m.focusReader {
		t.Fatal("tab should return focus to the list")
	}
}

func TestEditBranchSavesAndClearsOverride(t *testing.T) {
	m, writes := editModel(t)
	press(m, "e", "b")
	if m.input == nil || m.input.area.Value() != "" {
		t.Fatalf("input = %v", m.input)
	}
	m.input.area.SetValue("feature/x")
	send(m, ctrlS)
	if got := m.deps.State.TaskBranches["1"]; got != "feature/x" || m.input != nil || m.edit != nil {
		t.Fatalf("saved = %q, input = %v, edit = %v", got, m.input, m.edit)
	}
	if line := ansi.Strip(m.branchLine(m.tasks[0], 200)); !strings.Contains(line, "feature/x") {
		t.Fatalf("branch line = %q", line)
	}

	press(m, "e", "b")
	if m.input.area.Value() != "feature/x" {
		t.Fatalf("prefill = %q", m.input.area.Value())
	}
	m.input.area.SetValue("")
	send(m, ctrlS)
	if _, ok := m.deps.State.TaskBranches["1"]; ok || m.status != "branch cleared" {
		t.Fatalf("branches = %v, status = %q", m.deps.State.TaskBranches, m.status)
	}
	if len(*writes) != 0 {
		t.Fatalf("writes = %q", *writes)
	}
}
