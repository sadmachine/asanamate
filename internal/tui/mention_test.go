package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/sadmachine/asanamate/internal/asana"
)

// typeComment types s into the open composer. Its cursor stops blinking first,
// as send would otherwise run the blink's endless ticks.
func typeComment(m *Model, s string) {
	area := &m.composer.box.area
	styles := area.Styles()
	styles.Cursor.Blink = false
	area.SetStyles(styles)
	for _, r := range s {
		send(m, key(string(r)))
	}
}

func names(users []asana.Ref) []string {
	out := make([]string, len(users))
	for i, u := range users {
		out[i] = u.Name
	}
	return out
}

func TestMatchPeopleRanksNameStartsFirst(t *testing.T) {
	users := []asana.Ref{
		{GID: "1", Name: "Vince Adams"}, {GID: "2", Name: "Ann Vega"}, {GID: "3", Name: "victor Bell"},
		{GID: "4", Name: "Bob Avery"}, {GID: "x", Name: "Val Invalid"}, {GID: "5", Name: "  "},
	}
	if got, want := names(matchPeople(users, "v")), []string{"victor Bell", "Vince Adams", "Ann Vega"}; !slices.Equal(got, want) {
		t.Fatalf("matches = %v, want %v", got, want)
	}
	if got := names(matchPeople(users, "ann v")); !slices.Equal(got, []string{"Ann Vega"}) {
		t.Fatalf("full-name matches = %v", got)
	}
	many := make([]asana.Ref, 8)
	for i := range many {
		many[i] = asana.Ref{GID: string(rune('1' + i)), Name: "Al " + string(rune('h'-i))}
	}
	if got := names(matchPeople(many, "al")); !slices.Equal(got, []string{"Al a", "Al b", "Al c", "Al d", "Al e"}) {
		t.Fatalf("top matches = %v", got)
	}
}

func TestMentionTextLinksNamesOthersShare(t *testing.T) {
	users := []asana.Ref{{GID: "1", Name: "Ann"}, {GID: "2", Name: "Ann Vega"}, {GID: "3", Name: "Annabel"}, {GID: "4", Name: "Bo [x]"}, {GID: "5", Name: "bo [x]"}}
	for _, c := range []struct {
		user asana.Ref
		want string
	}{
		{users[0], "[@Ann](asana:1)"}, // Ann Vega extends it
		{users[1], "@Ann Vega"},
		{users[2], "@Annabel"},
		{users[3], `[@Bo \[x\]](asana:4)`},
	} {
		if got := mentionText(c.user, users); got != c.want {
			t.Errorf("mentionText(%s) = %q, want %q", c.user.Name, got, c.want)
		}
	}
}

func mentionModel(t *testing.T) *Model {
	t.Helper()
	m, _ := editModel(t)
	m.width, m.height = 140, 40
	m.layout()
	m.users = []asana.Ref{{GID: "11", Name: "Vince Adams"}, {GID: "12", Name: "Ann Vega"}, {GID: "13", Name: "Bob"}}
	press(m, "c")
	if m.composer == nil {
		t.Fatal("comment composer did not open")
	}
	return m
}

func TestCommentMentionMenuInsertsChoice(t *testing.T) {
	m := mentionModel(t)
	typeComment(m, "hi @")
	if strings.Contains(ansi.Strip(m.View().Content), "Vince Adams") {
		t.Fatal("suggestions showed before a letter")
	}
	typeComment(m, "v")
	view := ansi.Strip(m.View().Content)
	if !strings.Contains(view, "Vince Adams") || !strings.Contains(view, "Ann Vega") || strings.Contains(view, "Bob") {
		t.Fatalf("suggestions missing or unfiltered:\n%s", view)
	}
	press(m, "down", "tab")
	if got := m.composer.box.area.Value(); got != "hi @Ann Vega " || m.composer.footer != -1 {
		t.Fatalf("value = %q, footer = %d", got, m.composer.footer)
	}
	typeComment(m, "and @bo")
	press(m, "enter")
	if got := m.composer.box.area.Value(); got != "hi @Ann Vega and @Bob " {
		t.Fatalf("enter did not insert the mention: %q", got)
	}
	typeComment(m, "@zz")
	press(m, "tab")
	if m.composer.footer != 0 {
		t.Fatal("tab without suggestions must still reach the task controls")
	}
}

func TestCommentMentionMenuEscClosesUntilNextAt(t *testing.T) {
	m := mentionModel(t)
	typeComment(m, "@b")
	press(m, "esc")
	if m.composer == nil || len(m.composer.box.mentionMatches()) != 0 {
		t.Fatal("esc must close the suggestions and keep the comment")
	}
	typeComment(m, "o")
	if len(m.composer.box.mentionMatches()) != 0 {
		t.Fatal("suggestions reopened for the closed @")
	}
	typeComment(m, " @b")
	if got := names(m.composer.box.mentionMatches()); !slices.Equal(got, []string{"Bob"}) {
		t.Fatalf("new @ matches = %v", got)
	}
}

func TestCommentLoadsPeopleQuietlyOnOpen(t *testing.T) {
	m, _ := editModel(t)
	press(m, "c")
	if len(m.users) != 2 || m.loadingPeople || m.modal != nil || m.composer == nil {
		t.Fatalf("users = %v, modal = %v: opening must load people without the people picker", m.users, m.modal)
	}
	m.users = nil // as after a failed load
	typeComment(m, "me@x ")
	if m.users != nil {
		t.Fatal("an @ inside a word loaded people")
	}
	typeComment(m, "@")
	if len(m.users) != 2 || m.modal != nil {
		t.Fatalf("users = %v, modal = %v: an @ must retry the load quietly", m.users, m.modal)
	}
}
