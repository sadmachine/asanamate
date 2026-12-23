// Package tui is the asanamate terminal interface.
package tui

import (
	"cmp"
	"image/color"
	"maps"
	"math/rand/v2"
	"os/exec"
	"slices"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/sadmachine/asanamate/internal/agents"
	"github.com/sadmachine/asanamate/internal/asana"
	"github.com/sadmachine/asanamate/internal/config"
	"github.com/sadmachine/asanamate/internal/conversations"
	"github.com/sadmachine/asanamate/internal/filter"
	"github.com/sadmachine/asanamate/internal/keymap"
	"github.com/sadmachine/asanamate/internal/kitty"
	"github.com/sadmachine/asanamate/internal/state"
	"github.com/sadmachine/asanamate/internal/ticket"
	"github.com/sadmachine/asanamate/internal/whatsnew"
)

const narrowWidth = 100

// maxColW caps a list field column's width; longer values are cut.
const maxColW = 24

// minPaneW is the narrowest a fitted list or its reader gets.
const minPaneW = 30

// minTitleW is the title room a list row keeps before its field columns hide.
const minTitleW = 30

// The reader aims for readerIdealW columns in the default split. A fitted
// list grows into the reader down to readerMinW, then truncates its titles.
const (
	readerIdealW = 120
	readerMinW   = 80
)

// readerFocusTitleW is the title room the fitted list keeps while the reader
// has focus, when layout.focus.resize gives the reader the rest.
const readerFocusTitleW = 40

// panelFrame is the cells a panel's border takes across and down.
const panelFrame = 2

// listGutter is the blank columns kept right of the list's rows; group
// headers and separators still run the full width.
const listGutter = 1

// Deps are the services the TUI uses.
type Deps struct {
	Version    string // core release for documentation links and update checks; empty means development
	Config     config.Config
	ConfigPath string // configuration path; empty uses config.Path
	State      *state.State
	Client     *asana.Client
	StateDir   string
	// CacheDir holds the Activity cache; empty keeps it in memory.
	CacheDir string
	Images   bool
	InTmux   bool
	// Symbols is the resolved symbol set: unicode, nerd, or ascii.
	Symbols string
	// ReducedMotion shows static symbols instead of the working spinner.
	ReducedMotion bool
	// NoPreview starts with the reading pane hidden, overriding layout.reader.
	NoPreview bool
	// WhatsNew holds the release highlights built into the binary.
	WhatsNew []whatsnew.Section
	// ExitOnAction runs background actions as exit actions, so asanamate
	// quits first. It suits popups, which close when asanamate exits.
	ExitOnAction bool
	// LightBackground reports the terminal's own background, read before the
	// theme replaces it. It picks theme.auto.light for the auto theme; false
	// picks theme.auto.dark.
	LightBackground bool
	// Ticket opens only this ticket's reader, full screen, with no list or
	// Places panel.
	Ticket string
	// OpenComment focuses the composer when Ticket first loads.
	OpenComment bool
}

// Model is the Bubble Tea model for asanamate.
type Model struct {
	deps          Deps
	width, height int

	listState
	readerState

	viewProject     *asana.Ref
	activity        *activityView // API activity, cached on disk
	activityOpen    bool
	activityTicket  bool // Esc returns from a ticket opened through Activity
	feed            feedPanel
	focusDim        bool             // panes without focus draw faint; starts at layout.focus.dim
	palette         config.Palette   // resolved theme, for Markdown
	lightBackground bool             // terminal background, for the auto theme
	bindings        []binding        // [keys.main] with their handlers
	accentStyle     lipgloss.Style   // reader headings
	headerStyle     lipgloss.Style   // group headers
	pinnedStyle     lipgloss.Style   // Pinned header
	viewingStyle    lipgloss.Style   // Viewing header
	markerStyle     lipgloss.Style   // selected ticket marker
	now             func() time.Time // today, for due dates
	loading         bool             // tasks are loading; the stale view stays frozen under a modal
	background      bool             // the timer started the loading reload, so it shows no modal
	waiting         string           // loading modal text while a picker's or form's choices load
	refreshInterval time.Duration    // auto-update interval, from saved settings or config
	refreshSeq      uint64           // invalidates timers from earlier session intervals
	timerRefresh    bool             // the loading reload came from the auto-update timer
	unfocused       bool             // the terminal lost focus, or its tmux pane started hidden
	focusReported   bool             // the terminal has sent a focus event
	timers          backgroundTimers // last runs and unfocused intervals of the timers
	agentSeq        uint64           // the current agent poll chain; older chains stop
	agentPolling    bool             // the current chain's agents command is running
	taskSeq         uint64           // the latest task load; an older load's result is stale
	candidatesSeq   uint64           // the latest repo candidates request
	viewerSeq       uint64           // the latest image viewer request
	blockSeq        uint64           // the latest blocking action run
	linkNamesSeq    uint64           // the latest linked-project names request

	focusReader  bool
	focusNav     bool   // the Places panel has focus; wide layout only
	focusFeed    bool   // the Feed panel has focus
	navCursor    int    // selected row among the Places panel's selectable rows
	help         bool   // the key help is open
	savedView    string // named view associated with the current project's settings
	readerHidden bool   // the reader is hidden for this session
	navHidden    bool   // the Places panel is hidden for this session

	projects        []asana.Project
	allProjects     []asana.Project            // accessible projects for task membership edits; not persisted
	projectsLoaded  bool                       // projects came from Asana this session, not the state cache
	loadingProjects bool                       // projects are loading
	afterProjects   func() tea.Cmd             // runs once projects load
	linkNames       map[string]string          // names of linked projects outside projects
	projectFields   map[string]map[string]bool // project gid -> its custom field gids
	projectCatalogs map[string][]asana.Ref     // project gid -> its custom field names and gids
	users           []asana.Ref                // workspace users, loaded on first assign or comment
	loadingPeople   bool                       // a background load of users is running
	meGID           string                     // your user GID; seeded from the activity cache, then loaded at startup

	agents    []agents.Agent
	linked    map[string][]agents.Agent // viewAgents by ticket gid; nil when stale
	agentsErr string
	sym       symbolSet
	frame     int  // spinner frame
	spinning  bool // a spinner tick is scheduled

	// Modals, and the actions, edits, and time entries they collect.
	modal          *picker
	extension      *extensionDetail
	whatsNew       *whatsNewModal
	input          *inputBox // free-text modal for input actions
	composer       *commentComposer
	builder        *actionBuilder
	form           *formModal      // shared action and time-entry controls
	notices        []statusMessage // messages that block input until dismissed
	run            *pendingRun
	edit           *pendingEdit
	timeEntry      *pendingTime
	timeSummaries  map[string]timeSummaryState
	timeSummarySeq uint64
	lastAction     int            // index of the last picked action; -1 for none
	menuFor        string         // gid whose menu opens once its details arrive
	columnsFor     string         // project gid whose columns picker opens once its fields load
	menuOpen       func() tea.Cmd // opens that menu
	openGID        string         // history ticket to show once its details arrive
	openedGID      string         // ticket the focused reader raised ticket_open for

	// conversations is the lookup in flight; conversationResults holds each
	// ticket's last successful lookup, in memory only, shown stale on refresh.
	conversations       *conversationLookup
	conversationResults map[string]conversations.Result

	hits      mouseHits      // where the last frame drew what the mouse can hit
	click     lastClick      // the last click, to find double clicks
	drag      *drag          // the left button's drag in progress
	selection *textSelection // text the last drag selected, highlighted until the next key or press

	status                string
	statusLevel           statusLevel
	statusProgress        bool
	statusHistory         []statusMessage
	toast                 *statusToast
	toastSeq              uint64
	toastPending          bool
	toastTimer            func(time.Duration, toastTickMsg) tea.Cmd // nil uses the real clock
	connectionTimer       func(time.Duration, connectionTickMsg) tea.Cmd
	backgroundErrors      map[string]string
	asanaConnection       connectionHealth
	agentConnection       connectionHealth
	connectionMenu        *picker
	connectionTickPending bool
	exitCmd               *exec.Cmd
}

