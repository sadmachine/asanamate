package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sadmachine/asanamate/internal/agents"
	"github.com/sadmachine/asanamate/internal/asana"
	"github.com/sadmachine/asanamate/internal/browser"
	"github.com/sadmachine/asanamate/internal/config"
	"github.com/sadmachine/asanamate/internal/kitty"
	"github.com/sadmachine/asanamate/internal/projectlinks"
	"github.com/sadmachine/asanamate/internal/repo"
	"github.com/sadmachine/asanamate/internal/ticket"
)

const (
	detailDelay    = 200 * time.Millisecond
	requestTimeout = time.Minute
	agentRefresh   = 5 * time.Second
	spinnerFrame   = 100 * time.Millisecond
)

type spinnerTickMsg struct{}

func scheduleSpinner() tea.Cmd {
	return tea.Tick(spinnerFrame, func(time.Time) tea.Msg { return spinnerTickMsg{} })
}

type tasksMsg struct {
	seq              uint64 // the load that produced it; older loads are dropped
	project          *asana.Ref
	tasks            []asana.Task
	pins             []asana.Task // explicitly pinned tasks absent from the normal list
	warning          string
	pinConnectionErr error       // unavailable pinned tasks use connection health, not warnings
	catalog          []asana.Ref // the project's custom field names and gids, when known
	err              error
}

// agentsMsg and agentTickMsg carry the agent poll chain that started them;
// only the current chain (Model.agentSeq) schedules the next scan.
type agentsMsg struct {
	list []agents.Agent
	err  error
	seq  uint64
}

type agentTickMsg struct{ seq uint64 }

type projectFieldsMsg struct {
	gid     string
	fields  map[string]bool
	catalog []asana.Ref
	columns bool // open the columns picker after loading this project's fields
	err     error
}

type detailTickMsg struct{ gid string }

type detailMsg struct {
	seq    uint64
	gid    string
	ticket ticket.Ticket
	err    error
}

type projectsMsg struct {
	projects    []asana.Project
	allProjects []asana.Project
	err         error
}

// linkNamesMsg carries names for linked projects outside m.projects; a
// project that failed to load maps to "".
type linkNamesMsg struct {
	names map[string]string
	seq   uint64 // the request; only the latest may open the picker
}

type candidatesMsg struct {
	seq       uint64 // the request; a cancelled wait's late reply is dropped
	paths     []string
	suggested []string // paths matching the project's links, best first
	err       error
	linksErr  error
	link      *linkTarget // link being edited, outside a run
}

// linkTarget is a project whose repo link is edited, or with ticket set, a
// ticket's own repo that overrides its projects' links.
type linkTarget struct {
	ref    asana.Ref
	ticket bool
}

type actionDoneMsg struct {
	name    string
	log     string
	gid     string // the ticket to reload when refresh is set
	refresh bool
	block   uint64 // the blocking run's blockSeq; 0 when the run did not block
	err     error
}

type sectionsMsg struct {
	edit     *pendingEdit // the edit that asked; replies for others are dropped
	project  asana.Ref
	sections []asana.Ref
	err      error
}

// meMsg carries your user GID, loaded at startup.
type meMsg struct {
	gid string
	err error
}

type usersMsg struct {
	users []asana.Ref
	me    string // your user GID; "" when Asana did not say
	pick  bool   // opens the user picker once loaded
	err   error
}

type editDoneMsg struct {
	gid    string
	what   string
	done   string      // the status line on success; "" shows "<what>: done"
	events []hookEvent // hook events the edit raises on success
	err    error
}

type imageMsg struct {
	seq     uint64 // the request; a cancelled wait's late reply is dropped
	payload string
	url     string
	err     error
}

// viewerDoneMsg reports the image viewer closing; step is kitty.Viewer.Step.
type viewerDoneMsg struct {
	step int
	err  error
}

type statusMsg string

// request runs fn off the UI loop with a requestTimeout context.
func request(fn func(ctx context.Context) tea.Msg) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		defer cancel()
		return fn(ctx)
	}
}

