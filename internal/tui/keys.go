package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/sadmachine/asanamate/internal/config"
	"github.com/sadmachine/asanamate/internal/keymap"
	"github.com/sadmachine/asanamate/internal/ticket"
)

// binding is one [keys.main] binding: its catalog entry, its resolved keys,
// and its handler. splitOnly bindings need the reading pane; listOnly ones
// need the list, so the ticket-only reader lacks them.
type binding struct {
	keymap.Binding
	keys      []string
	splitOnly bool
	listOnly  bool
	run       func(m *Model, msg tea.KeyPressMsg) tea.Cmd
}

// handler runs a [keys.main] binding.
type handler struct {
	splitOnly bool
	listOnly  bool
	run       func(m *Model, msg tea.KeyPressMsg) tea.Cmd
}

// helpGroups are the key help's columns, in order.
var helpGroups = []string{"Move", "Ticket", "View"}

// keyBindings lists [keys.main] in key help order with their keys. New
// stores the result in Model.bindings, since keys only change at startup.
// Modals, the filter, and the Places panel handle their own scopes first.
func keyBindings() []binding {
	h := handlers()
	var out []binding
	for _, s := range keymap.Catalog() {
		if s.Name != "main" {
			continue
		}
		for _, b := range s.Bindings {
			out = append(out, binding{Binding: b, keys: keys.Keys("main", b.Name), splitOnly: h[b.Name].splitOnly, listOnly: h[b.Name].listOnly, run: h[b.Name].run})
		}
	}
	return out
}