// New returns a model that starts on My Tasks with its last used grouping, sort, and filter.
func New(d Deps) *Model {
	in := textinput.New()
	in.Prompt = "/"
	keys, typeFirst = d.Config.Keymap, d.Config.Picker.TypeFirst
	if keys == nil {
		keys = keymap.Default()
	}
	m := &Model{
		deps: d,
		listState: listState{
			filterInput:    in,
			separator:      d.Config.List.Separator,
			spacing:        d.Config.List.Header.Spacing,
			selectionStyle: d.Config.List.Selection.Style,
		},
		readerState: readerState{
			reader:     viewport.New(),
			readerView: d.Config.Reader.View,
			sinceShow:  d.Config.Reader.Since.Show,
			renderers:  map[rendererKey]*markdownRenderer{},
			details:    map[string]ticket.Ticket{},
			images:     map[string]*inlineImage{},
			imageSeq:   rand.IntN(imageIDs),
		},
		lastAction:      -1,
		focusDim:        d.Config.Layout.Focus.Dim,
		lightBackground: d.LightBackground,
		projectFields:   map[string]map[string]bool{},
		projectCatalogs: map[string][]asana.Ref{},
		sym:             newSymbols(d.Symbols, d.Config.Agents.Symbols, d.Config.Icons, d.ReducedMotion),
		loading:         true,
		now:             time.Now,
		readerHidden:    d.NoPreview || !d.Config.Layout.Reader,

		conversationResults: map[string]conversations.Result{},
	}
	m.setPalette(d.Config.Palette(!d.LightBackground))
	for _, p := range d.State.Projects {
		m.projects = append(m.projects, asana.Project{GID: p.GID, Name: p.Name})
	}
	m.bindings = keyBindings()
	m.activity = newActivityView(d)
	m.meGID = m.activity.cache.User
	m.feed = newFeedPanel(d.Config.Feed)
	m.restoreView()
	m.refreshInterval, _ = config.ParseRefreshInterval(cmp.Or(d.Config.List.RefreshInterval, config.Default().List.RefreshInterval))
	m.timers = newBackgroundTimers(d.Config)
	if m.ticketOnly() {
		m.loading, m.readerHidden, m.navHidden, m.focusReader = false, false, true, true
		m.openGID = d.Ticket
	} else {
		m.startupWhatsNew()
	}
	return m
}

// ticketOnly reports whether the TUI shows only Deps.Ticket.
func (m *Model) ticketOnly() bool { return m.deps.Ticket != "" }

// ExitCommand is the command an exit-mode action left to run after the TUI quits.
func (m *Model) ExitCommand() *exec.Cmd { return m.exitCmd }

func (m *Model) Init() tea.Cmd {
	var cmd tea.Cmd
	if m.ticketOnly() {
		m.setProgress("loading ticket…")
		cmd = tea.Batch(m.loadDetail(m.deps.Ticket), m.startSpinner(), m.scheduleRefresh())
	} else {
		cmd = tea.Batch(loadTasks(m.deps.Client, m.deps.Config.Workspace, m.viewProject, m.pinnedTasks(), m.taskSeq), m.startSpinner(), m.scheduleRefresh(), m.startActivity(), m.startFeed())
	}
	if m.deps.Config.AgentsEnabled() {
		cmd = tea.Batch(cmd, m.pollAgents())
	}
	return tea.Batch(cmd, loadMe(m.deps.Client), checkForUpdate(m.deps.Version), m.checkPaneVisibility())
}

