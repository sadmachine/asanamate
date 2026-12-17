# 25: asanamux

> This design records the original in-repo implementation. For current
> installation, configuration, and development, see [asanamux](https://github.com/sadmachine/asanamux).

## Goal

asanamux is a tmux-based TUI for working tickets with coding agents. It keeps
one list of the tickets handed to it, the agent chats under each ticket, and
the stage each ticket is at. It runs each ticket through a structured,
config-driven workflow: chat, review in Hunk, then project-specific finish
steps such as a dev push, a drafted ticket comment, and a merge request.

## Why

- Ticket work is spread across one tmux session per ticket, ccmux, lazygit,
  and Hunk. Keeping track of what is in flight means switching screens.
- There is no reliable answer to "is this ticket done, still in progress, or
  done but not pushed?". asanamux records what it was handed, the stage each
  ticket is at, and what each still needs.
- Many finish steps are the same every time. A fixed process runs them
  instead of doing them by hand.
- Review means working out which repos a ticket touched and which commits to
  read. asanamux knows this and queues the commits for Hunk.
- ccmux lists every running agent together. Ticket agents need their own
  view, separate from ad-hoc agents.

asanamux adds to the current toolkit. asanamate, its actions, and
asana-sessions stay and keep working on their own.

## Goals

- A sidebar listing active tickets, grouped by what needs the user, with each
  ticket's chats and steps underneath.
- A work pane that shows the selected chat, review, or step. Switching tickets
  swaps the pane; agents keep running in the background.
- Several chats per ticket, of different kinds (explore without a worktree,
  fix in the ticket worktree), all listed and reopenable.
- Stages set by the workflow, shown with git facts beside them, and flagged
  when the two disagree.
- A review queue of every ticket commit across every touched repo, opened in
  Hunk, with reviewed commits remembered by SHA.
- Workflows, steps, start options, and integrations defined in config, so the
  Fuse flow is one profile and other repos get their own.
- Periodic cleanup of merged, clean worktrees through a confirm popup.

## Non-goals

- Picking tickets. asanamate (or any tracker tool) stays the picker and hands
  tickets to asanamux.
- Tracking non-ticket agents. ccmux keeps doing that, unchanged.
- Posting comments. asanamux only saves drafts; the user posts them.
- Replacing Hunk, lazygit, or the agent CLIs.

## Anti-goals

- **Coupling to asanamate.** asanamux must build alone and talk to its
  surroundings only through generic, documented command contracts. Nothing in
  asanamux names Asana, Fuse, ops, or ccmux.
- **Hard-coded Fuse logic.** Fuse rules live in a config profile and in the
  existing skills, never in Go code.
- **Duplicated workflow rules.** The dev push stays in the `fuse-dev-push`
  skill; asanamux asks the agent to run it and checks the result.
- **Outward-facing actions without the user.** Pushing, opening merge
  requests, and removing worktrees happen only when the user triggers them.
- **Stage drift.** A stage that says "done" while commits are unpushed is
  flagged, not trusted.

## Constraints

- Lives in the asanamate repository as its own Go module at
  `packages/asanamux` (own `go.mod`), the way `packages/asana-sessions` is its
  own package. It must not import `github.com/sadmachine/asanamate/...`.
  Building it means `cd packages/asanamux && go build ./cmd/asanamux`.
  Splitting it into its own repository later means moving the directory.
- Go with Bubble Tea v2 and Lip Gloss v2, matching asanamate, so the two read
  alike. Small duplication (colors, tmux helpers) is accepted over shared code.
- Runs inside tmux and controls it through the `tmux` CLI.
- Ticket text and comments are untrusted data. Commands are argv arrays with
  placeholders substituted per element; no shell interpolation of ticket data.
  Prompts larger than tmux's command limit (~16 KB) are passed by file, as the
  current helpers do.
- Hunk 0.25+ for the review queue (`hunk show`, `hunk session`).

## Approaches

- **A. Second tool in the asanamate repository (chosen).** Ships and versions
  next to asanamate. The user added a requirement: it is its own module,
  buildable alone, and every interface with asanamate is a generic command
  contract any tool can implement. That gives up direct reuse of asanamate's
  `internal/` packages in exchange for a clean future split.
- **B. Separate repository.** Same contracts, but a second repository and
  release process from day one, with nothing gained over A today.
- **C. Grow the current shell helpers.** Quickest start, but a live sidebar,
  review queue, cleanup picker, and per-ticket state get fragile in shell and
  fzf. Rejected.

## Concepts

- **Ticket**: an external work item handed to asanamux. Has an `id`, `title`,
  `url`, `branch`, `repo` (the main checkout), and a profile.
- **Chat**: one agent session under a ticket. Kinds:
  - `explore`: runs in the main checkout, no branch, no worktree.
  - `fix`: runs in the ticket worktree on the ticket branch.
  A ticket can have any number of chats of either kind. Each chat records its
  tmux pane, provider, session id (once known), kind, and start options.
- **Worktree**: one per ticket, created by the first fix chat and shared by
  later fix chats, so review sees all commits in one place.
- **Touched repos**: the ticket worktree plus the profile's nested repos
  (such as `vendor/imarc/cpa-tech`) that have commits on the ticket branch.
- **Step**: one unit of the workflow (chat, review, agent, command, draft,
  mr). A step is pending, available, running, done, or skipped.
- **Profile**: a config block that matches repos and defines start options,
  nested repos, labels, and the step list.
- **Facts**: values read from git and providers: commit count per repo,
  unpushed count, reviewed count, merge request state.

## Layout

```
 ASANAMUX                       │ 3141 Fix nav overflow
 ── needs you 2 ─────────────── │ update/3141-nav · xplat + society override
 ▾ SSO timeout question    3150 │ review · 3 unpushed · 2 repos
     [ ] fix                    │ ───────────────────────────────
       chats                    │
       ◆ explore · claude idle  │   work pane: the selected chat,
 ▸ Footer links ✎ draft    3122 │   Hunk for the review row,
 ── working 1 ───────────────── │   or a step's output
 ▾ Fix nav overflow        3141 │
     [x] fix                    │
       ◐ claude  working        │
     [ ] review                 │
     [ ] dev push               │
```

- `asanamux` creates or attaches the tmux session `asanamux`: sidebar pane
  (this TUI) on the left, work pane on the right.
- Every chat, Hunk view, and step output runs in its own tmux pane. Panes not
  on screen are parked in a hidden session (`asanamux-park`). Selecting a row
  swaps that row's pane into the work pane with `tmux swap-pane`; the previous
  pane goes back to the park. Processes never restart on a switch.
- Groups, in order: **needs you** (an agent waiting or idle, a step waiting on
  the user, a draft waiting, a stage/fact mismatch), **working**, **done**
  (all steps done, kept until cleanup).
- The ticket row shows its title, then its stage and fact badges, with the
  ticket ID at the right edge (a long ID keeps its first and last three
  characters, such as `122…151`). Expanding it lists the
  visible steps as a checklist (`[ ]` open, `[~]` running, `[x]` done, `[-]`
  skipped, `[!]` failed). Each chat sits under the step whose name matches
  its kind; chats no visible step claims follow under a `chats` label.
- `enter` shows the row in the work pane and moves focus there: a chat (or
  a step's newest chat), a commit in Hunk, a step's pane, or the ticket
  summary. `]`, `[`, and `r` open commits but keep focus in the sidebar.
- Glyphs come in three sets, as in asanamate: `symbols = "nerd"` (opt-in,
  needs a Nerd Font), `unicode`, and `ascii`, each falling back to the next
  for anything it does not set. Unset, the set is `unicode` on a UTF-8
  locale, else `ascii`. The layout above uses brackets for readability.
- Keys (defaults, configurable): `enter` show row, `c` new chat, `n` run next
  available step, `x` mark step done or skipped, `r` review, `space` mark the
  reviewed commit, `N` send a review note, `d` dismiss draft badge, `K`
  cleanup now, `A` archive a ticket by hand (see Cleanup), `R` reload, `?`
  list every key, `q` detach. The footer shows the configured keys of the most useful
  actions for the selected row.
- A row with no process of its own (a pending step, a ticket header) shows a
  summary pane run by `asanamux summary <id>`: ticket title and URL, branch,
  worktree, touched repos with facts, and step list with the merge requests
  each step opened. Summary panes carry the tmux pane option
  `@asanamux-summary`, and one swapped out of view is closed, so hidden
  summaries do not keep reading git, even those a restarted sidebar did not
  open.
- `R` reloads after an upgrade or a config edit. The sidebar runs
  `asanamux check` with the binary now on disk and, when it passes, closes
  parked summaries, restarts the summary on screen, and replaces itself with
  a fresh `asanamux ui`. Chats, steps, and Hunk windows keep running. When
  the check fails, the sidebar stays and shows the error.
- An agent in state `waiting` puts its ticket under "needs you", even while
  a step runs. Otherwise a `working` agent or a running step counts as
  working, and an `idle` or `completed` agent leaves the ticket under "needs
  you" while steps remain.

## Ticket intake

```
asanamux add --id <id> --title <title> --url <url> --branch <branch> \
  --repo <path> [--context-file <markdown>]
```

- Idempotent on `id`: a second call updates fields and focuses the ticket.
- The user's asanamate gets a new action (user config, not asanamate code)
  bound to a key such as `m`, running
  `asanamux add --id "$ASANAMATE_GID" --title ... --branch "$ASANAMATE_BRANCH" --repo "$ASANAMATE_REPO" --context-file "$ASANAMATE_TICKET_MD"`.
- Any other tool can call `asanamux add` the same way.

## Starting a chat

The `c` dialog asks for:

- kind: `explore` or `fix`
- provider: from `agent.providers` (remembered)
- extra context (free text)
- include the handoff note, when one exists for this ticket
- the profile's start options (for Fuse: "Update local database?")

asanamux then:

1. For `fix`, resolves or creates the ticket worktree with the configured
   `workspace.create` command (prints the worktree path).
2. Builds the prompt file: extra context, then fresh ticket text from the
   `ticket.show` command, then the handoff note if chosen, then the profile's
   prompt, the prompt fragments of the chosen start options, and the
   `prompt` of the chat step named after the chat's kind.
3. Opens a pane in the chat's directory running the provider's command with
   the prompt, with env `ASANAMUX_TICKET_ID`, `ASANAMUX_BRANCH`,
   `ASANAMUX_WORKTREE`, `ASANAMUX_HANDOFF_FILE`, plus the profile's `env`
   (the Fuse profile sets `ASANA_SESSIONS_TASK` so asana-sessions links the
   conversation).

**Handoff note.** The agent writes it on request to the path in
`$ASANAMUX_HANDOFF_FILE` (one Markdown file per ticket, last write wins). A
small skill or prompt line tells agents how. The fix agent's default context
is the ticket plus its comments; the note is optional.

## Stages and facts

- A ticket's **stage** is its first step that is not done or skipped.
- Steps run only when the user triggers them (`n` or `enter`), except steps
  marked `auto = true` in config. None of the Fuse steps are auto.
- Steps become available by condition:
  - `review`: the ticket has at least one commit in a touched repo.
  - `mr`: every touched repo's branch is pushed.
  - others: the previous step is done or skipped, unless `after` says
    otherwise.
- Explore-only tickets never show review or later steps until a commit exists.
- **Facts** refresh on an interval and after each step: commits ahead of the
  profile's `base` per touched repo, unpushed commits, reviewed count, new
  commits since review, merge request state.
- **Mismatches** go to "needs you" with a reason, for example: all steps done
  but commits unpushed; review done but new commits since.

## Touched repos and review

- Touched repos are the ticket worktree root and each `profile.repos` path
  inside it (relative paths, globs allowed) where the ticket branch exists and
  has commits ahead of `profile.base` (default `origin/HEAD`).
- The review queue lists every commit, oldest first per repo, with repo label,
  short SHA, subject, and reviewed mark. Reviewed SHAs are stored per ticket.
  The queue renders in the sidebar, nested under the ticket's `review` row;
  `]` and `[` move between commits and `space` marks one reviewed.
- Opening a commit starts one Hunk pane per ticket (`hunk show <sha>` in that
  repo). Moving to another commit reloads it with
  `hunk session reload <session> -- show <sha>` instead of restarting. The
  session is the one `hunk session list --json` reports in that tmux pane,
  since `--repo` cannot choose between two windows on one repo. After a
  sidebar restart, a Hunk window still open on the repo is reused.
- **Review note (`N`).** Reads `hunk session context <session> --json` and
  the session source to get repo, commit, file, and line. Asks for one line,
  then pastes `Review: <repo> <sha> <file>:<line> — <note>` into the ticket's
  latest fix chat with `tmux load-buffer` and `paste-buffer -p`, without
  pressing Enter.

## Step types

| Type | What it does | Done when |
|---|---|---|
| `chat` | Placeholder for "an agent is working"; its optional `prompt` is added to every chat of the same name (`fix`, `explore`) | user marks it |
| `review` | The review queue above | every commit reviewed |
| `agent` | Pastes `prompt` into the latest fix chat and presses Enter | `check` exits 0 |
| `command` | Runs `run` in a new pane in the worktree | `run` exits 0 |
| `draft` | Asks the latest chat to write a comment to `$ASANAMUX_DRAFT_FILE`, then pipes it to `comment.draft` | the draft command exits 0 |
| `mr` | Target picker, then `mr.create` once per touched repo | the provider reports every saved URL closed or merged |
| `check` | Run `check` without a pane or agent | exit 0 completes, 1 retries each minute, errors retry each minute for automatic checks and fail manual checks |

Every step command gets env: `ASANAMUX_TICKET_ID`, `ASANAMUX_BRANCH`,
`ASANAMUX_WORKTREE`, `ASANAMUX_REPOS` (newline-separated touched repo paths),
`ASANAMUX_LABELS` (see below), and for `mr` `ASANAMUX_TARGET`.

**Labels.** `profile.labels` maps paths to words. The ticket's label is built
from the touched repos: for the Fuse profile, `vendor/imarc/*` gives `xplat`,
the root gives `society`, both give `xplat + society override`. Labels show on
the ticket row and are substituted into prompts as `{labels}`.

**Draft notification.** After a draft is saved, the ticket shows `✎ draft`
and moves to "needs you". When `comment.draft_exists` is set, the badge clears
on its own once the draft is gone (posted or discarded in asanamate);
otherwise the user dismisses it with `d`.

**No live chat.** When an `agent` or `draft` step has no running fix chat to
send to, asanamux starts a new fix chat with the step's prompt instead.

## Cleanup

- Every `cleanup.interval` (default `1h`) and on `K`, asanamux finds tickets
  whose worktree is clean (`git status --porcelain` prints nothing in every
  touched repo) and whose branch is merged into `cleanup.merged_into`
  (`origin/release` for Fuse) in every touched repo, after a fetch. A merge
  request reported merged by the `pull_requests` provider also counts
  for squash merges unless a `check` names that MR in `after`. In that
  case cleanup requires confirmed closure, completed or skipped checks,
  and Git ancestry. The branch must also have moved since it was
  created (its tip differs from the oldest entry in its reflog), or have a
  merged request, in at least one repo: a new branch with no commits already
  sits inside `cleanup.merged_into`, but holds no work yet.
- Candidates open in a popup, all selected. `space` toggles one, `a` toggles
  all, `enter` removes, `esc` postpones until the next interval.
- Removing runs `workspace.remove` (default `git worktree remove <path>`,
  never `--force`). Failures are listed and the ticket stays.
- asanamux never deletes branches, local or remote. Branch cleanup belongs to
  the rec process.
- Removed tickets are archived out of the sidebar.
- **Manual archive (`A`).** Asks first, naming how many running chats and
  steps it closes, then archives the ticket. When the ticket has a
  worktree that passes the same check (clean, and its branch merged into
  `cleanup.merged_into` in every touched repo), asanamux also removes the
  worktree with `workspace.remove`. Otherwise the worktree stays and the
  archive message says why.

## External contracts

All are argv arrays in config. Placeholders `{id}`, `{branch}`, `{target}`,
`{path}`, `{session_id}` are substituted per element.

| Key | Purpose | Input | Output | User's setup |
|---|---|---|---|---|
| `ticket.show` | Fresh ticket text and comments | none | Markdown on stdout | `["asanamate","show","--format","md","{id}"]` |
| `comment.draft` | Save a comment draft | Markdown on stdin | exit 0; non-zero when a draft already exists | `["asanamate","draft","{id}","-"]` (new, see below) |
| `comment.draft_exists` (optional) | Is a draft still waiting? | none | exit 0 yes, 1 no | `["asanamate","draft","--exists","{id}"]` (new) |
| `agents.command` | Agent state | none | asanamate's agent source line format (`docs/extensions.md`, "Agent sources") | `["asanamate-ccmux"]` |
| `pull_requests.commands` | Merge request state for facts and cleanup | asanamate's pull request lookup JSON | same protocol's reply | `["asanamate-gitlab"]` |
| `mr` step `create` | Open a merge request | none, cwd is the repo | exit 0, URL on stdout | `["glab","mr","create","--source-branch","{branch}","--target-branch","{target}","--fill","--yes"]` |
| `workspace.create` | Resolve or create the ticket worktree | none | worktree path on stdout | `["python3","~/.config/asanamate/helpers/agent-worktree.py","{branch}"]` with `ASANAMATE_REPO` env |
| `workspace.remove` | Remove a worktree | none | exit 0 | default `git worktree remove {path}` |
| `agent.providers.<name>.command` / `.resume` | Start or resume an agent | prompt as last argument | runs in the pane | `["caveman","claude"]`, `["caveman","claude","--resume","{session_id}"]` |

asanamux reuses asanamate's agent-source and pull-request protocols as
documented, so existing adapters work unchanged. Chats are matched to agent
rows by tmux pane (the row's `target`) when available, else by path and
branch. A matched row's `session_id` is stored so a stopped chat can resume.

## Config sketch

`$XDG_CONFIG_HOME/asanamux/config.toml`:

```toml
[ticket]
show = ["asanamate", "show", "--format", "md", "{id}"]

[comment]
draft = ["asanamate", "draft", "{id}", "-"]

[agents]
command = ["asanamate-ccmux"]

[agent.providers.claude]
command = ["caveman", "claude"]
resume = ["caveman", "claude", "--resume", "{session_id}"]

[agent.providers.codex]
command = ["caveman", "codex"]
resume = ["caveman", "codex", "resume", "{session_id}"]

[workspace]
create = ["python3", "~/.config/asanamate/helpers/agent-worktree.py", "{branch}"]

[cleanup]
interval = "1h"
merged_into = "origin/release"

[[profiles]]
name = "fuse"
match = ["jq", "-e", '.require | has("imarc/cpa-tech")', "composer.json"]
base = "origin/release"
repos = ["vendor/imarc/cpa-tech", "vendor/imarc/inkwell"]
env = { ASANA_SESSIONS_TASK = "{id}" }
prompt = "This is a Fuse site. Base any new branch ... on freshly fetched origin/release ..."

[[profiles.labels]]
path = "."
label = "society"

[[profiles.labels]]
path = "vendor/imarc/*"
label = "xplat"

[[profiles.options]]
id = "update_db"
label = "Update local database?"
default = false
prompt = "After creating the branch, run `ops sync-db --full --env=prod && ops hiraeth iwmigrate:migrate --no-interaction --allow-no-migration`."

[[profiles.steps]]
type = "chat"
name = "fix"

[[profiles.steps]]
type = "review"

[[profiles.steps]]
type = "agent"
name = "dev push"
prompt = "Use the fuse-dev-push skill to push this ticket branch to dev in each touched repository."
check = ["sh", "-c", 'for r in $ASANAMUX_REPOS; do git -C "$r" fetch -q origin dev && git -C "$r" merge-base --is-ancestor "$ASANAMUX_BRANCH" origin/dev || exit 1; done']

[[profiles.steps]]
type = "draft"
name = "ticket comment"
prompt = """Use the writing-asana-comments skill. Write the comment to $ASANAMUX_DRAFT_FILE, do not post it.
Order: @mention the PM from the ticket thread; say it is on dev and branch; say this is a {labels} change;
state the problem and solution only if no earlier comment already did; end with follow-ups for the am.net or society team."""

[[profiles.steps]]
type = "mr"
targets = ["next", "release", "testing", "dev"]
create = ["glab", "mr", "create", "--source-branch", "{branch}", "--target-branch", "{target}", "--fill", "--yes"]

[[profiles]]
name = "default"
steps = [{ type = "chat", name = "fix" }, { type = "review" }, { type = "mr", targets = ["main"] }]
```

The [Fuse example](https://github.com/sadmachine/asanamux/blob/main/examples/config.toml) adds an
automatic `check` named `release` after `mr`. Its script checks the fetched
release branch in every touched repo and every repo linked by the MR.

Profiles match in order; the first whose `match` command exits 0 in the
ticket's repo wins. A profile without `match` always matches.

## asanamate changes

- **New `asanamate draft <gid> <text | ->`.** Saves a comment draft for the
  ticket through `internal/drafts` (`OpenComment` / `Save`), the same store
  the comment box's `save_draft` uses, so the reader shows it like any draft.
  It never posts and writes nothing to Asana, so it needs no `--yes`. Drafts
  are one per ticket: when one exists (`HasComment`), it refuses and exits
  non-zero rather than overwrite the user's text.
- **New `asanamate draft --exists <gid>`.** Exits 0 when a draft is saved for
  the ticket, 1 when not. Not a breaking change.
- **New action in the user's config** (not shipped code) calling
  `asanamux add`.
- No other asanamate change. asanamate does not know asanamux exists.

## State

`$XDG_STATE_HOME/asanamux/state.json`, written atomically: tickets, chats
(kind, provider, pane id, session id, options), step states, reviewed SHAs,
draft badge, archived tickets. Handoff notes and prompt and draft files live
under `$XDG_STATE_HOME/asanamux/tickets/<id>/` with mode 0700.

After a tmux server restart, panes are gone. Chats with a stored session id
show "stopped" and resume with `agent.providers.<name>.resume`; chats without
one show "ended".

## Out of scope for v1

- Batch review notes from Hunk user comments sent to the fix chat at the end
  of review (Hunk's `session comment list --type user`). Add after v1 once
  confirmed that Hunk's TUI creates user comments.
- Showing asanamux stage inside asanamate's list.
- Filtering ticket agents out of ccmux.
- A ticket picker inside asanamux.

## Decided by the user

- Separate tool, tmux-based, sidebar plus a swapped work pane.
- Several chats per ticket; explore chats without a worktree; chat start asks
  about worktree, branch, and database sync.
- Stage model: workflow steps plus git facts, mismatches flagged.
- Fix chats start from ticket plus comments, with an optional handoff note.
- Review: commit by commit in Hunk across all touched repos; an easy way to
  point the agent at a commit and file without copy and paste.
- Dev push: the agent runs the `fuse-dev-push` skill (including the package
  composer follow-up); asanamux checks the result.
- Ticket comment: drafted with `writing-asana-comments` in the given order,
  saved as an asanamate draft, never posted, with a visible notification.
- Merge request target picker: `next` (default), `release`, `testing`, `dev`.
- Cleanup: periodic popup of clean worktrees merged into `release`, all
  selected by default.
- One merge request per touched repo, all to the chosen target (an xplat
  change with a society override opens one in cpa-tech and one in the
  society repo).
- Manual archive removes the worktree when it is clean and merged into
  `release`; asanamux never deletes branches (rec handles them).
- Lives in the asanamate repo, builds on its own, generic contracts only.
- Workflows are config-driven.

## Calls made in this design (check these)

- Own Go module at `packages/asanamux`, Bubble Tea v2.
- Panes parked in a hidden `asanamux-park` session and swapped in.
- `asanamux add` as the intake contract; asanamate hands over through a user
  action.
- One worktree per ticket, shared by fix chats.
- Touched repos come from an explicit `profile.repos` list, not a filesystem
  scan.
- xplat/society labels derived from touched repos by path rules.
- Agent picks the @mention from the ticket thread.
- Draft badge clears through an optional `comment.draft_exists` contract, else
  by hand; `asanamate draft` refuses to overwrite an existing draft.
- With no live fix chat, `agent` and `draft` steps start a new fix chat.
- Steps never run without a user trigger unless `auto = true`.
- MR merged state counts as merged for squash merges.
- Reuse asanamate's agent-source and pull-request protocols instead of new
  ones.

## Left to the builder

- Exact key bindings beyond the defaults above, colors, and spacing.
- Fact refresh interval and fetch throttling.
- How prompts are pasted for very long text (file reference versus paste).
- Internal package layout inside `packages/asanamux`.