// handlers runs each [keys.main] binding by name. A function, not a
// variable, because the handlers reach code that reads them.
func handlers() map[string]handler {
	// scroll moves the reader a line, whichever key the binding uses.
	scroll := func(m *Model, dir int) {
		if dir < 0 {
			m.reader.ScrollUp(1)
		} else {
			m.reader.ScrollDown(1)
		}
	}
	// Arrow keys scroll the reader when it has focus.
	move := func(dir int) func(*Model, tea.KeyPressMsg) tea.Cmd {
		return func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			if m.focusReader {
				scroll(m, dir)
				return nil
			}
			m.step(dir)
			return m.selectionChanged()
		}
	}
	cardMove := func(dir int) func(*Model, tea.KeyPressMsg) tea.Cmd {
		return func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			if m.focusReader {
				if m.readerView != config.ViewMarkdown {
					m.stepCardTarget(dir)
					return nil
				}
				scroll(m, dir)
				return nil
			}
			m.step(dir)
			return m.selectionChanged()
		}
	}
	// Home and end jump the reader too, when it has focus.
	jump := func(top bool, to func(m *Model) int) func(*Model, tea.KeyPressMsg) tea.Cmd {
		return func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			if m.focusReader {
				m.jumpReader(top)
				return nil
			}
			m.moveTo(to(m))
			return m.selectionChanged()
		}
	}
	do := func(fn func(m *Model)) func(*Model, tea.KeyPressMsg) tea.Cmd {
		return func(m *Model, _ tea.KeyPressMsg) tea.Cmd { fn(m); return nil }
	}
	menu := func(open func(m *Model) func()) func(*Model, tea.KeyPressMsg) tea.Cmd {
		return func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			return m.requestMenu(func() tea.Cmd { open(m)(); return nil })
		}
	}
	// page moves the list by a share of the pane height, or scrolls the
	// reader by it when the reader has focus: div 1 is a page, 2 half one.
	page := func(div int, up bool) func(*Model, tea.KeyPressMsg) tea.Cmd {
		return func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			n := max(m.listHeight()/div, 1)
			if m.focusReader {
				n = max(m.paneHeight()/div, 1)
			}
			if m.focusReader {
				if up {
					m.reader.ScrollUp(n)
				} else {
					m.reader.ScrollDown(n)
				}
				return nil
			}
			if up {
				n = -n
			}
			m.step(n)
			return m.selectionChanged()
		}
	}
	edit := func(op editOp) func(*Model, tea.KeyPressMsg) tea.Cmd {
		return func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			return m.requestMenu(func() tea.Cmd { return m.openEdit(op) })
		}
	}
	return map[string]handler{
		"down":           {run: cardMove(1)},
		"up":             {run: cardMove(-1)},
		"scroll_down":    {run: move(1)},
		"scroll_up":      {run: move(-1)},
		"top":            {run: jump(true, func(m *Model) int { return 0 })},
		"bottom":         {run: jump(false, func(m *Model) int { return len(m.visible) - 1 })},
		"half_page_down": {run: page(2, false)},
		"half_page_up":   {run: page(2, true)},
		"page_down":      {run: page(1, false)},
		"page_up":        {run: page(1, true)},
		"focus_views":    {listOnly: true, run: do((*Model).focusViews)},
		"focus_list":     {listOnly: true, run: do((*Model).focusList)},
		"focus_reader":   {splitOnly: true, run: do((*Model).focusReaderPane)},
		"focus_feed":     {listOnly: true, run: do((*Model).focusFeedPanel)},
		"toggle_feed":    {listOnly: true, run: do((*Model).toggleFeed)},
		"next_pane":      {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.cyclePane(false) }},
		"prev_pane":      {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.cyclePane(true) }},
		"open":           {splitOnly: true, run: (*Model).open},
		"jump":           {splitOnly: true, run: menu(func(m *Model) func() { return m.openJumpMenu })},
		"filter": {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			m.filtering, m.filterBefore = true, m.filterInput.Value()
			m.reader.SetHeight(m.readerHeight())
			return m.filterInput.Focus()
		}},
		"search": {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.openTicketSearch() }},
		"projects": {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			return m.requestProjects(func() tea.Cmd { m.openProjectPicker(); return nil })
		}},
		"now":           {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.toggleNow() }},
		"activity":      {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.openActivity() }},
		"history":       {splitOnly: true, listOnly: true, run: do((*Model).openHistory)},
		"next_new":      {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.nextNew() }},
		"action":        {run: menu(func(m *Model) func() { return m.openActionMenu })},
		"palette":       {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.openPalette() }},
		"repeat_action": {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.requestMenu(m.repeatAction) }},
		"pin":           {listOnly: true, run: (*Model).togglePin},
		"edit":          {run: menu(func(m *Model) func() { return m.openEditMenu })},
		"comment": {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			return m.requestMenu(func() tea.Cmd { return m.openField(commentKey) })
		}},
		"due":          {run: edit(editDue)},
		"move_section": {run: edit(editSection)},
		"assign":       {run: edit(editAssignee)},
		"complete": {run: func(m *Model, msg tea.KeyPressMsg) tea.Cmd {
			if cmd, ok := m.completeTarget(); ok {
				return cmd
			}
			return edit(editComplete)(m, msg)
		}},
		"log_time":    {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.requestMenu(m.openTime) }},
		"attachments": {run: menu(func(m *Model) func() { return m.openAttachments })},
		"links":       {run: menu(func(m *Model) func() { return m.openContentLinks })},
		"open_browser": {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			if t, ok := m.selected(); ok {
				return openURL(t.PermalinkURL)
			}
			return nil
		}},
		"agents": {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.requestMenu(m.openAgents) }},
		"yank": {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			if m.focusNav {
				m.openYankMenu()
				return nil
			}
			return m.requestMenu(func() tea.Cmd { m.openYankMenu(); return nil })
		}},
		"copy_selection": {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.copySelection().copy(m) }},
		"copy_link": {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			if t, ok := m.selected(); ok {
				if t.PermalinkURL == "" {
					m.setStatus(statusWarning, "ticket has no link")
					return nil
				}
				m.setStatus(statusInfo, "link sent to clipboard")
				return tea.SetClipboard(t.PermalinkURL)
			}
			return nil
		}},
		"copy_comment": {splitOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			if !m.focusReader || m.readerView == config.ViewMarkdown {
				return nil
			}
			if t, ok := m.selectedDetail(); ok {
				if c := m.selectedComment(t); c != nil {
					m.setStatus(statusInfo, "comment sent to clipboard")
					return tea.SetClipboard(ticket.HTMLToMarkdown(c.HTMLText))
				}
			}
			return nil
		}},
		"create":         {listOnly: true, run: do((*Model).openCreate)},
		"create_subtask": {listOnly: true, run: do((*Model).openCreateSubtask)},
		"reload": {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd {
			// Asking for news means what the reader shows has been read.
			if m.readerOn() {
				m.passSinceCutoff()
			}
			return tea.Batch(m.refreshWithImages(), m.refreshFeed())
		}},
		"clear_since":      {splitOnly: true, run: do((*Model).clearSince)},
		"reader_view":      {splitOnly: true, run: do(func(m *Model) { m.toggleReaderView(); m.saveSetting("reader.view", m.readerView) })},
		"toggle_reader":    {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.toggleReader() }},
		"toggle_sidebar":   {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.toggleSidebar() }},
		"saved_views":      {listOnly: true, run: do((*Model).openSavedViews)},
		"save_view":        {listOnly: true, run: do((*Model).openSaveView)},
		"next_saved_view":  {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.cycleSavedView(1) }},
		"prev_saved_view":  {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.cycleSavedView(-1) }},
		"refresh_interval": {run: do((*Model).openRefreshInterval)},
		"repos":            {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.requestProjects(m.openLinks) }},
		"action_builder":   {run: do((*Model).openActionBuilder)},
		"settings":         {run: do(func(m *Model) { m.openSettings(0) })},
		"tools":            {run: do((*Model).openTools)},
		"group_by":         {listOnly: true, run: do((*Model).openGroupPicker)},
		"sort_by":          {listOnly: true, run: do((*Model).openSortPicker)},
		"fit_list":         {listOnly: true, run: do((*Model).fitList)},
		"toggle_fold":      {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.toggleFold() }},
		"fold_others":      {listOnly: true, run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { return m.foldOthers() }},
		"help":             {run: do(func(m *Model) { m.help = true })},
		"quit":             {run: func(m *Model, _ tea.KeyPressMsg) tea.Cmd { m.closeActivity(); return tea.Quit }},
	}
}