func (m *Model) Update(msg tea.Msg) (model tea.Model, cmd tea.Cmd) {
	// Statuses originate in synchronous handlers throughout the TUI. Schedule
	// the latest toast once, after the handler finishes changing its state.
	composerBefore := m.composer != nil
	defer func() {
		m.syncComposer()
		m.refreshConnectionStatus()
		cmd = tea.Batch(cmd, m.checkTicketOpen(composerBefore), m.scheduleToast(), m.scheduleConnectionTick())
	}()
	switch msg := msg.(type) {
	case hookActionMsg:
		return m, m.launchHookAction(msg)
	case connectionTickMsg:
		return m, nil
	case updateAvailableMsg:
		if msg.version != "" {
			m.setStatus(statusInfo, "asanamate "+msg.version+" is available. Update instructions: https://github.com/sadmachine/asanamate#upgrading")
		}
	case toastTickMsg:
		return m, m.toastTick(msg)
	case refreshTickMsg:
		return m, m.autoRefresh(msg)
	case activityMsg:
		return m, m.gotActivity(msg)
	case activityTickMsg:
		return m, m.activityTick()
	case feedTickMsg:
		return m, m.feedTick()
	case tea.FocusMsg:
		return m, m.focusChanged(true)
	case tea.BlurMsg:
		return m, m.focusChanged(false)
	case paneVisibilityMsg:
		return m, m.gotPaneVisibility(msg)
	case feedMsg:
		m.gotFeed(msg)
	case gitMsg:
		m.gotGit(msg)
	case prTicketsMsg:
		return m, m.lookUpPullRequests(msg)
	case prMsg:
		m.gotPullRequests(msg)
	case tea.BackgroundColorMsg:
		m.lightBackground = !msg.IsDark()
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		m.decideFeed()
		// The Places panel lists recent projects by name.
		if m.showNav() {
			return m, tea.Batch(m.refreshProjects(), m.requestImageCellSize())
		}
		return m, m.requestImageCellSize()
	case uv.CellSizeEvent:
		return m, m.imageCellSizeChanged(kitty.CellSize{Width: msg.Width, Height: msg.Height})
	case tasksMsg:
		return m, m.gotTasks(msg)
	case flashDoneMsg:
		m.endFlash(msg)
	case detailTickMsg:
		if t, ok := m.selected(); ok && t.GID == msg.gid {
			if _, cached := m.details[msg.gid]; !cached {
				return m, m.loadDetail(msg.gid)
			}
		}
	case detailMsg:
		return m, m.gotDetail(msg)
	case detailCheckMsg:
		return m, m.gotDetailCheck(msg)
	case projectsMsg:
		return m, m.gotProjects(msg)
	case linkNamesMsg:
		if m.linkNames == nil {
			m.linkNames = map[string]string{}
		}
		maps.Copy(m.linkNames, msg.names)
		// The picker opens only for the latest request, and only if the user
		// has not opened something else meanwhile.
		if msg.seq != m.linkNamesSeq {
			return m, nil
		}
		m.waiting = ""
		if !m.idle() {
			return m, nil
		}
		return m, m.openLinks()
	case agentsMsg:
		return m, m.gotAgents(msg)
	case spinnerTickMsg:
		if !m.animating() {
			m.spinning = false
			return m, nil
		}
		m.frame++
		return m, scheduleSpinner()
	case agentTickMsg:
		return m, m.agentTick(msg)
	case projectFieldsMsg:
		return m, m.gotProjectFields(msg)
	case candidatesMsg:
		if m.waiting != "" && msg.seq == m.candidatesSeq {
			m.waiting = ""
			m.openRepoPicker(msg)
		}
	case extensionCheckedMsg:
		if m.extension == msg.detail {
			m.extension.report, m.extension.busy = msg.report, false
		}
	case conversationsMsg:
		return m, m.gotConversations(msg)
	case actionDoneMsg:
		return m, m.actionDone(msg)
	case actionFormMsg:
		m.gotActionForm(msg)
	case editorDoneMsg:
		msg.apply(msg.text, msg.err)
		return m, nil
	case timeFormMsg:
		m.gotTimeForm(msg)
	case timeDoneMsg:
		return m, m.finishTime(msg)
	case timeSummaryMsg:
		m.gotTimeSummary(msg)
	case sectionsMsg:
		m.observeAsana("loading sections", msg.err)
		m.openSectionPicker(msg)
	case meMsg:
		m.observeAsana("loading you", msg.err)
		m.meGID = cmp.Or(msg.gid, m.meGID)
	case usersMsg:
		m.observeAsana("loading people", msg.err)
		if msg.err == nil {
			m.users, m.meGID = msg.users, cmp.Or(msg.me, m.meGID)
		}
		if msg.pick {
			m.openUserPicker(msg.err)
		} else {
			m.loadingPeople = false
		}
	case editDoneMsg:
		return m, m.editDone(msg)
	case commentDoneMsg:
		return m, m.commentDone(msg)
	case createdMsg:
		return m, m.created(msg)
	case inlineImageMsg:
		return m, m.inlineImageLoaded(msg)
	case imageMsg:
		if m.waiting == "" || msg.seq != m.viewerSeq {
			return m, nil
		}
		m.waiting = ""
		if msg.err != nil {
			m.setStatus(statusWarning, "image: "+msg.err.Error()+"; opening in browser")
			return m, openURL(msg.url)
		}
		viewer := kitty.NewViewer(msg.payload, m.viewerFooter(), len(m.viewImages) > 1, m.deps.InTmux)
		return m, tea.Exec(viewer, func(err error) tea.Msg { return viewerDoneMsg{step: viewer.Step, err: err} })
	case viewerDoneMsg:
		if msg.err != nil || msg.step == 0 {
			level := statusInfo
			if msg.err != nil {
				level = statusError
			}
			m.setStatus(level, actionStatus(actionDoneMsg{name: "image viewer", err: msg.err}))
			return m, nil
		}
		return m, m.viewImage((m.viewIndex + msg.step + len(m.viewImages)) % len(m.viewImages))
	case statusMsg:
		m.setStatus(statusError, string(msg))
	case fileScanMsg:
		m.fileScanned(msg)
	case fileDialogMsg:
		m.filesChosen(msg)
	case tea.PasteMsg:
		if m.modal != nil {
			return m, m.modal.paste(msg)
		}
	case tea.KeyPressMsg:
		m.selection, m.drag = nil, nil
		return m, m.handleKey(msg)
	case tea.MouseMsg:
		return m, m.handleMouse(msg)
	}
	// Editors also receive paste events and asynchronous clipboard results.
	if m.activityOpen && m.activity.filtering {
		return m, m.updateActivitySearch(msg)
	}
	if m.builder != nil {
		return m, m.updateActionBuilder(msg)
	}
	if m.input != nil {
		return m, m.updateInput(msg)
	}
	return m, nil
}

// gotTasks applies a task list load for the viewed project.
func (m *Model) gotTasks(msg tasksMsg) tea.Cmd {
	// A load that started before a newer one, such as an auto-refresh racing
	// the reload after an edit, would show data from before the edit.
	if !sameProject(msg.project, m.viewProject) || msg.seq < m.taskSeq {
		return nil
	}
	refreshing, timer := m.loading, m.timerRefresh
	m.loading, m.timerRefresh = false, false
	connectionErr := msg.err
	if connectionErr == nil {
		connectionErr = msg.pinConnectionErr
	}
	connectionError := m.observeAsana("loading tasks", connectionErr)
	if msg.err != nil {
		if !connectionError {
			m.setBackgroundError("tasks", "loading tasks: "+msg.err.Error())
		} else {
			m.clearProgress()
		}
		return nil
	}
	delete(m.backgroundErrors, "tasks")
	if msg.catalog != nil && msg.project != nil {
		m.cacheProjectFields(msg.project.GID, msg.catalog)
	}
	prev, _ := m.selected()
	m.tasks, m.pinExtras, m.linked = msg.tasks, msg.pins, nil
	m.syncChanged(msg)
	m.refreshViewing(msg.tasks...)
	m.refreshViewing(msg.pins...)
	m.applyFilter()
	// A reload that drops the selected ticket starts from the top.
	if t, _ := m.selected(); t.GID != prev.GID {
		m.cursor = 0
	}
	m.fitList()
	if msg.warning != "" {
		m.setStatus(statusWarning, msg.warning)
	}
	cmd := m.selectionChanged()
	if !m.background {
		m.decideFeed()
		cmd = tea.Batch(cmd, m.checkGit(), m.checkPullRequests())
	}
	if t, ok := m.selected(); refreshing && ok && t.GID == m.shownGID {
		// The timer skips unchanged details but still refreshes logged time.
		if timer && !m.detailChanged(t) {
			return tea.Batch(cmd, m.loadTimeSummary(t))
		}
		return tea.Batch(cmd, m.loadDetail(t.GID))
	}
	return cmd
}

