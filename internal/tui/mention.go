package tui

import (
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/sadmachine/asanamate/internal/asana"
	"github.com/sadmachine/asanamate/internal/ticket"
)

const (
	mentionLimit    = 5  // most suggestions shown at once
	mentionMaxQuery = 50 // farthest an @ may sit before the cursor, in runes
	mentionMaxWidth = 32 // widest suggestion name, in cells
)

// mentionMenu suggests people while the text before an input box's cursor
// is an @ followed by part of a name. Choosing one replaces that text with a
// mention the comment writer turns into an Asana mention.
type mentionMenu struct {
	people   func() []asana.Ref // the workspace users, or nil until loaded
	load     func() tea.Cmd     // loads them in the background, unless loaded or loading
	selected int
	query    string
	closedAt [2]int // the row and column of an @ whose menu esc closed
}

// mentionToken finds the @ the cursor is typing after: one at the start of a
// word on the cursor's line, at most mentionMaxQuery runes back. query is the
// text between them, at the row and rune column of the @.
func (b *inputBox) mentionToken() (query string, at [2]int, ok bool) {
	row := b.area.Line()
	lines := strings.Split(b.area.Value(), "\n")
	if row >= len(lines) {
		return "", at, false
	}
	line := []rune(lines[row])
	col := min(b.area.Column(), len(line))
	for i := col - 1; i >= max(col-1-mentionMaxQuery, 0); i-- {
		if line[i] != '@' {
			continue
		}
		if i > 0 && mentionWordRune(line[i-1]) {
			return "", at, false
		}
		query = string(line[i+1 : col])
		if strings.HasPrefix(query, " ") {
			return "", at, false
		}
		return query, [2]int{row, i}, true
	}
	return "", at, false
}

// mentionWordRune matches the comment writer, which ignores an @ inside a word.
func mentionWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' }

// mentionMatches are the suggestions for the typed name, empty while the
// menu is closed or the text lacks focus: names that start with it, then
// names with a later word that does, each group sorted by name.
func (b *inputBox) mentionMatches() []asana.Ref {
	menu := b.mentions
	if menu == nil || !b.area.Focused() {
		return nil
	}
	query, at, ok := b.mentionToken()
	if !ok || query == "" || at == menu.closedAt {
		return nil
	}
	return matchPeople(menu.people(), query)
}

func matchPeople(users []asana.Ref, query string) []asana.Ref {
	q := strings.ToLower(query)
	type match struct {
		user asana.Ref
		name string
		rank int
	}
	var found []match
	for _, u := range users {
		name := strings.ToLower(strings.TrimSpace(u.Name))
		if name == "" || !asana.ValidGID(u.GID) {
			continue
		}
		rank := 0
		if !strings.HasPrefix(name, q) {
			if !strings.Contains(name, " "+q) {
				continue
			}
			rank = 1
		}
		found = append(found, match{u, name, rank})
	}
	slices.SortStableFunc(found, func(a, b match) int {
		if a.rank != b.rank {
			return a.rank - b.rank
		}
		return strings.Compare(a.name, b.name)
	})
	people := make([]asana.Ref, 0, min(len(found), mentionLimit))
	for _, f := range found[:min(len(found), mentionLimit)] {
		people = append(people, f.user)
	}
	return people
}

// mentionKey handles key while the menu shows suggestions, reporting whether
// it did. Other keys reach the text.
func (b *inputBox) mentionKey(key tea.KeyPressMsg) bool {
	matches := b.mentionMatches()
	if len(matches) == 0 {
		return false
	}
	menu := b.mentions
	menu.selected = min(menu.selected, len(matches)-1)
	switch {
	case key.String() == "tab" || bound("picker", key, true) == "choose":
		b.insertMention(matches[menu.selected])
	case bound("picker", key, true) == "down":
		menu.selected = (menu.selected + 1) % len(matches)
	case bound("picker", key, true) == "up":
		menu.selected = (menu.selected + len(matches) - 1) % len(matches)
	case bound("input", key, true) == "cancel":
		_, menu.closedAt, _ = b.mentionToken()
	default:
		return false
	}
	return true
}

// insertMention replaces the @ and typed name with user's mention.
func (b *inputBox) insertMention(user asana.Ref) {
	query, _, _ := b.mentionToken()
	for range len([]rune(query)) + 1 {
		b.area, _ = b.area.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	}
	b.area.InsertString(mentionText(user, b.mentions.people()) + " ")
}

// mentionText is "@Full Name", which the comment writer matches by name. A
// name it cannot match to user alone, because another user shares it or
// extends it by whole words, becomes a link to user's gid instead.
func mentionText(user asana.Ref, users []asana.Ref) string {
	name := strings.TrimSpace(user.Name)
	lower := strings.ToLower(name)
	for _, u := range users {
		other := strings.ToLower(strings.TrimSpace(u.Name))
		rest, extends := strings.CutPrefix(other, lower)
		if u.GID != user.GID && extends && (rest == "" || !mentionWordRune([]rune(rest)[0])) {
			label := strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`).Replace(name)
			return "[@" + label + "](asana:" + user.GID + ")"
		}
	}
	return "@" + name
}

// refreshMention starts a new suggestion list at the first suggestion. An @
// before people load, as after a failed load, starts loading them.
func (b *inputBox) refreshMention() tea.Cmd {
	menu := b.mentions
	if menu == nil {
		return nil
	}
	query, at, ok := b.mentionToken()
	if query != menu.query {
		menu.query, menu.selected = query, 0
	}
	if at != menu.closedAt {
		menu.closedAt = [2]int{-1, -1}
	}
	if !ok || menu.people() != nil {
		return nil
	}
	return menu.load()
}

// overlayMentions draws the suggestions over view, the box's body, below the
// typed name or above it when they do not fit below.
func (b *inputBox) overlayMentions(view string, look modalLook) string {
	matches := b.mentionMatches()
	area := b.area
	area.SetVirtualCursor(false)
	cursor := area.Cursor()
	if len(matches) == 0 || cursor == nil {
		return view
	}
	selected := min(b.mentions.selected, len(matches)-1)
	lines := make([]string, len(matches))
	for i, u := range matches {
		name := ansi.Truncate(ticket.OneLine(u.Name), mentionMaxWidth, "…")
		if i == selected {
			lines[i] = look.accent.Render("▌ ") + look.accent.Bold(true).Render(name)
		} else {
			lines[i] = "  " + name
		}
	}
	menu := lipgloss.NewStyle().Border(look.sym.border).BorderForeground(borderColor).Padding(0, 1).
		Render(strings.Join(lines, "\n"))
	w, h := lipgloss.Width(view), lipgloss.Height(view)
	mw, mh := lipgloss.Width(menu), lipgloss.Height(menu)
	query, _, _ := b.mentionToken()
	x := min(cursor.X-ansi.StringWidth("@"+query), w-mw)
	y := cursor.Y + 1
	if y+mh > h && cursor.Y-mh >= 0 {
		y = cursor.Y - mh
	}
	canvas := lipgloss.NewCanvas(w, h).Compose(lipgloss.NewCompositor(
		lipgloss.NewLayer(view), lipgloss.NewLayer(menu).X(max(x, 0)).Y(y).Z(1),
	))
	return canvas.Render()
}