// open focuses the reader from the list. In the reader, it edits the
// targeted row, shows the targeted comment in full or opens its menu, switches
// the comment tabs, shows the empty fields, older comments, or agents on
// other branches, opens the agents modal from the Agents section, or opens a
// pull request in the browser.
func (m *Model) open(tea.KeyPressMsg) tea.Cmd {
	if !m.focusReader {
		if m.onFoldedHeader() {
			return m.toggleFold()
		}
		m.focusReaderPane()
		return nil
	}
	if t, ok := m.selectedDetail(); ok && m.readerView != config.ViewMarkdown {
		if m.clipped[m.fieldKey] {
			m.openComment(m.fieldKey)
			return nil
		}
		if c := m.selectedComment(t); c != nil && c.GID != "" {
			m.openCommentMenu(t.GID, *c)
			return nil
		}
	}
	switch {
	case m.fieldKey == tabsKey:
		m.switchTab()
	case m.fieldKey == allCommentsKey:
		m.showAllComments()
	case m.fieldKey == emptyFieldsKey:
		m.showEmptyFields()
	case m.fieldKey == otherAgentsKey:
		m.showOtherAgents()
	case m.fieldKey == agentsKey:
		return m.openAgents()
	case strings.HasPrefix(m.fieldKey, prKeyPrefix):
		return openURL(strings.TrimPrefix(m.fieldKey, prKeyPrefix))
	case isLinkKey(m.fieldKey):
		return m.openLinked()
	case m.fieldKey != "" && m.editableTarget():
		return m.openField(m.fieldKey)
	}
	return nil
}

// readsInPlace reports whether open, in the reader, only shows more of the
// ticket, such as a whole comment or another tab, rather than acting on it.
func (m *Model) readsInPlace() bool {
	switch m.fieldKey {
	case tabsKey, allCommentsKey, emptyFieldsKey, otherAgentsKey:
		return true
	}
	return m.readerView != config.ViewMarkdown && m.clipped[m.fieldKey]
}

// available reports whether a key runs b in the current layout.
func (m *Model) available(b binding) bool {
	return len(b.keys) > 0 && m.runnable(b)
}

// runnable reports whether b runs in the current layout, bound to a key or
// not, such as from the command palette.
func (m *Model) runnable(b binding) bool {
	switch {
	case b.listOnly && m.ticketOnly():
		return false
	case b.Name == "focus_views":
		return m.showNav()
	case b.Name == "next_pane" || b.Name == "prev_pane":
		return m.readerOn() || m.showNav()
	}
	return (!b.splitOnly || m.readerOn()) && (b.Name != "log_time" || m.deps.Config.TimeTrackingEnabled())
}

// bindingFor returns the binding k runs in the current layout.
func (m *Model) bindingFor(k string) (binding, bool) {
	return m.bindingNamed(keys.Name("main", k))
}

// bindingNamed returns the binding called name, if it runs in the current
// layout.
func (m *Model) bindingNamed(name string) (binding, bool) {
	for _, b := range m.bindings {
		if b.Name == name && m.available(b) {
			return b, true
		}
	}
	return binding{}, false
}

// keyCodes are the key codes of the key names keymap accepts, besides the
// function keys.
var keyCodes = map[string]rune{
	"enter": tea.KeyEnter, "tab": tea.KeyTab, "backspace": tea.KeyBackspace, "esc": tea.KeyEscape,
	"space": tea.KeySpace, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	"home": tea.KeyHome, "end": tea.KeyEnd, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown,
	"insert": tea.KeyInsert, "delete": tea.KeyDelete, "begin": tea.KeyBegin, "menu": tea.KeyMenu,
}

// keyMods are the key modifiers keymap accepts.
var keyMods = map[string]tea.KeyMod{
	"ctrl": tea.ModCtrl, "alt": tea.ModAlt, "shift": tea.ModShift,
	"meta": tea.ModMeta, "hyper": tea.ModHyper, "super": tea.ModSuper,
}