// gotDetail stores a ticket's details, then shows the ticket or opens the
// menu that waited for them.
func (m *Model) gotDetail(msg detailMsg) tea.Cmd {
	if msg.seq != 0 && m.detailRequests[msg.gid] != msg.seq {
		return nil
	}
	delete(m.detailRequests, msg.gid)
	t, ok := m.selected()
	isSelected := ok && t.GID == msg.gid
	connectionError := m.observeAsana("loading ticket", msg.err)
	if msg.err != nil {
		if connectionError {
			m.clearProgress()
		}
		if !connectionError && (isSelected || m.openGID == msg.gid) {
			m.setBackgroundError("ticket", "loading ticket: "+msg.err.Error())
		}
		if m.openGID == msg.gid {
			m.openGID = ""
		}
		if m.menuFor == msg.gid {
			m.menuFor, m.waiting = "", ""
		}
		return nil
	}
	delete(m.backgroundErrors, "ticket")
	m.details[msg.gid], m.linked = msg.ticket, nil
	if m.refreshRetained(msg.ticket.Task) {
		m.applyFilter()
	}
	images := tea.Batch(m.loadInlineImages(msg.ticket), m.loadTimeSummary(msg.ticket.Task))
	if m.openGID == msg.gid {
		m.openGID = ""
		m.clearProgress()
		show := m.showTicket(msg.ticket.Task)
		if m.deps.OpenComment && msg.gid == m.deps.Ticket {
			m.deps.OpenComment = false
			return tea.Batch(images, show, m.openCommentComposer(msg.ticket.Task))
		}
		return tea.Batch(images, show)
	}
	if isSelected {
		m.renderDetail(m.shownGID == msg.gid)
	}
	if m.menuFor == msg.gid {
		m.menuFor, m.waiting = "", ""
		if isSelected {
			return tea.Batch(images, m.menuOpen())
		}
	}
	return images
}

// gotProjects stores the member projects, caches them in state, and runs
// whatever waited for them.
func (m *Model) gotProjects(msg projectsMsg) tea.Cmd {
	m.loadingProjects = false
	connectionError := m.observeAsana("loading projects", msg.err)
	if msg.err != nil {
		message := "loading projects: " + msg.err.Error()
		// Whatever waited for the projects is abandoned, so a later load
		// cannot open its picker for a ticket the user has left.
		waiting := m.afterProjects != nil
		m.afterProjects = nil
		if waiting {
			m.waiting = ""
		}
		if m.composer != nil && waiting {
			m.setInlineError(message)
			m.composer.setError(m.status)
			m.returnToDraft()
		} else {
			if waiting {
				m.edit = nil // an add-project edit waiting for its picker
			}
			if !connectionError {
				m.setBackgroundError("projects", message)
			}
		}
		return nil
	}
	delete(m.backgroundErrors, "projects")
	m.projects, m.projectsLoaded = msg.projects, true
	m.allProjects = msg.allProjects
	m.deps.State.Projects = make([]state.Project, len(msg.projects))
	for i, p := range msg.projects {
		m.deps.State.Projects[i] = state.Project{GID: p.GID, Name: p.Name}
	}
	if err := m.deps.State.Save(); err != nil {
		m.setStatus(statusError, "saving state: "+err.Error())
	}
	if open := m.afterProjects; open != nil {
		m.afterProjects, m.waiting = nil, ""
		return open()
	}
	return nil
}

// gotAgents applies a scan of running agents and schedules the next.
func (m *Model) gotAgents(msg agentsMsg) tea.Cmd {
	if !m.deps.Config.AgentsEnabled() {
		return nil
	}
	if m.agentConnection.observe(msg.err, m.now()) {
		m.connectionTickPending = true
	}
	if msg.err != nil {
		m.agentsErr = "agents: " + msg.err.Error()
		if !connectionFailureError(msg.err) {
			m.setBackgroundError("agents", m.agentsErr)
		}
	} else {
		delete(m.backgroundErrors, "agents")
		m.agents, m.agentsErr, m.linked = msg.list, "", nil
		m.markAgents(msg.list)
		badgeW := m.badgeW
		m.applyFilter()
		// Badges widen the rows; refit so titles keep their room.
		if m.badgeW != badgeW {
			m.fitList()
		}
		if t, ok := m.selectedDetail(); ok && t.GID == m.shownGID && m.agentsSection(t.Task) != m.shownAgents {
			m.renderDetail(true)
		}
	}
	if msg.seq != m.agentSeq {
		return m.startSpinner()
	}
	// The interval counts from the end of a run.
	m.agentPolling, m.timers.agents.ranAt = false, m.now()
	return tea.Batch(scheduleAgents(msg.seq), m.startSpinner())
}

// gotProjectFields stores a project's custom fields for the column picker
// or a run waiting on them.
func (m *Model) gotProjectFields(msg projectFieldsMsg) tea.Cmd {
	if msg.columns {
		if msg.gid != m.columnsFor || msg.gid != gidOf(m.viewProject) {
			return nil
		}
		m.columnsFor, m.waiting = "", ""
	}
	connectionError := m.observeAsana("loading project fields", msg.err)
	if msg.err != nil {
		if !connectionError {
			m.setStatus(statusError, "loading project fields: "+msg.err.Error())
		}
		if msg.columns {
			return nil
		}
	}
	m.projectFields[msg.gid], m.linked = msg.fields, nil
	if msg.catalog != nil {
		m.cacheProjectFields(msg.gid, msg.catalog)
	}
	if msg.columns {
		m.openColumnPicker()
	}
	if m.run != nil && m.run.awaitingFields {
		m.run.awaitingFields, m.waiting = false, ""
		return m.resumeRun()
	}
	return nil
}

// editDone reports a finished edit and reloads the list.
func (m *Model) editDone(msg editDoneMsg) tea.Cmd {
	m.observeAsana(msg.what, msg.err)
	if msg.err != nil {
		m.setStatus(statusError, msg.what+" failed: "+msg.err.Error())
		return nil
	}
	m.setStatus(statusInfo, cmp.Or(msg.done, msg.what+": done"))
	// Keep the edited ticket shown even if the reload drops it from the view.
	if t, ok := m.selected(); ok && t.GID == msg.gid {
		m.viewing = &t
	}
	hooks := m.runHooks(msg.events)
	if m.shownGID != msg.gid {
		delete(m.details, msg.gid)
	}
	return tea.Batch(m.refresh(), hooks)
}

func sameProject(a, b *asana.Ref) bool {
	return gidOf(a) == gidOf(b)
}