func loadTasks(c *asana.Client, workspace string, project *asana.Ref, pins []string, seq uint64) tea.Cmd {
	pins = slices.Clone(pins)
	return request(func(ctx context.Context) tea.Msg {
		msg := tasksMsg{seq: seq, project: project}
		var catalog []asana.Ref
		done := make(chan struct{})
		go func() {
			defer close(done)
			if project != nil {
				// Best effort: task loading still works if metadata is unavailable.
				catalog, _ = c.ProjectFields(ctx, project.GID)
			}
		}()
		msg.tasks, msg.err = ticket.List(ctx, c, workspace, gidOf(project))
		<-done
		if msg.err == nil {
			msg.catalog = catalog
			var failed []string
			for _, gid := range pins {
				if slices.ContainsFunc(msg.tasks, func(t asana.Task) bool { return t.GID == gid }) {
					continue
				}
				t, err := c.Task(ctx, gid)
				if err != nil {
					if connectionFailureError(err) {
						msg.pinConnectionErr = err
					} else {
						failed = append(failed, fmt.Sprintf("%s: %v", gid, err))
					}
					continue
				}
				msg.pins = append(msg.pins, t)
			}
			if len(failed) > 0 {
				msg.warning = "loading pinned tickets: " + strings.Join(failed, "; ")
			}
		}
		return msg
	})
}

func loadAgents(cfg config.Agents, seq uint64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), agentRefresh*2)
		defer cancel()
		list, err := agents.Fetch(ctx, cfg.Command, cfg.States)
		if ctx.Err() != nil {
			err = fmt.Errorf("agents command interrupted: %w", ctx.Err())
		}
		return agentsMsg{list: list, err: err, seq: seq}
	}
}

// pollAgents runs the agents command for the current chain.
func (m *Model) pollAgents() tea.Cmd {
	m.agentPolling = true
	return loadAgents(m.deps.Config.Agents, m.agentSeq)
}

// restartAgents polls now in a new chain, which replaces the current one.
func (m *Model) restartAgents() tea.Cmd {
	m.agentSeq++
	return m.pollAgents()
}

// agentTick polls unless polling is paused or slowed while unfocused; the
// chain keeps ticking either way.
func (m *Model) agentTick(msg agentTickMsg) tea.Cmd {
	if msg.seq != m.agentSeq {
		return nil
	}
	if !m.timers.agents.tick(m.now(), m.unfocused) {
		return scheduleAgents(msg.seq)
	}
	return m.pollAgents()
}

// catchUpAgents polls on regaining focus if the normal interval has passed. A
// running poll continues the chain itself.
func (m *Model) catchUpAgents(now time.Time) tea.Cmd {
	if !m.deps.Config.AgentsEnabled() || m.agentPolling || !m.timers.agents.catchUp(now, agentRefresh) {
		return nil
	}
	return m.restartAgents()
}

func scheduleAgents(seq uint64) tea.Cmd {
	return tea.Tick(agentRefresh, func(time.Time) tea.Msg { return agentTickMsg{seq: seq} })
}

func loadProjectFields(c *asana.Client, gid string) tea.Cmd {
	return request(func(ctx context.Context) tea.Msg {
		catalog, err := c.ProjectFields(ctx, gid)
		return projectFieldsMsg{gid: gid, fields: fieldGIDs(catalog), catalog: catalog, err: err}
	})
}

func scheduleDetail(gid string) tea.Cmd {
	return tea.Tick(detailDelay, func(time.Time) tea.Msg { return detailTickMsg{gid: gid} })
}

// loadDetail prevents an older response from replacing newer ticket data.
func (m *Model) loadDetail(gid string) tea.Cmd {
	m.detailSeq++
	seq := m.detailSeq
	if m.detailRequests == nil {
		m.detailRequests = map[string]uint64{}
	}
	m.detailRequests[gid] = seq
	c := m.deps.Client
	return request(func(ctx context.Context) tea.Msg {
		t, err := ticket.Fetch(ctx, c, gid)
		return detailMsg{seq: seq, gid: gid, ticket: t, err: err}
	})
}