// keyPress is the key press Bubble Tea reports as the normalized key k, so
// the mouse can run what a key runs.
func keyPress(k string) tea.KeyPressMsg {
	var msg tea.KeyPressMsg
	base := k
	if i := strings.LastIndex(k[:len(k)-1], "+"); i >= 0 {
		base = k[i+1:]
		for _, mod := range strings.Split(k[:i], "+") {
			msg.Mod |= keyMods[mod]
		}
	}
	var f int
	switch code, named := keyCodes[base]; {
	case named:
		msg.Code = code
		if base == "space" && msg.Mod == 0 {
			msg.Text = " "
		}
	case len(base) > 1 && base[0] == 'f':
		fmt.Sscanf(base, "f%d", &f)
		msg.Code = tea.KeyF1 + rune(f-1)
	default:
		msg.Code, _ = utf8.DecodeRuneInString(base)
		if msg.Mod == 0 {
			msg.Text = base
		}
	}
	return msg
}

// keyHints are the statusline hints for the named bindings, in that order.
func (m *Model) keyHints(names ...string) [][2]string {
	all := m.bindings
	var hints [][2]string
	for _, name := range names {
		i := slices.IndexFunc(all, func(b binding) bool { return b.Name == name })
		if i >= 0 && m.available(all[i]) {
			hints = append(hints, [2]string{keymap.Label(all[i].keys[0]), cmp.Or(all[i].Hint, all[i].Desc)})
		}
	}
	return hints
}

// scrollReader passes a key to the reading pane's viewport.
func (m *Model) scrollReader(msg tea.KeyPressMsg) tea.Cmd {
	var cmd tea.Cmd
	m.reader, cmd = m.reader.Update(msg)
	return cmd
}

// focusList gives the list focus.
func (m *Model) focusList() {
	m.focusNav, m.focusFeed = false, false
	if m.focusReader {
		m.focusReader = false
		m.fieldKey = ""
		m.layout()
		m.renderDetail(true)
	}
}

// focusViews gives the Places panel focus, when it shows.
func (m *Model) focusViews() {
	if m.showNav() {
		m.focusList()
		m.focusNavPanel()
	}
}

// focusReaderPane gives the reader focus, on its first editable row, and
// counts the selected ticket as viewed.
func (m *Model) focusReaderPane() {
	m.focusNav, m.focusFeed = false, false
	if !m.focusReader {
		m.focusReader = true
		m.layout()
		if !m.stepField(1) {
			m.renderDetail(true)
		}
		m.recordViewed()
	}
}

// toggleReader shows or hides the reader for this session. Hiding it moves
// focus to the list; showing it draws the selected ticket.
func (m *Model) toggleReader() tea.Cmd {
	m.readerHidden = !m.readerHidden
	if m.readerHidden && m.focusReader {
		m.focusList()
	}
	m.layout()
	if m.readerHidden {
		return nil
	}
	m.renderDetail(false)
	return nil
}

// toggleSidebar shows or hides the Places panel independently of the reader.
func (m *Model) toggleSidebar() tea.Cmd {
	m.navHidden = !m.navHidden
	m.layout()
	m.renderDetail(false)
	if m.showNav() {
		return m.refreshProjects()
	}
	return nil
}

// cyclePane moves focus to the next pane: the Places panel when it shows, the
// list, then the reader; back goes the other way.
func (m *Model) cyclePane(back bool) tea.Cmd {
	panes := []func(){m.focusList}
	if m.readerOn() {
		panes = append(panes, m.focusReaderPane)
	}
	if m.showNav() {
		panes = append([]func(){m.focusViews}, panes...)
	}
	i := 0
	if m.showNav() {
		i = 1
	}
	switch {
	case m.focusNav:
		i = 0
	case m.focusReader:
		i = len(panes) - 1
	}
	dir := 1
	if back {
		dir = -1
	}
	panes[(i+dir+len(panes))%len(panes)]()
	return nil
}

// readerViews are the reader's views in the order toggleReaderView steps
// through them.
var readerViews = []string{config.ViewCards, config.ViewStreamlined, config.ViewMarkdown}

// toggleReaderView switches the reader to its next view, wrapping.
func (m *Model) toggleReaderView() {
	i := slices.Index(readerViews, m.readerView)
	m.readerView = readerViews[(i+1)%len(readerViews)]
	m.fieldKey = ""
	m.renderDetail(false)
}

// requestProjects runs open, first loading the projects when none are known.
// Cached projects open at once while a fresh list loads.
func (m *Model) requestProjects(open func() tea.Cmd) tea.Cmd {
	refresh := m.refreshProjects()
	if m.projects != nil {
		return tea.Batch(open(), refresh)
	}
	m.afterProjects = open
	return m.wait("Loading projects…", refresh)
}

// refreshProjects loads the projects from Asana once per session.
func (m *Model) refreshProjects() tea.Cmd {
	if m.projectsLoaded || m.loadingProjects || m.deps.Client == nil {
		return nil
	}
	m.loadingProjects = true
	return loadProjects(m.deps.Client, m.deps.Config.Workspace)
}