// gidOf returns the project's gid, or "" for My Tasks (nil).
func gidOf(project *asana.Ref) string {
	if project == nil {
		return ""
	}
	return project.GID
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	k := msg.String()
	if k == "ctrl+c" {
		if m.composer != nil {
			return m.leaveComment(true)
		}
		m.closeActivity()
		return tea.Quit
	}
	if m.noticeVisible() {
		switch keys.Name("notice", k) {
		case "dismiss":
			m.notices = m.notices[1:]
		case "copy":
			return tea.SetClipboard(m.notices[0].text)
		}
		return nil
	}
	if c := m.composer; c != nil {
		if c.busy {
			return nil
		}
		if c.confirm != nil {
			return m.updateComment(msg)
		}
		if m.modal == c.review && c.review != nil {
			switch bound("input", msg, true) {
			case "submit":
				return m.postComment()
			case "save_draft":
				return c.box.onSaveDraft()
			}
		}
		if c.reading {
			if m.modal == nil && !m.help {
				return m.readBesideComment(msg)
			}
		} else if m.input == nil && m.modal == nil {
			if bound("picker", msg, false) == "cancel" {
				m.afterProjects, m.waiting = nil, ""
				m.returnToDraft()
			}
			return nil
		}
	}
	if m.waiting != "" {
		switch {
		case keys.Name("main", k) == "quit", keys.Name("picker", k) == "cancel":
			m.cancelWait()
			if keys.Name("main", k) == "quit" {
				return tea.Quit
			}
		}
		return nil
	}
	if m.builder != nil {
		return m.updateActionBuilder(msg)
	}
	if m.input != nil {
		return m.updateInput(msg)
	}
	if m.form != nil {
		cancelled, cmd := m.form.update(msg)
		if cancelled {
			m.form, m.run, m.timeEntry = nil, nil, nil
		}
		return cmd
	}
	if m.modal != nil {
		return m.updateModal(msg)
	}
	if m.extension != nil {
		return m.updateExtension(msg)
	}
	if m.whatsNew != nil {
		return m.updateWhatsNew(msg)
	}
	if m.help {
		m.help = false
		return nil
	}
	if m.blockingLoad() {
		if keys.Name("main", k) == "quit" {
			return tea.Quit
		}
		return nil
	}
	if m.activityOpen {
		return m.handleActivityKey(msg)
	}
	if k == "esc" && m.activityTicket && !m.filtering {
		m.activityTicket = false
		m.activityOpen = true
		m.focusList()
		m.layout()
		return nil
	}
	if m.filtering {
		return m.updateFilter(msg)
	}
	if m.focusNav {
		if name := keys.Name("views", k); name != "" {
			return m.updateNav(name)
		}
	}
	if m.focusFeed {
		if name := cmp.Or(keys.Name("feed", k), keys.Name("views", k)); name != "" {
			return m.updateFeed(name)
		}
	}
	if b, ok := m.bindingFor(k); ok {
		return b.run(m, msg)
	}
	if m.focusReader {
		return m.scrollReader(msg)
	}
	return nil
}

func (m *Model) updateModal(msg tea.KeyPressMsg) tea.Cmd {
	p := m.modal
	res, cmd := p.update(msg)
	switch {
	case res.back:
		if back := m.modalBack(p); back != nil {
			back()
		}
	case res.cancelled:
		if c := m.composer; c != nil {
			if p == c.review {
				return m.leaveComment(false)
			}
			m.returnToDraft()
			return cmd
		}
		m.modal, m.run, m.edit, m.timeEntry = nil, nil, nil, nil
		m.stopConversations()
	case res.done:
		return tea.Batch(cmd, p.onPick(res))
	}
	return cmd
}

// modalBack returns what the back key does in modal p, or nil when p has
// nothing to go back to.
func (m *Model) modalBack(p *picker) func() {
	switch {
	case m.edit != nil && m.edit.back != nil:
		return m.edit.back
	case m.run != nil && m.run.back != nil:
		return m.run.back
	case m.composer != nil && p != m.composer.review:
		return m.returnToDraft
	}
	return nil
}

func (m *Model) updateInput(msg tea.Msg) tea.Cmd {
	if m.composer != nil && m.input == m.composer.box {
		return m.updateComment(msg)
	}
	res, cmd := m.input.update(msg)
	switch {
	case res.cancelled:
		if m.composer != nil {
			m.returnToDraft()
			return cmd
		}
		m.input, m.run, m.edit = nil, nil, nil
	case res.done:
		if m.input.onSubmit != nil {
			return tea.Batch(cmd, m.input.onSubmit(res.free))
		}
		return tea.Batch(cmd, m.typedEdit(res.free))
	}
	return cmd
}

func (m *Model) updateFilter(msg tea.KeyPressMsg) tea.Cmd {
	switch bound("filter", msg, true) {
	case "help":
		m.help = true
		return nil
	case "cancel":
		m.filterInput.SetValue(m.filterBefore)
		m.applyFilter()
		m.finishFilter()
		return m.selectionChanged()
	case "done":
		m.finishFilter()
		return nil
	}
	var cmd tea.Cmd
	m.filterInput, cmd = m.filterInput.Update(msg)
	m.applyFilter()
	return tea.Batch(cmd, m.selectionChanged())
}

// finishFilter leaves filter editing with the current filter.
func (m *Model) finishFilter() {
	m.filtering = false
	m.filterInput.Blur()
	m.reader.SetHeight(m.readerHeight())
	m.saveView()
	m.fitList()
	m.decideFeed()
}

// reload refetches the tasks, keeping the current view until they land.
// blockingLoad reports a task load the user started, which holds input until
// it finishes; timer refreshes load behind the current view.
func (m *Model) blockingLoad() bool {
	return m.loading && !m.background
}

func (m *Model) reload() tea.Cmd {
	m.timerRefresh = false
	// Retain the displayed ticket until its replacement arrives. Other cached
	// tickets must be fetched again when selected after a reload, and so must
	// their inline images.
	for gid := range m.details {
		if gid != m.shownGID {
			delete(m.details, gid)
		}
	}
	shown := map[string]bool{}
	if t, ok := m.details[m.shownGID]; ok {
		for _, gid := range imageGIDs(t) {
			shown[gid] = true
		}
	}
	drop := m.dropImages(func(gid string) bool { return shown[gid] })
	if m.ticketOnly() {
		return tea.Batch(drop, m.loadDetail(m.deps.Ticket))
	}
	m.loading, m.background = true, false
	m.taskSeq++
	return tea.Batch(drop, loadTasks(m.deps.Client, m.deps.Config.Workspace, m.viewProject, m.pinnedTasks(), m.taskSeq), m.startSpinner())
}

// applyFilter recomputes the visible tasks and their groups, keeping the
// selected ticket selected when it is still visible.
func (m *Model) applyFilter() {
	var prevGID, prevFolded string
	if prev, ok := m.selected(); ok {
		prevGID = prev.GID
	} else if m.onFoldedHeader() {
		prevFolded = m.groups[m.cursor]
	}
	pins := m.pinnedTasks()
	var pinned []asana.Task
	for _, gid := range pins {
		for _, tasks := range [][]asana.Task{m.tasks, m.pinExtras} {
			if i := slices.IndexFunc(tasks, func(t asana.Task) bool { return t.GID == gid }); i >= 0 {
				pinned = append(pinned, tasks[i])
				break
			}
		}
	}
	env := m.filterEnv()
	source := m.tasks
	if m.nowOpen {
		source = m.nowTasks(source, env)
	}
	visible := filter.Parse(m.filterInput.Value()).Apply(source, env)
	visible = slices.DeleteFunc(visible, func(t asana.Task) bool { return slices.Contains(pins, t.GID) })
	fresh, rest := m.splitNew(visible)
	m.visible, m.groups = m.groupList(rest, env)
	rc := m.rowContext()
	sortTasks(m.visible, m.groups, m.sortBy, rc, env.Today)
	freshLabels := slices.Repeat([]string{newLabel}, len(fresh))
	sortTasks(fresh, freshLabels, m.sortBy, rc, env.Today)
	m.pinnedCount, m.viewingRow, m.newCount = len(pinned), false, len(fresh)
	var viewing []asana.Task
	if t := m.viewing; t != nil && !slices.Contains(pins, t.GID) && !slices.ContainsFunc(visible, func(v asana.Task) bool { return v.GID == t.GID }) {
		viewing = []asana.Task{*t}
		m.viewingRow = true
	}
	if len(pinned)+len(viewing)+len(fresh) > 0 {
		if m.groups == nil {
			m.groups = slices.Repeat([]string{ungroupedLabel}, len(m.visible))
		}
		labels := slices.Repeat([]string{pinnedLabel}, len(pinned))
		if m.viewingRow {
			labels = append(labels, viewingLabel)
		}
		m.visible = slices.Concat(pinned, viewing, fresh, m.visible)
		m.groups = slices.Concat(labels, freshLabels, m.groups)
	}
	m.measureColumns()
	// The selected ticket stays selected, opening its group if an edit moved
	// it into a folded one; a selected folded header stays selected.
	for i, t := range m.visible {
		if prevGID != "" && t.GID == prevGID {
			m.reveal(i)
			return
		}
		if prevFolded != "" && m.foldable(i) && m.groups[i] == prevFolded {
			m.moveTo(i)
			return
		}
	}
	m.moveTo(m.cursor)
}