func loadProjects(c *asana.Client, workspace string) tea.Cmd {
	return request(func(ctx context.Context) tea.Msg {
		me, err := c.Me(ctx)
		if err != nil {
			return projectsMsg{err: err}
		}
		all, err := c.Projects(ctx, workspace)
		var projects []asana.Project
		for _, p := range all {
			for _, member := range p.Members {
				if member.GID == me.GID {
					projects = append(projects, p)
					break
				}
			}
		}
		return projectsMsg{projects: projects, allProjects: all, err: err}
	})
}

func loadLinkNames(c *asana.Client, gids []string, seq uint64) tea.Cmd {
	return request(func(ctx context.Context) tea.Msg {
		names := make(map[string]string, len(gids))
		for _, gid := range gids {
			p, _ := c.Project(ctx, gid)
			names[gid] = p.Name
		}
		return linkNamesMsg{names: names, seq: seq}
	})
}

// loadCandidates lists the repo picker's paths and, when projectGID is set,
// the ones whose remote matches a git link of that project from links. link
// is set when editing a link from the repo links picker.
func loadCandidates(src config.RepoSource, link *linkTarget, links projectlinks.Provider, projectGID string, seq uint64) tea.Cmd {
	return request(func(ctx context.Context) tea.Msg {
		paths, err := repo.Candidates(ctx, src)
		msg := candidatesMsg{seq: seq, paths: paths, err: err, link: link}
		if projectGID != "" {
			found, err := links.Links(ctx, projectGID)
			msg.suggested, msg.linksErr = repo.Matching(ctx, paths, projectlinks.Values(found, projectlinks.Git)), err
		}
		return msg
	})
}

// loadSections loads a project's sections, or My Tasks' sections when
// project has no gid.
func loadSections(c *asana.Client, workspace string, project asana.Ref, edit *pendingEdit) tea.Cmd {
	return request(func(ctx context.Context) tea.Msg {
		gid := project.GID
		if gid == "" {
			list, err := c.MyTaskList(ctx, workspace)
			if err != nil {
				return sectionsMsg{edit: edit, project: project, err: err}
			}
			gid = list.GID
		}
		sections, err := c.Sections(ctx, gid)
		return sectionsMsg{edit: edit, project: project, sections: sections, err: err}
	})
}

func loadMe(c *asana.Client) tea.Cmd {
	return request(func(ctx context.Context) tea.Msg {
		me, err := c.Me(ctx)
		return meMsg{gid: me.GID, err: err}
	})
}

// loadUsers loads the workspace's users, then opens the user picker when pick.
func loadUsers(c *asana.Client, workspace string, pick bool) tea.Cmd {
	return request(func(ctx context.Context) tea.Msg {
		users, err := c.WorkspaceUsers(ctx, workspace)
		me, _ := c.Me(ctx)
		return usersMsg{users: users, me: me.GID, pick: pick, err: err}
	})
}

// saveEdit runs one write to ticket gid; what names it in the status line.
func saveEdit(gid, what string, write func(context.Context) error) tea.Cmd {
	return request(func(ctx context.Context) tea.Msg {
		return editDoneMsg{gid: gid, what: what, err: write(ctx)}
	})
}

func openURL(url string) tea.Cmd {
	return func() tea.Msg {
		if err := browser.Open(url); err != nil {
			return statusMsg(err.Error())
		}
		return nil
	}
}

func loadImage(c *asana.Client, a asana.Attachment, cols, rows int, cell kitty.CellSize, inTmux bool, seq uint64) tea.Cmd {
	url := ticket.AttachmentURL(a)
	return request(func(ctx context.Context) tea.Msg {
		data, err := fetchImage(ctx, c, a.GID)
		if err != nil {
			return imageMsg{seq: seq, url: url, err: err}
		}
		payload, err := kitty.Encode(data, cols, rows, cell, inTmux)
		return imageMsg{seq: seq, payload: payload, url: url, err: err}
	})
}