// refreshViewing replaces the viewed ticket with its copy among tasks, if any,
// and reports whether it did.
func (m *Model) refreshViewing(tasks ...asana.Task) bool {
	if m.viewing == nil {
		return false
	}
	for _, t := range tasks {
		if t.GID == m.viewing.GID {
			m.viewing = &t
			return true
		}
	}
	return false
}

// animating reports whether anything shown uses the spinner. Nothing animates
// while the terminal is unfocused, since every frame redraws the screen.
func (m *Model) animating() bool {
	return !m.unfocused && (m.loading || m.waiting != "" || m.anyWorking() || m.activityOpen && m.activity.loading ||
		m.composer != nil && (m.composer.busy || m.composer.box.progress != "") || m.modal != nil && m.modal.progress != "")
}

func (m *Model) modalLook() modalLook {
	return modalLook{accent: m.accentStyle, sym: m.sym, frame: m.frame}
}

// wait shows text in a loading modal until the reply to cmd clears it;
// cancel closes the modal and drops the reply.
func (m *Model) wait(text string, cmd tea.Cmd) tea.Cmd {
	m.waiting = text
	return tea.Batch(cmd, m.startSpinner())
}

// cancelWait closes the loading modal and abandons whatever waited behind
// it, so its late reply opens nothing.
func (m *Model) cancelWait() {
	if m.run != nil && m.run.formCancel != nil {
		m.run.formCancel()
	}
	m.waiting, m.run, m.timeEntry, m.edit, m.afterProjects = "", nil, nil, nil, nil
	m.menuFor, m.columnsFor = "", ""
	m.candidatesSeq++
	m.viewerSeq++
	m.blockSeq++
	m.linkNamesSeq++
	m.stopConversations()
}

// startSpinner schedules a spinner tick unless one is scheduled or nothing animates.
func (m *Model) startSpinner() tea.Cmd {
	if m.spinning || m.sym.spinner == nil || !m.animating() {
		return nil
	}
	m.spinning = true
	return scheduleSpinner()
}

func (m *Model) anyWorking() bool {
	for _, a := range m.agents {
		if a.State == agents.Working {
			return true
		}
	}
	return false
}

// moveTo puts the cursor on visible ticket i, or on the header of the folded
// group hiding it.
func (m *Model) moveTo(i int) {
	i = max(min(i, len(m.visible)-1), 0)
	if m.hidden(i) {
		i = m.sectionStart(i)
	}
	m.cursor = i
}

// selected returns the cursor's ticket; a folded group's header has none.
func (m *Model) selected() (asana.Task, bool) {
	if m.cursor < len(m.visible) && !m.onFoldedHeader() {
		return m.visible[m.cursor], true
	}
	return asana.Task{}, false
}

func (m *Model) selectedDetail() (ticket.Ticket, bool) {
	t, ok := m.selected()
	if !ok {
		return ticket.Ticket{}, false
	}
	d, ok := m.details[t.GID]
	return d, ok
}

func (m *Model) selectionChanged() tea.Cmd {
	t, ok := m.selected()
	leftViewing := m.viewing != nil && (!ok || t.GID != m.viewing.GID)
	leftNew := m.newHeld != "" && (!ok || t.GID != m.newHeld)
	leftNow := m.nowHeld != "" && (!ok || t.GID != m.nowHeld)
	if leftViewing || leftNew || leftNow {
		// Moving off the viewed ticket drops it unless the view still lists
		// it, and moving off a read New or Now ticket lets it leave.
		if leftViewing {
			m.viewing = nil
		}
		m.newHeld, m.nowHeld = "", ""
		m.applyFilter()
		t, ok = m.selected()
	}
	if label, _ := m.retainedSection(m.cursor); ok && label == newLabel {
		m.newHeld = t.GID
	}
	if ok && m.nowOpen {
		m.nowHeld = t.GID
	}
	if !ok {
		m.shownGID = ""
		m.reader.SetContent(m.foldNote())
		return nil
	}
	if t.GID == m.shownGID {
		return nil
	}
	m.fieldKey, m.showEmpty, m.showOthers, m.showComments, m.openComments = "", false, false, false, nil
	if _, cached := m.details[t.GID]; cached {
		m.renderDetail(false)
		images := m.loadInlineImages(m.details[t.GID])
		if _, cached := m.timeSummaries[t.GID]; !cached {
			return tea.Batch(images, m.loadTimeSummary(m.details[t.GID].Task))
		}
		return images
	}
	m.shownGID = ""
	m.reader.SetContent(dimStyle.Render("Loading " + ticket.Clean(t.Name) + "…"))
	return scheduleDetail(t.GID)
}

func (m *Model) openProjectPicker() {
	items := []pickItem{{Label: "My Tasks", Value: (*asana.Ref)(nil)}}
	byGID := map[string]asana.Project{}
	for _, p := range m.projects {
		byGID[p.GID] = p
	}
	seen := map[string]bool{}
	for _, gid := range m.deps.State.RecentProjects {
		if p, ok := byGID[gid]; ok {
			items = append(items, pickItem{Label: ticket.Clean(p.Name), Hint: "recent", Value: &asana.Ref{GID: p.GID, Name: p.Name}})
			seen[gid] = true
		}
	}
	rest := make([]asana.Project, 0, len(m.projects))
	for _, p := range m.projects {
		if !seen[p.GID] {
			rest = append(rest, p)
		}
	}
	sort.Slice(rest, func(i, j int) bool { return strings.ToLower(rest[i].Name) < strings.ToLower(rest[j].Name) })
	for _, p := range rest {
		items = append(items, pickItem{Label: ticket.Clean(p.Name), Value: &asana.Ref{GID: p.GID, Name: p.Name}})
	}
	m.modal = newPicker(pickValue(m.pickedProject), "Switch project", items)
}

func (m *Model) pickedProject(ref *asana.Ref) tea.Cmd {
	return m.openList(ref, false)
}

// openList opens a project's list, My Tasks when ref is nil, or Now when now
// is set, and loads it.
func (m *Model) openList(ref *asana.Ref, now bool) tea.Cmd {
	m.modal = nil
	m.closeActivity()
	m.viewProject, m.linked, m.viewing, m.nowOpen, m.nowHeld = ref, nil, nil, now, ""
	m.restoreView()
	// The previous rows remain visible while loading the new project. Their
	// widths must already match the new project's column choices.
	m.measureColumns()
	if ref != nil {
		m.deps.State.TouchProject(ref.GID)
		if err := m.deps.State.Save(); err != nil {
			m.setStatus(statusError, "saving state: "+err.Error())
		}
	}
	return m.reload()
}

// restoreView applies the open list's last used grouping, sort, and filter,
// else the configured list.default_view, or for Now the now grouping.
func (m *Model) restoreView() {
	v, ok := m.deps.State.View(m.viewKey())
	switch {
	case ok:
	case m.nowOpen:
		v = state.View{GroupBy: config.NowGrouping}
	default:
		v = state.View{GroupBy: strings.TrimSpace(m.deps.Config.List.DefaultView.GroupBy), Sort: m.deps.Config.List.DefaultView.Sort, Filter: m.deps.Config.List.DefaultView.Filter}
	}
	if !ok {
		v.Folded = m.defaultFolds(v.GroupBy)
	}
	m.groupBy, m.sortBy, m.foldedGroups = v.GroupBy, v.Sort, slices.Clone(v.Folded)
	m.filterInput.SetValue(v.Filter)
	m.savedView = m.deps.State.CurrentSavedViews[m.viewKey()]
	if _, exists := m.deps.State.SavedViews[m.savedView]; !exists {
		m.savedView = ""
	}
}

// saveView remembers the open list's grouping, sort, and filter.
func (m *Model) saveView() {
	gid := m.viewKey()
	m.deps.State.SetView(gid, m.currentView())
	if m.savedView == "" {
		delete(m.deps.State.CurrentSavedViews, gid)
	} else {
		m.deps.State.CurrentSavedViews[gid] = m.savedView
	}
	if err := m.deps.State.Save(); err != nil {
		m.setStatus(statusError, "saving state: "+err.Error())
	}
}

// readerOn reports whether the reader is available: layout.reader sets its
// start, --hide-preview hides it initially, and toggle_reader flips it. On narrow
// terminals it opens full screen instead of beside the list.
func (m *Model) readerOn() bool {
	return !m.readerHidden
}

// readerShown reports whether the reader sits beside the list: it is on and
// the terminal leaves it room. Beside a fixed-width list and the views
// panel, that room is minPaneW columns; otherwise the terminal must be
// narrowWidth wide.
func (m *Model) readerShown() bool {
	if !m.readerOn() || m.ticketOnly() {
		return false
	}
	fixed := m.fixedListW()
	if fixed == 0 {
		return m.width >= narrowWidth
	}
	room := m.width - m.navWidth()
	return room-fixed >= minPaneW
}

// fixedListW is the list pane's width from layout.list_width, at least
// minPaneW, or 0 when the list sizes itself.
func (m *Model) fixedListW() int {
	if w := m.deps.Config.Layout.ListWidth; w > 0 {
		return max(w, minPaneW)
	}
	return 0
}

// paneWidths returns the content widths of the list and the reader. Split
// panes sit in panels, each panelFrame columns wider than its content.
func (m *Model) paneWidths() (listW, readerW int, split bool) {
	if !m.readerShown() {
		room := m.width - m.navWidth()
		if m.showNav() {
			return room, room - panelFrame, false
		}
		return room, room, false
	}
	room := m.width - m.navWidth()
	if fixed := m.fixedListW(); fixed > 0 {
		return fixed - panelFrame, room - fixed - panelFrame, true
	}
	outer := min(room*2/5, room-readerIdealW-panelFrame)
	if m.activityOpen {
		outer = room - readerMinW - panelFrame
	}
	if m.listW > 0 && !m.activityOpen {
		w := m.listW
		if m.focusReader && m.deps.Config.Layout.Focus.Resize {
			w -= max(m.titleW-readerFocusTitleW, 0)
		}
		outer = min(w, room-readerMinW-panelFrame)
	}
	outer = min(max(outer, minPaneW), room-minPaneW)
	return outer - panelFrame, room - outer - panelFrame, true
}

func (m *Model) bodyHeight() int { return max(m.height-1, 1) }

// paneHeight is the height of the panes' content.
func (m *Model) paneHeight() int {
	if _, _, split := m.paneWidths(); split || m.showNav() {
		return max(m.bodyHeight()-m.filterHintHeight()-panelFrame, 1)
	}
	return max(m.bodyHeight()-m.filterHintHeight(), 1)
}

// readerHeight is the reader's height: the pane height, less the composer
// pane while it shows.
func (m *Model) readerHeight() int {
	return max(m.paneHeight()-m.composerH, 1)
}

func (m *Model) layout() {
	if !m.showNav() {
		m.focusNav = false
	}
	_, readerW, _ := m.paneWidths()
	widthChanged := readerW != m.reader.Width()
	if widthChanged {
		m.renderers = map[rendererKey]*markdownRenderer{}
	}
	m.reader.SetWidth(readerW)
	m.reader.SetHeight(m.readerHeight())
	m.filterInput.SetWidth(max(m.width/3, 10))
	if m.activityOpen {
		m.layoutActivity()
	}
	if t, ok := m.selected(); widthChanged && ok && t.GID == m.shownGID {
		m.renderDetail(true)
	}
}

func (m *Model) View() tea.View {
	m.hits = mouseHits{panes: m.hits.panes[:0]}
	frame := m.overlayToast(m.body() + "\n" + m.renderStatusline(!m.toastVisible()))
	m.hits.frame = strings.Split(frame, "\n")
	if m.selection != nil {
		frame = m.selection.highlight(m.hits.frame)
	}
	v := tea.NewView(frame)
	v.AltScreen = true
	v.ReportFocus = true
	// Bubble Tea resets the terminal's own colors on exit and while an
	// editor or action runs.
	v.BackgroundColor = canvasColor(m.palette.Colors.Background)
	v.ForegroundColor = canvasColor(m.palette.Colors.Foreground)
	if m.deps.Config.Mouse.Enabled {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

func (m *Model) body() string {
	h := m.bodyHeight()
	hints := m.filterHints()
	panes := m.panes(max(h-len(hints), 1))
	if len(hints) > 0 {
		panes += "\n" + strings.Join(hints, "\n")
	}
	w, mh := max(min(m.width-4, 80), 10), max(h-2, 3)
	var content string
	style := modalStyle.BorderForeground(m.accentStyle.GetForeground())
	kind := overlayOther
	switch {
	case m.noticeVisible():
		kind = overlayNotice
		notice := m.notices[0]
		noticeStyle, _ := m.statusAppearance(notice.level)
		content = noticeStyle.Bold(true).Render("Error") + "\n\n" + ansi.Wrap(m.renderStatus(notice.level, notice.text), w, "") +
			"\n\n" + hintLine(m.accentStyle, [2]string{keyLabel("notice", "dismiss"), "dismiss"}, [2]string{keyLabel("notice", "copy"), "copy"})
		style = modalStyle.BorderForeground(noticeStyle.GetForeground())
	case m.builder != nil:
		kind = overlayPicker
		if m.builder.input != nil {
			kind = overlayInput
		}
		content = m.builder.view(w, mh, m.modalLook())
	case m.composer != nil && m.composer.confirm != nil:
		kind = overlayPicker
		content = m.composer.confirm.view(w, mh, m.modalLook())
	case m.input != nil && !(m.composer != nil && m.input == m.composer.box && m.composerPane()):
		kind = overlayInput
		if m.input.area.DynamicHeight {
			w = max(min(m.width-4, 100), 10)
		}
		if m.composer != nil && m.input == m.composer.box {
			content = m.composer.view(w, mh, m.modalLook())
		} else {
			content = m.input.view(w, mh, m.modalLook())
		}
	case m.form != nil:
		kind = overlayForm
		if m.form.picker != nil {
			kind = overlayPicker
		}
		content = m.form.view(w, mh, m.modalLook())
	case m.modal != nil:
		kind = overlayPicker
		if m.modal.preview != nil {
			w = max(min(m.width-4, 140), 10)
		}
		m.modal.canBack = m.modalBack(m.modal) != nil
		content = m.modal.view(w, mh, m.modalLook())
	case m.extension != nil:
		kind = overlayExtension
		content = m.extension.view(w, mh)
	case m.whatsNew != nil:
		kind = overlayPicker
		w = max(min(m.width-4, 140), 10)
		content = m.whatsNewView(w, mh)
	case m.composer != nil && m.input == nil && !m.composer.reading:
		content = cmp.Or(m.waiting, "Loading task details…") + "\n" + hintLine(m.accentStyle, [2]string{keyLabel("picker", "cancel"), "cancel"})
	case m.help:
		kind = overlayHelp
		if m.activityOpen {
			content = m.activityHelp()
		} else if m.filtering {
			content = m.filterHelpView()
		} else {
			content = m.helpView()
		}
		style = style.Padding(0, 2)
	case m.waiting != "" || (m.blockingLoad() && m.tasks != nil):
		content = cmp.Or(m.waiting, "Loading tasks…")
		if m.sym.spinner != nil {
			content = m.sym.spinner[m.frame%len(m.sym.spinner)] + " " + content
		}
		style = loadingStyle
	default:
		return panes
	}
	// Float the modal over the panes, faded and on the background for panes
	// without focus, so the modal stands out.
	box := style.Render(content)
	x := max((m.width-lipgloss.Width(box))/2, 0)
	y := max((h-lipgloss.Height(box))/2, 0)
	m.hits.overlay, m.hits.box, m.hits.boxW, m.hits.boxH = kind, hitArea{x, y, lipgloss.Width(box), lipgloss.Height(box)}, w, mh
	canvas := lipgloss.NewCanvas(m.width, h).Compose(lipgloss.NewCompositor(
		lipgloss.NewLayer(onInactive(dimStyle.Render(ansi.Strip(panes)), m.palette.Colors)),
		lipgloss.NewLayer(box).X(x).Y(y).Z(1),
	))
	// Canvas trims trailing blanks; restore the full body height.
	return lipgloss.NewStyle().Height(h).Render(canvas.Render())
}

func (m *Model) panes(h int) string {
	if m.activityOpen {
		return m.activityPanes(h)
	}
	listW, readerW, split := m.paneWidths()
	inner := m.paneHeight()
	x := m.navWidth()
	var panes string
	switch {
	case split:
		list := m.listPanel(listW, listW+panelFrame, h)
		panes = lipgloss.JoinHorizontal(lipgloss.Top, list, m.readerPanel(readerW+panelFrame, h, true))
		m.hitList(x, listW+panelFrame, h, true)
		m.hitReader(x+listW+panelFrame, readerW+panelFrame, h, true)
	case m.focusReader:
		if m.showNav() {
			panes = m.readerPanel(readerW+panelFrame, h, true)
			m.hitReader(x, readerW+panelFrame, h, true)
		} else {
			panes = m.readerPanel(readerW, h, false)
			m.hitReader(0, readerW, h, false)
		}
	case m.showNav():
		panes = m.listPanel(listW-panelFrame, listW, h)
		m.hitList(x, listW, h, true)
	default:
		panes = lipgloss.NewStyle().Width(listW).Height(h).Render(m.listView(listW, h))
		m.hitList(0, listW, h, false)
	}
	if m.showNav() {
		nav := m.panel("[0] Places", "", m.navView(navW-panelFrame, inner), navW, h, m.focusNav, nil)
		panes = lipgloss.JoinHorizontal(lipgloss.Top, nav, panes)
		m.hitPane(paneNav, 0, 0, navW, h, true)
	}
	return panes
}

// readerPanel is the reader, width by h cells, above the composer pane while
// it shows. framed draws the reader in its [2] Ticket panel.
func (m *Model) readerPanel(width, h int, framed bool) string {
	focused, ch, pane := m.focusReader, 0, ""
	if m.composerPane() {
		c := m.composer
		body := m.composerPaneView()
		ch = lipgloss.Height(body) + panelFrame
		pane = "\n" + m.panel(c.box.title, "", body, width, ch, !c.reading, nil)
		focused = focused && c.reading
	}
	reader := m.reader.View()
	if framed {
		reader = m.panel("[2] Ticket", m.readerRight(), reader, width, h-ch, focused, m.readerHighlight())
	}
	return reader + pane
}

// readerFramed reports whether the reader sits in its [2] Ticket panel:
// beside the list, or full screen beside the Places panel.
func (m *Model) readerFramed(split bool) bool {
	return split || m.showNav()
}

// readerRight is the reader panel's edge label: its view, after a draft
// marker when the ticket has a saved comment draft and no composer is open.
func (m *Model) readerRight() string {
	if m.draftSaved && m.composer == nil {
		return "draft · " + m.readerView
	}
	return m.readerView
}

// listPanel is the list panel, contentW columns of rows in width columns,
// above the Feed panel, h rows in all.
func (m *Model) listPanel(contentW, width, h int) string {
	title, count := m.listTitle()
	panel := m.feedHeight()
	list := m.panel(title, count, m.listView(contentW, m.listHeight()), width, h-panel, m.listFocused(), m.listHighlight())
	if panel == 0 {
		return list
	}
	return list + "\n" + m.feedView(width, panel)
}

// listFocused reports whether the list panel has focus.
func (m *Model) listFocused() bool {
	return !m.focusReader && !m.focusNav && !m.focusFeed
}

// listHighlight marks the list panel in the warning color while the timer
// refreshes it, since that refresh shows no modal; nil otherwise.
func (m *Model) listHighlight() color.Color {
	if m.loading && m.background {
		return warnStyle.GetForeground()
	}
	return nil
}

// readerHighlight marks the selected ticket while its details load, including
// the list request that precedes a refresh of the displayed ticket; nil
// otherwise.
func (m *Model) readerHighlight() color.Color {
	if t, ok := m.selected(); ok && (m.detailRequests[t.GID] != 0 ||
		m.loading && m.background && t.GID == m.shownGID) {
		return warnStyle.GetForeground()
	}
	return nil
}
