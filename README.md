# asanamate

An Asana client for the terminal, built for the Asana work you do every day:
read your tickets, update them, and create new ones without leaving the
keyboard. It fits the way you already use your terminal, full screen or in a
tmux pane, sidebar, or popup ([Layout](#layout), [tmux](#tmux)). Your own
commands extend it, and its CLI offers every write the TUI makes, so scripts
and coding agents can do what you can. macOS and Linux only.

## What it does

- **Browse** My Tasks or any project: filter, group, sort, pin tickets, and
  save views. See [Filtering](#filtering).
- **Read** a ticket's fields, description, subtasks, comments, reactions,
  activity, and attachments, with images inline in kitty-graphics terminals. See
  [Layout](#layout).
- **Edit** a ticket: change its title or description, comment (with images),
  move it to a section, assign or unassign it, set its start date, due date, or
  a custom field, add or remove projects, and mark it complete or reopen it.
  Edit or delete your comments, or react with an emoji. See [Keys](#keys).
- **Create** a ticket in a project or My Tasks, or a subtask. See
  [Keys](#keys).
- **Script** every edit and create from the CLI: `asanamate title`, `description`,
  `comment`, `edit-comment`, `delete-comment`, `move`,
  `field`, `assign`, `due`, `start`, `project`, `complete`, `react`, `create`, and
  `batch` for several changes with one confirmation. See
  [Writing back to Asana](#writing-back-to-asana).
- **Act** on a ticket: run your own commands with the ticket as context, such
  as starting a coding agent in its repo. See [Actions](#actions).
- **Automate** with hooks: open a prompt or run an action when you open,
  assign, or complete a ticket, or when new activity arrives. See
  [Hooks](#hooks).
- **Discover extensions**: browse optional integrations, setup guides and local
  checks from Settings & tools or `asanamate extensions`. See [Extensions](#extensions).
- **Show agents** (optional): coding agents running in ccmux or any other tool
  appear next to their tickets. See [Agents](#agents-optional).
- **Resume conversations** (optional): find a ticket's saved Claude Code and
  Codex conversations, including archived ones, next to its running agents
  (`w`), and resume one in the terminal or switch to it when it is running.
  See [Conversations](#conversations-optional).
- **Track time** (optional): log time to Harvest from a ticket. See
  [Time tracking](#time-tracking-optional).
- **Suggest links** (optional): preselect each project's repo and Harvest
  project from a command you configure, such as imarc's Hub. See
  [Project links](#project-links-optional).
- **Track pull requests** (optional): see each ticket's GitHub pull requests
  or GitLab merge requests, with their checks and reviews, in the reader, and
  filter and group by them. See [Pull requests](#pull-requests-optional).
- **Follow a feed** at a glance: a panel under the list shows today's related
  Asana activity, agent state changes, unpushed git work on ticket branches,
  and lines from any feed command, such as Harvest time entries. See
  [Feed panel](#feed-panel).

**Extending asanamate.** External commands plug in at eight points:
[actions](docs/extensions.md#actions),
[agent sources](docs/extensions.md#agent-sources),
[conversation history](docs/extensions.md#conversation-history),
[time tracking providers](docs/extensions.md#time-tracking),
[repo sources](docs/extensions.md#repo-sources),
[project links](docs/extensions.md#project-links),
[feeds](docs/extensions.md#feeds), and
[pull requests](docs/extensions.md#pull-requests).
[docs/extensions.md](docs/extensions.md) documents each protocol.

**Left to Asana.** asanamate does not delete tickets, set tags,
followers, or dependencies, or create or change projects and sections.

**Early release.** asanamate is pre-1.0: expect breaking changes, including to
config keys, before 1.0. Release notes call out each one.

## Install

asanamate needs macOS or Linux on amd64 or arm64, a terminal, an Asana account
with a personal access token, and network access. Everything else is optional;
see [Optional features](#optional-features).

### Release archive

Each [GitHub release](https://github.com/sadmachine/asanamate/releases) has an
archive per system, `asanamate_<os>_<arch>.tar.gz`, and `checksums.txt`. Set
`version` to the release you want; the rest detects your system:

```sh
version=vX.Y.Z
os=$(uname -s | tr '[:upper:]' '[:lower:]')   # darwin or linux
arch=$(uname -m); case $arch in x86_64) arch=amd64 ;; aarch64) arch=arm64 ;; esac
archive=asanamate_${os}_${arch}.tar.gz
base=https://github.com/sadmachine/asanamate/releases/download/$version
curl -fL -O "$base/$archive" -O "$base/checksums.txt"
grep " $archive\$" checksums.txt | sha256sum -c   # macOS: shasum -a 256 -c
tar -xzf "$archive" asanamate asanamate-hrvst asanamate-ccmux asanamate-github asanamate-gitlab themes install-themes.sh
mkdir -p ~/.local/bin && mv asanamate asanamate-hrvst asanamate-ccmux asanamate-github asanamate-gitlab ~/.local/bin/
sh ./install-themes.sh
asanamate version
```

Normal installation includes four adapter binaries: `asanamate-hrvst`, the Harvest
provider for [Time tracking](#time-tracking-optional), `asanamate-ccmux`,
the ccmux adapter for [Agents](#agents-optional), and `asanamate-github` and
`asanamate-gitlab`, the providers for [Pull requests](#pull-requests-optional). Installing adapters does not
enable integrations, authenticate them, or install external dependencies.
Run `asanamate extensions` or open **Settings & tools > Extensions** for guided setup.

If `asanamate version` is not found, add `~/.local/bin` to your `PATH` in your
shell's startup file (`~/.zshrc`, `~/.bashrc`), then open a new shell:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

On macOS, files downloaded with `curl` run as is. The binary is not notarized,
so if you downloaded the archive with a browser, macOS blocks it; clear the
quarantine flag once:

```sh
xattr -d com.apple.quarantine ~/.local/bin/asanamate
xattr -d com.apple.quarantine ~/.local/bin/asanamate-hrvst
xattr -d com.apple.quarantine ~/.local/bin/asanamate-ccmux
xattr -d com.apple.quarantine ~/.local/bin/asanamate-github
xattr -d com.apple.quarantine ~/.local/bin/asanamate-gitlab
```

### From source

Needs Go 1.26 or later. Install from a checkout so the standard theme files
are available alongside the binaries:

```sh
git clone https://github.com/sadmachine/asanamate.git
cd asanamate
sh ./install.sh
```

This installs `asanamate` and the standard themes to `$(go env GOBIN)`, else
`$(go env GOPATH)/bin` (usually `~/go/bin`); add that directory to your `PATH`
as above. It updates extensions that are already installed (`asanamate-hrvst`,
`asanamate-ccmux`, `asanamate-github`, `asanamate-gitlab`, and an
`asana-sessions` installed into `~/.local`) and lists
the others with the `asanamate extensions <id>` guide for each. Run
`sh ./install.sh --interactive` to choose which extensions to install;
`asana-sessions` needs Node 22 or later and npm, and choosing it also runs
`asana-sessions setup` for the optional Claude and Codex plugins. Updates
refresh plugins you already registered.

### Upgrade and uninstall

Upgrade the way you installed: replace the binary with a newer archive, or
rerun `sh ./install.sh` from an updated checkout. Archive installs run
`sh ./install-themes.sh` to add any new themes; existing theme files are never
overwritten. To take a preset's newer version, such as its background, delete
its file from `~/.config/asanamate/themes` first. Upgrades
never touch your config, actions, or state. See [Upgrading](#upgrading) for each
release's steps.

To uninstall, delete the binaries (`asanamate`, `asanamate-hrvst`,
`asanamate-ccmux`, `asanamate-github`, and `asanamate-gitlab`). Your
files stay until you delete them yourself: the config and actions in
`~/.config/asanamate`, the state, ticket exports, and logs in
`~/.local/state/asanamate`, and the Codex hook, if you added it, in
`~/.codex/hooks.json`.

## Setup

1. Create a personal access token at <https://app.asana.com/0/my-apps> and
   put it in `ASANA_ACCESS_TOKEN` (see [Token](#token)).
2. Run `asanamate setup`. It checks the token, asks for your workspace and, optionally, the
   directory that holds your git repositories (`-` skips it), and writes
   `~/.config/asanamate/config.toml` with every default explained, plus
   inactive pager and Claude example actions in
   `~/.config/asanamate/actions/`. Rename one to `.toml` to enable it (see
   [Actions](#actions)). Rerunning setup asks before replacing an existing
   config and saves the old one as a timestamped `.bak` beside it.
3. Run `asanamate`. `asanamate doctor` checks the setup if something fails.

Discover optional integrations with `asanamate extensions` or **Settings & tools > Extensions**
(`,`, then `o`). No extension is required for core setup.

### Token

asanamate reads the token only from `ASANA_ACCESS_TOKEN` and never writes it
to a file or edits your shell files.

- For the current shell only: `export ASANA_ACCESS_TOKEN=...`
- For every new shell: add that line to your shell's startup file
  (`~/.zshrc`, `~/.bashrc`), or load the token there from a password manager.
- tmux keeps the environment it started with, so panes and popups of a tmux
  server started before you set the token lack it. Copy it in with
  `tmux set-environment -g ASANA_ACCESS_TOKEN "$ASANA_ACCESS_TOKEN"`, or restart
  tmux. Other launchers, such as desktop shortcuts, need it in their own
  environment the same way.

### Optional features

Browsing needs none of these. Each one affects only its own feature.
`asanamate doctor` reports what it can check, as the `doctor` row column
shows; see [Troubleshooting](#troubleshooting) for what its results prove.

| Feature | Needs | Turn on | Turn off | `doctor` row | Without it |
|---|---|---|---|---|---|
| Pager action (`v`) | `$PAGER`, else `less` (your package manager) | rename `actions/pager.toml.example` to `pager.toml` | delete `actions/pager.toml` | `pager` | read tickets in asanamate's own reader |
| `asanamate config` | `$VISUAL` or `$EDITOR`, else `vi` | set `$EDITOR` | not needed | `editor` | edit `config.toml` directly |
| Repo actions, agent branch matching | [git](https://git-scm.com/downloads) | install git | not needed | `git` | browsing works; repo actions report that git is missing |
| Repo picker | a directory of clones | `repo_source.root` or `repo_source.command` | leave both empty | `repo_source` | type a repo path when an action asks |
| Open in browser (`o`, `f`) | macOS `open`; Linux [xdg-utils](https://www.freedesktop.org/wiki/Software/xdg-utils/) and a desktop browser | always on | not needed | `browser` | the status line shows the error and the URL to copy |
| Copy link or comment (`c`, `y`) | terminal OSC 52 support; in tmux, `set -g set-clipboard on` | always on | not needed | not checked | nothing is copied; asanamate cannot detect this |
| Paste image into comment (`alt+v`) | macOS `osascript` (built in); Linux `wl-clipboard` (Wayland) or `xclip` (X11). On macOS the terminal must send Option as Alt (kitty `macos_option_as_alt`, Ghostty `macos-option-as-alt`, iTerm2 "Esc+") | always on | not needed | not checked | the comment box shows why; type the image's Markdown yourself |
| System file dialog (comment **Files**) | macOS `osascript` (built in), outside SSH; Linux a desktop session with `zenity` or `kdialog` | always on | not needed | not checked | the Files menu hides it; search files or drop them on the terminal |
| Paste into input (`Ctrl+V`) | macOS `pbpaste`; Linux `xclip` or `xsel` (X11) or `wl-clipboard` (Wayland) | always on | not needed | not checked | the input shows why, and your terminal's paste still works |
| Agent status | an agents command, such as `asanamate-ccmux` for ccmux; see [Agents](#agents-optional) | `agents.command` | remove `[agents]` keys | `agents` | off |
| Conversations | the [asana-sessions](packages/asana-sessions/README.md) package (Node 22+); see [Conversations](#conversations-optional) | `[conversations]` | remove `[conversations]` keys | `conversations` (shown only when on) | the `w` modal lists running agents only |
| Time tracking | `asanamate-hrvst` and a Harvest personal access token, or your own provider; see [Time tracking](#time-tracking-optional) | `[time_tracking]` | remove `[time_tracking]` keys | `time_tracking`, `extension harvest` (local check) | off |
| Pull requests | `asanamate-github` with [gh](https://cli.github.com), `asanamate-gitlab` with [glab](https://gitlab.com/gitlab-org/cli), or your own provider; see [Pull requests](#pull-requests-optional) | `pull_requests.commands` | remove its command from `pull_requests.commands` | `pull_requests`, `extension github`, `extension gitlab` (local check) | no pull requests; `pr:`, `checks:`, and `review:` match nothing |
| Project link suggestions | a project links command, such as imarc's `asanamate-hub`; see [Project links](#project-links-optional) | `project_links.command` | remove `project_links.command` | `project_links`, `extension hub` (local check) | no suggestions |
| Relative dates (`tomorrow`, `+1 day`) | GNU `date`; on macOS, `gdate` from `brew install coreutils` | install it | not needed | not checked | type dates as `YYYY-MM-DD` |
| Inline images | a kitty-graphics terminal ([kitty](https://sw.kovidgoyal.net/kitty/), [Ghostty](https://ghostty.org)); in tmux, `set -g allow-passthrough on` | `images.mode = "auto"` (default) | `images.mode = "off"` | not checked | links shown instead |
| Nerd Font symbols | a [Nerd Font](https://www.nerdfonts.com) | `symbols = "nerd"` | `symbols = "unicode"` or `"ascii"` | not checked | unicode or ascii symbols |
| Follow OS reduced motion | macOS `defaults`; GNOME `gsettings` | leave `reduced_motion` unset | set `reduced_motion` | not checked | set `reduced_motion` yourself |

Run `asanamate doctor` after turning a feature on: its row reads `ok` when the
tools it needs are on your `PATH`, and the `warning` text names what is
missing. `ok` means the tool is present, not that it works: a browser opener
can still fail without a desktop session, and an editor with bad arguments.

Actions you write run your own commands; installing what they use is up to you.

`asanamate config` opens the config file in `$VISUAL` or `$EDITOR` (falling
back to `vi`) and reports any errors in it after you save.

`asanamate config update` rewrites the config from the current template so it
picks up new settings and comments, keeping every value you set. The previous
file is saved beside it as a timestamped backup, such as
`config.toml.2026-10-06--14-30-05.bak`; copy any comments of your own back
from it.
Actions live in their own files, so updates never touch them.

## Extensions

Run `asanamate extensions` to see every shipped integration and its local status,
or open **Settings & tools > Extensions** (`,`, then `o`). Both use the same catalog:

- `asanamate extensions harvest`: [Harvest time tracking](#time-tracking-optional)
  and [today's feed](#feed-panel), configured independently.
- `asanamate extensions ccmux`: [coding agent status](#agents-optional).
- `asanamate extensions github` and `asanamate extensions gitlab`:
  [pull requests](#pull-requests-optional) from GitHub (`gh`) and GitLab
  (`glab`), configured together in `pull_requests.commands`.
- `asanamate extensions hub`: [imarc project links](#project-links-optional).
  Hub is private and requires imarc access.
- `asanamate extensions asana-sessions`: [conversation history](#conversations-optional).
  The standalone helper is installed separately; automatic-linking plugins
  are optional and have their own setup and trust steps.
- `asanamate extensions actions`: the action builder and
  [custom extension commands](docs/extensions.md).

`asanamate addons` remains a compatibility alias. New instructions use
`extensions`; no existing command or configuration needs to be renamed.

To work tickets with coding agents in a guided tmux workflow (chats per
ticket, commit-by-commit review in Hunk, merge requests, and worktree
cleanup), see [asanamux](https://github.com/sadmachine/asanamux).
Install its CLI separately. The optional tmux plugin opens it with a
keybinding. Asanamux calls `asanamate show` and `asanamate draft` through
configured commands.

Each entry names its implemented contracts, transport, protocol version,
required/optional operations, configuration keys, and reference links.
Harvest implements Time tracking and Feeds independently. Its Harvest API
version is separate from either asanamate contract version. **Build your own
extension** opens the [implementation guide](docs/extensions.md#implementing-an-extension),
including a hypothetical Clockify replacement. Custom providers need no
catalog registration. Conversation discovery and foreground opening are
separate contracts, distinct from running-agent status.

Contract links use the installed core release when known; development builds
label their default-branch fallback. Essential summaries work offline, and
release archives include `docs/extensions.md` for a full offline reference.

Each guide includes requirements, exact commands, configuration examples,
first use, and removal. `asanamate extensions check <id>` explicitly runs the
documented, bounded local checks; failed checks exit nonzero. Installed,
configured, local check passed, and connection unverified are separate states.
Local credential checks do not prove live authentication. `doctor` reuses
these checks for recognized configured extensions; optional failures are warnings.
Custom commands retain their existing doctor behavior.

Listing and guides need no Asana token or core config and never run providers.
Invalid existing config remains visible alongside the guides. In TUI details,
scroll with the picker navigation keys and press Enter for Recheck, copy,
guide URL, contract references, implementation guide, config editor, or
supported provider setup. The conversation entry also offers detailed helper
diagnostics; optional linking setup remains separate from history. Setup
displays its command and resolved executable before running in the foreground. Cancel
returns to details. If clipboard or browser access fails, the text and URL
remain available; the CLI prints the same guide for copying yourself.

Extension settings stay in their existing files. Examples are never merged
automatically. Hand edits require restarting asanamate; extension details inspect
saved config, which can differ from the current session's active config.
Arbitrary providers remain supported without catalog registration. Clipboard,
images, and terminal features remain under [Optional features](#optional-features).

## Layout

At 100 columns and wider, the ticket list and the reader sit side by side in
bordered panels; the focused one has an accent-colored border. The list widens
to fit full ticket titles, but leaves the reader at least 80 columns and cuts
titles that no longer fit. At 160 columns
and wider, a Places panel on the left lists where you can go: [Now](#now), My Tasks,
Activity, your recent saved views, and recent projects. Press `0`, move with
`j`/`k`, and open one with `enter`. How the open place is grouped, sorted, or
filtered shows in the bottom bar and changes with `b`, `B`, and `/`. Press `Z` to show or hide this panel independently of the reader.
It hides automatically below 160 columns. In a reader at least 90 columns wide,
the cards view puts the agents and subtasks beside the details card. Each
subtask row shows its schedule and assignee, and `j`/`k` select each subtask,
Blocked by, and Blocking row: `enter` opens that ticket, `x` completes or
reopens it. A subtask shows its parent on a line above its title, which
`enter` opens. In the list, a marker leads a subtask's title (a puzzle piece
with `symbols = "nerd"`), and its parent's name shows after an `↑` on the right
of the row when there is room. The cards view's Comments and All tabs show the ticket's comments, or its whole activity
with system changes such as assignment and due dates on faint lines between the
comments; `enter` on the tabs switches them, and the choice holds until you
quit. The markdown view always shows the whole activity. In narrower terminals the list
fills the screen and `enter` opens the reader in its place.

The streamlined view shows the same ticket with less chrome: the built-in
fields sit in rows of short chips under the title, each led by its label (or
its icon with `symbols = "nerd"`) and set apart by dots, and custom fields
keep their labels in rows under a Fields rule, with a long value on a row of
its own. While you select a built-in field, they stack one to a row, each
led by its icon and its full label, with their values lined up, and fold
back into chips when you move on. Custom fields stack the same way while you
select one; empty ones stay hidden until you show them. Agents and
subtasks sit side by side when the reader is wide enough for both. Every row
you can select in the cards view is there in the same order and edits the
same way, so `j`/`k`, `enter`, and the jump menu work alike in both, and
what this README says of the cards view holds for the streamlined view too.
`v` steps through cards, streamlined, and markdown.

When you open a My Tasks ticket you have viewed before, a **Since you
looked** card above its description lists, oldest first, the comments and
changes others made since then. Those entries move out of the activity below,
so nothing shows twice, and a comment there works as it does anywhere. The
card holds still while you read, automatic refreshes included. `M` clears it,
which returns its entries to their places in the activity. `r` clears it too,
then reloads, so the card lists only what that reload brought in. It starts
over on your next visit; a visit with nothing new shows no card, and neither
does your first view of a ticket. The markdown view shows it as its own
section. `s`, then `w` turns it off or on (`reader.since.show`).

Fit asanamate to its spot with the `[layout]` table in `config.toml`:

- `reader = false` starts with the reader hidden, such as for a tmux
  sidebar. Press `z` to show or hide the reader for the session; hiding it
  moves reader focus to the list. `--hide-preview` also starts with the reader
  hidden; `z` still toggles it.
- `list_width = 60` fixes the list at 60 columns, borders included, and gives
  the reader the rest of the width. `=` and the automatic fitting leave it
  alone. When fewer than 30 columns would be left for the reader beside the
  list and the Places panel, the reader hides, as in narrow terminals.
- `focus.resize = false` keeps the list one width. By default, the list fits
  full titles while it, the Places panel, or the Feed panel has focus, and
  shrinks to 40-column titles while the reader has focus, giving the reader
  the rest.
- `focus.dim = false` keeps every pane at full color. By default, panes
  without focus draw faint; `s`, then `d` toggles it, and the change persists. The focused pane's title is always a filled tab,
  and only that pane shows its headings in color and its selection as a bar.

```toml
[layout]
reader = true
list_width = 60

[layout.focus]
dim = true
resize = true
```

Select `+ Add project` below the ticket's project rows and press `enter` to
add it to another project. The picker includes accessible, unarchived projects
in your workspace, even ones you haven't joined, and excludes projects already
on the ticket. Project navigation still lists only projects you've joined.

The bottom bar shows the mode (`NORMAL`, `READ`, `EDIT`, `FILTER`, `PLACES`,
or `FEED`), the view, filter, grouping, sorting, ticket count, and agents, with the keys
for what has focus on the right. Messages take the keys' place until the next
key press.

## Keys

| Key | Action |
|---|---|
| `j`/`k` | move in the list; in cards view, select the next or previous field, section, or comment; in markdown view, scroll |
| up/down arrows | move in the list or scroll the reader |
| `g`/`G` | first/last ticket; in the reader, jump to its top or bottom (in cards view, selecting the first or last field, section, or comment) |
| `ctrl+d`/`ctrl+u` | half page down/up in the list, or scroll the reader half a page |
| `ctrl+f`/`ctrl+b` (or pgdown/pgup) | page down/up in the list, or scroll the reader a page |
| `tab`/`shift+tab`, `l`/`h` | focus the next/previous pane: the Places panel (wide screens), the list, and the reader; in the cards view, entering the reader selects its first editable row, the title |
| `enter` | in the list, open the ticket in the reader; in the reader, edit the selected row (the title opens the title editor; Add comment opens the comment editor; the Comments and All tabs switch between comments and the whole activity; Show all lists the older entries, since the cards view shows the newest `reader.comments.latest`; a subtask, Blocked by, or Blocking row, or a subtask's parent line above its title, opens that ticket, keeping it in the Viewing section when the view doesn't show it), show a comment cut to its preview in full, or open the selected comment's menu: `e` edits, `d` deletes after confirmation, `r` reacts with an emoji (`1`-`9` pick one; picking one you reacted with removes it). Edit and Delete appear only for comments Asana allows you to edit |
| `'` | jump to a section of the reader's cards view, from the list or the reader: `t` details, `a` agents, `d` description, `s` subtasks, `b` blocked by, `B` blocking, `f` attachments, `c` comments; the menu lists only the sections the ticket has, and picking one focuses the reader on it and outlines the section in the accent color for a moment |
| `esc` | return focus to the list |
| `0` / `1` / `2` / `3` | focus the Places panel (wide screens) / the list / the reader / the Feed panel (expanding it) |
| `F` | expand or collapse the Feed panel until the view changes |
| `/` | edit the filter (available fields appear while editing; `ctrl+/` opens the filter guide; `enter` keeps the filter, `esc` restores the previous one) |
| `S` | search the current ticket list: type words from a title or a ticket GID, use arrows or `ctrl+n`/`ctrl+p` to move, and `enter` to open the ticket in the reader. The original filter stays unchanged; `esc` clears the search, then `esc` closes. Remap with `keys.main.search`; an existing binding for `S` takes priority over this default |
| `p` | switch project (recent first) |
| `W` | open [Now](#now): your tickets that need you, by why; from Now, return to My Tasks. An existing binding for `W` takes priority over this default |
| `I` | open Activity: your actions and changes directly related to you |
| `H` | ticket history: the last 10 tickets focused in the reader, most recent first; picking one selects it (keeping it in the Viewing section when the view doesn't show it) and focuses the reader |
| `i` | select the next ticket with a `NEW` badge, wrapping around |
| `L` | repo links: link, relink, or unlink each project's repo (starts on the viewed project), or give the selected ticket its own repo that overrides its projects' links without changing them |
| `space`, `a` | run an action on the selected ticket |
| `A` | create or edit action files (also available in Settings & tools) |
| `P` | pin / unpin the selected ticket; pins persist locally per project or My Tasks, above filtered tickets |
| `e` | edit the selected ticket: change its title or description, add a comment, move it to a section (of a project, or of My Tasks when it is yours), add or remove a project, set a custom field (text, number, date, single- or multi-select, people), assign it, mark it complete or reopen it, or set its branch (saved locally, overrides `branch_field`; empty removes it) |
| `c` | add a comment to the selected ticket, from the list or the reader; in the comment box, `alt+v` pastes a clipboard image and `tab` then `enter` on **Files** attaches files (see [Writing back to Asana](#writing-back-to-asana)) |
| `d` / `m` / `@` | set the due date / move to a section / assign, skipping the `e` menu |
| `x` | mark the selected ticket complete, or reopen it when it is complete; a ticket the filter now hides stays in Viewing until you move away, so `x` again undoes it. In the reader, on a subtask, Blocked by, or Blocking row, `x` completes or reopens that ticket instead |
| `n` | create a ticket from a title: in the viewed project (in the selected ticket's section when the list is grouped by section), or in My Tasks assigned to you; then select it in the reader (under Viewing when the filter hides it). Set other fields with the edit keys |
| `N` | create a subtask of the selected ticket from a title, then show the ticket in the reader |
| `.` | run the last picked action again on the selected ticket |
| `t` | log completed time for the selected ticket (only when time tracking is configured) |
| `f` | attachments: view images inline (`j`/`k` step between them) or open in the browser |
| `u` | links in the selected ticket's description and comments, in order, by label and URL (the ticket's own link and user mentions are left out); search matches either, `enter` opens an Asana task link as a ticket in asanamate and any other link in the browser, and `y` (`ctrl+y` while searching) copies it (requires terminal OSC 52 support) |
| `b` | group the list by a field (built-ins, `list.fields`, or a custom field on the loaded tickets) or a [rule grouping](#rule-groupings) such as `state` |
| `B` | sort by field and direction, or restore Asana order |
| `-` | fold the selected ticket's group to its header, or open the folded group under the cursor (also `enter` or a double-click on its header) |
| `+` | fold every group except the selected one, or open them all when they are already folded |
| `=` | fit the list pane to its content (also on project, grouping, sorting, and filter changes); does nothing while `layout.list_width` is set |
| `v` | switch the reader to its next view: cards, streamlined, then markdown |
| `z` | show or hide the reader for the session (see [Layout](#layout)) |
| `Z` | show or hide the Places panel; automatically hidden below 160 columns |
| `V` | recall or manage saved views |
| `]` / `[` | apply the next/previous saved view, in name order |
| `ctrl+s` | save the current filter, grouping, and sorting under a name |
| `s` | visual settings: separators, header spacing, reader view, selection style, dim unfocused panes, Since you looked, theme background, and theme save in `settings.toml`; list columns save per project in state |
| `,` | settings & tools: `a` builds / edits actions, `o` opens extensions, `i` sets the auto-update interval (saved in `settings.toml`), `n` opens session status history, and `c` opens connection status |
| `o` | open the ticket in the browser |
| `w` | agents: the ticket's running agents, then its saved conversations (see [Conversations](#conversations-optional)); also `enter` on the reader's Agents section. `enter` on an agent runs `agents.focus`. Skipped when your `[keys.main]` already binds `w` |
| `y` | open yank menu: `y` selection, `u` ticket URL, `g` ticket GID, `t` ticket title, `c` latest comment; `Esc` cancels (requires terminal OSC 52 support) |
| `Y` | copy current selection directly: ticket title in list, targeted comment as Markdown, project/section value, or reader field value; unsupported targets do nothing (requires terminal OSC 52 support) |
| `r` | reload tickets, rerun the Feed panel's feeds and git check, clear the inline image cache (including failed loads), and clear the reader's Since you looked card |
| `M` | clear the reader's Since you looked card, returning its entries to the activity. An existing binding for `M` takes priority over this default |
| `R` | set the automatic reload interval (persists between sessions) |
| `:` | command palette: type to search every command the current layout runs, with its key, including ones with no key (such as `copy_link`), and your actions; `enter` runs it as its key would |
| `?` | show every key |
| `q` | quit |

In edit and action pickers, `backspace` returns to the previous picker if one
exists. While searching, it deletes text.

Pickers start in browse mode: `j`/`k` move, `/` searches, `enter` picks, and
`esc` stops searching or closes. Multi-select pickers check items with `space`
or `tab` and confirm with `enter`. In the repo picker, `ctrl+s` (or the
`Use "<path>"` row) uses the typed path. Set `picker.type_first = true` to
open pickers in search mode. The `S` ticket search always opens in search mode.

The action menu, the `e` edit menu, and both settings menus work differently:
each item has its own key, shown in brackets, which picks it at once. They
have no search; arrows and `ctrl+n`/`ctrl+p` move, and `esc` closes. Action
keys come from each action file; edit and settings menu keys are fixed.

Every key above can be changed in the `[keys]` tables of `config.toml`; see
[Configuration](#configuration).
The visual menu uses `keys.main.settings`; Settings & tools uses
`keys.main.tools`. An existing binding for `,` takes priority over the new
tools default; bind `tools` to another key to open that menu.

In text editors (comments, field values, action input, and action builder text),
press `ctrl+e` to edit the current draft in `$VISUAL`, then `$EDITOR`, or `vim`
if neither is set. Remap it with `keys.input.external_editor`,
`keys.form.external_editor`, and `keys.form_field.external_editor`.
For example, launch with `VISUAL=nvim asanamate`.
Editor settings may include flags, such as `VISUAL='vim -f'`.
Save and quit (`:wq` in Vim) to return to the same draft; `ctrl+s` still submits.
Quit without saving (`:q!`) to keep the previous draft. Editor failures also keep
the previous draft and show an error. The private temporary buffer is deleted
when the editor exits. Search and filter inputs keep their inline controls.

The comment editor opens as a pane below the ticket, so you can read the
description and earlier comments while you write. This works beside the list,
in the full-screen reader of a narrow terminal, and in ticket-only mode. Press `esc` to move focus from the editor to the ticket; the draft
stays open. Movement, `'` jump, and `enter` on a shortened comment or a tab work
there, and `c` returns to the editor. Any other key leaves the ticket: it first
offers Save draft, Discard, or Keep editing, then runs. In ticket-only mode,
`esc` there offers the same choices. When the reader is hidden or too short to
share, the editor opens as a modal and `esc` offers those choices at once.

Comments support one local draft per workspace and ticket, shared across project
views. Press `ctrl+d` to save a draft and close the editor; remap it with
`keys.input.save_draft`. Leaving an editor with content offers Save draft,
Discard, or Keep editing. An empty or whitespace-only comment closes without a
prompt, as does an edited comment with its original text. `ctrl+c` uses the
same choices before quitting. The reading pane's edge shows `draft` while the
ticket has a saved draft; opening the comment editor again restores it,
including after a restart.

Press `e`, then `m` for **Edit multiple** to stage several details on one ticket.
The modal lists assignee, start and due dates, completion, each project's
section, editable custom fields, project membership, the local branch, and an
optional comment.
Pick a detail to change it; each picker returns to the same draft. `*` marks a
pending change. Press `ctrl+s`, shown in the modal's footer, to send them.
Returning a detail to its original value removes its pending change.

The new-comment editor also offers **Assign to**, **Change section**, and
**Edit all details** below the text. Use `tab`/`shift+tab` to select a control,
then `enter` to edit it. These changes are optional; `ctrl+s` submits the comment
and staged details together. A comment is optional when details have changed.
Save draft and Discard apply to the entire draft, including staged details.

The **Files** row, above the task details, attaches files to a new comment.
Press `tab` to select it and `enter` for its menu:

- **Search files…** (`s`) lists the files in the ticket's linked repo (and
  its branch's worktree) first, then `~/Downloads`, `~/Desktop`, and
  `~/Documents`, each newest first. Type to search; `tab` checks files and
  `enter` attaches the checked ones, or the highlighted one. Drop files on
  the terminal, or type paths, and `enter` attaches those instead. Hidden
  files, `node_modules`, and `vendor` are left out, and each folder lists at
  most 5,000 files.
- **Choose with system dialog…** (`d`) opens Finder's file chooser on macOS,
  or zenity's or kdialog's on a Linux desktop, in the ticket's repo. It is
  hidden where no dialog can open, such as over SSH.
- Each attached file is listed below; `enter` removes it.

Files upload to the task after the comment posts, each up to
100 MB, and Asana shows an "attached" entry for each right after the comment.
Asana's API cannot attach a file to the comment itself, as its web composer
does. A comment needs text to carry files. If an upload fails after the comment
posts, the editor closes with a warning instead of keeping a draft that would
post the comment twice; attach the rest from Asana. Edited comments cannot gain
files.

Task edits are validated before writing and sent before the comment. Asana
receives separate requests, so a submission can partially succeed. On failure,
the draft keeps the remaining edits and comment; retry skips successful edits.
The local branch is saved on submission. Comment delivery uncertainty uses the
same recovery warning described below.

Drafts live in `~/.local/state/asanamate/drafts/comments/` (or under
`XDG_STATE_HOME/asanamate`), with owner-only permissions. Each JSON snapshot holds
the text, local image data, and the paths of files to attach, so pasted images
survive temporary-file cleanup.
Saving and posting happen in the background; the editor stays open if either
fails. A successful post or Discard removes the draft. Concurrent sessions cannot
overwrite or discard a draft changed since they opened it.

Before posting, asanamate saves a recovery draft. A connection failure or an
interrupted post can leave delivery uncertain: check the ticket's comments before
retrying. The editor shows this warning and asks before posting again. Unposted
edits are saved only when you choose Save draft or submit, not on every keystroke.
Action inputs and forms do not yet support saved drafts.

Inline images are cached by attachment for the current session. Manual reload
downloads the displayed ticket's images again; automatic reload keeps the cache.
The attachment viewer downloads its image each time it opens.

Manually pinned tickets appear in **Pinned**, regardless of the current filter.
Pins stay local to asanamate, persist across restarts, and belong to the project
or My Tasks where you pinned them. Pinning does not change the task in Asana.
Pinned tickets appear only once, even when they match the filter. Completed
pins remain until you unpin them.

**Viewing** temporarily keeps an edited or opened ticket visible when the
current view excludes it. Moving to another ticket clears it. Unpinning a
ticket outside the filter keeps it in Viewing until you move away.

In My Tasks, a `NEW` badge after the title marks tickets that changed since
you last viewed them, including tickets newly assigned to you. The `new` color
role styles it; the selected row shows it reversed. Asana counts new comments, assignment, completion, and edits
to the name, due date, description, or custom fields as changes; moving a
ticket between projects is not. The mark clears once the ticket loads in the
reader. The first My Tasks load marks nothing. Press `i` to jump to the next
marked ticket. Set `list.new.section = true` to list marked tickets first,
under a **New** header; a ticket you open stays there until you move away.

### Mouse

The mouse does what keys do, on what it points at:

- **Wheel:** scrolls the reader, or moves the selection in the list, the
  Places panel, the Feed panel, Activity, pickers, and forms.
- **Click:** focuses a pane and selects the row, picker item, or form field
  under the pointer; in the Places panel it opens the row, as `enter` does.
  In the reader, a click on a comment selects it, as `j` and `k` do, and
  shows it in full when it was cut to a preview ending in "see more …". In
  a text editor, such as the comment composer, it moves the cursor. A
  click closes key help, dismisses a toast or an error notice, and runs a
  statusline hint's key, such as `e edit`. Hints for a pair of keys, such as
  `j/k move`, do not run.
- **Double click:** runs `enter` on the selected row: the action menu in the
  list, the item in the Feed panel and Activity, the choice in a picker, and
  editing a form field.
- **Links:** clicking a link in the reader opens it in the browser. The
  reader draws links as terminal hyperlinks, so a terminal that supports
  them can also open them itself.
- **Drag:** selects text and copies it on release. The selection stays in
  the pane, modal, or editor where the drag started, so dragging over the
  reader never picks up the list beside it. A drag that starts in a comment's
  text stays in that text, leaving out its gutter and the rest of the ticket.
  Trailing blanks are dropped from each line. A drag that starts on a link copies instead of opening it. The
  next key or click clears the highlight.

Hold `shift` (`option` in iTerm2) as you drag for the terminal's own
selection across the whole screen. Set `mouse.enabled = false` to leave the
mouse to the terminal.

## Filtering

Space-separated terms, all of which must match:

- words match the title
- `section:`, `project:`, `assignee:`, `tag:` match names
- `assignee:@me` matches tickets assigned to you, `assignee:none` unassigned
  ones
- `project:<name>[<section>]` matches a section within that project by its
  full name (case-insensitive), such as `project:web[backlog]` or
  `project:web["in progress"]`; separate sections with `|` to match any of
  them, such as `-project:web[done|"in review"]`
- `is:open`, `is:done`; `is:subtask` matches a subtask, so `-is:subtask`
  hides subtasks
- `due:overdue`, `due:today`, `due:week` (the next 7 days, today included),
  `due:none`
- `start:past`, `start:today`, `start:week` (the next 7 days, today included),
  `start:future` (after today), `start:none`, and exact dates like
  `start:2026-09-28`
- `schedule:active` matches tasks whose start and due dates bracket today,
  including both endpoints. Use `is:open schedule:active` to see unfinished
  work scheduled for today, even if its deadline is later. Use a date such as
  `schedule:2026-10-01` to see what is scheduled for that day
- `agent:any`, `agent:none`, `agent:<state>` match linked [agents](#agents-optional)
- `branch:any` matches a ticket with a branch saved for it (**Set branch**) or
  set in its `branch_field`; `branch:none` one whose branch falls back to its
  ID field or title slug; `branch:<name>` that exact branch
- `git:dirty` matches a ticket whose branch has uncommitted files,
  `git:unpushed` one with commits ahead of its upstream (or no configured
  upstream), and `git:gone` one whose configured upstream no longer exists
  locally, in the working trees the [Feed panel](#feed-panel)'s git check
  finds. Deleted upstreams do not count as unpushed work or make a clean
  branch Active in the default state grouping. Run `git fetch --prune` to
  detect remote deletions; the check does not fetch. `git:any` matches any
  of these states, `git:none` none. They update when that check runs
- `blocked:any` matches a ticket waiting on a dependency that is still open,
  `blocked:none` one that is not
- `new:` matches what reached one of your tickets since you last opened it
  in the reader: `new:ticket` (never opened), `new:change` (changed in any
  way), `new:comment` (a comment from someone else), `new:mention` (one that
  mentions you), `new:assigned` (someone assigned it to you)
- `waiting:reply` matches one of your tickets whose newest comment is yours
- `pr:open`, `pr:draft`, `pr:merged`, and `pr:closed` match a ticket with a
  [pull request](#pull-requests-optional) in that state; `pr:any` one with
  any, `pr:none` one with none
- `checks:passing`, `checks:failing`, and `checks:pending` match a ticket's
  open and draft pull requests' checks, and `review:approved`,
  `review:changes` (changes requested), and `review:pending` (a review is
  required and none is given) their reviews; `:any` and `:none` work too.
  Merged and closed pull requests do not count, so a merged one's old failing
  checks do not match. These terms update when the lookup runs
- `new:` and `waiting:` cover tickets assigned to you in My Tasks and
  [Now](#now). Comments and assignments come from the [Activity](#activity)
  cache, so they need its scans; `new:ticket` and `new:change` do not
- `asanamate list` has no agents or pull requests to look at: `agent:`,
  `git:`, `pr:`, `checks:`, and `review:` match nothing there
- `-term` negates a term; `"double quotes"` group words

Example: `is:open section:"in progress" -tag:blocked`. Set the startup filter
with `list.default_view.filter`.

### Saved views

Press `ctrl+s`, type a friendly name, then press `ctrl+s` again to save the
current filter, grouping, sorting, and folded groups. Press `V` to search saved views by name and press
`enter` to apply one to the current project or My Tasks. Saved views are reusable
across projects and persist between sessions; they do not switch projects.
Changing a filter, grouping, or sorting after recall leaves the saved view unchanged.

On wide terminals, the Places panel shows the current saved view and up to four
other recently used views. Focus it with `0`, select a view with `j`/`k`, then
press `enter` to apply it to the current project. `V` offers the full list;
`[` and `]` still cycle in name order. Views that have never been used appear
alphabetically after recent views.

The ticket list's title shows the current view name, or `Custom` when no saved
view is associated with the current project. After edits it shows `(modified)`;
the Places panel marks the name with `*`. Reverting those edits clears the mark.
In narrow and list-only layouts, the name appears in the status bar instead.
The view name and its settings are remembered separately for Now, My Tasks, and each
project, while recently used view names are shared across projects.

Save under the same name to replace a view, with confirmation. The `V` picker
also offers saving and deletion; deletion requires confirmation. These keys
work in narrow terminals and list-only mode too.

### Now

Press `W`, or choose Now at the top of the wide Places panel, to see only the
My Tasks tickets that need you, grouped by why:

- **Needs reply**: someone commented, or mentioned you, since you last opened
  the ticket
- **Agent waiting**: a linked [agent](#agents-optional) waits for you
- **Review feedback**: a [pull request](#pull-requests-optional) has changes
  requested or failing checks
- **New to you**: a ticket you have never opened, or one just assigned to you
- **Updated**: anything else changed since you last opened it
- **Waiting on others** (folded): your comment is the newest, a pull request
  waits for a required review, or an open dependency blocks the ticket

Opening a ticket in the reader marks it seen, as it clears the `NEW` badge.
The ticket keeps its section while you read it and leaves Now when you move
on. The Places panel counts Now's tickets while it is open.

Now is the built-in `now` [rule grouping](#rule-groupings): it lists the
tickets that match any of its sections. Configure a grouping named `now` to
change the sections and what Now lists. Now keeps its own filter, sort,
folds, pins, and saved view, like a project; `b` can regroup it without
changing what it lists.

### Activity

Press `I`, or choose Activity in the wide Places panel. The view shows Asana's
stories from recently changed tasks across the workspace, including tasks you
reassigned to someone else, newest first.

Activity scans in the background at launch and every
`activity.refresh_interval` (default 2 minutes), so the view opens ready. The
first scan covers 30 days; later scans fetch only what changed since the last
one. Results are cached in `~/.cache/asanamate/activity.json`, so a restart
keeps them. The cache holds comment and task text; delete the file to clear
it. In the Places panel, the Activity row counts new related events (not your
own actions or automated reminders) found since you last opened Activity.
Opening it clears the count and badges those events `NEW` (styled by
`colors.new`, like changed My Tasks tickets) until you leave.
Set `activity.refresh_interval = "0"` to turn background scans off; Activity
then scans when you open it. While the terminal is unfocused, scans pause
unless `activity.background_interval` sets a slower interval.

- `[` / `]` switches between **Both**, **Mine** (your actions), and **Related**
  (actions by others on tasks currently assigned to you, assignments to you,
  explicit user mentions in comments, or tasks whose current description
  mentions you). Each event explains why it appears.
- `D` chooses the last 24 hours, 7 days (the default), or 30 days, from the
  cache.
- `/` searches ticket names, actors, and activity text. Words combine;
  Activity search is separate from the saved ticket filter.
- `j` / `k` selects an event. `Tab` or `2` focuses its reader to scroll it.
- Events in a row on the same ticket share one entry, its newest event, with
  a `+N more` badge (styled by `colors.more`). `Space` shows the earlier
  events indented under it, where each can be selected, and hides them again.
- `Enter` opens the existing ticket reader, where the usual edit and action
  keys work; `Esc` returns to Activity. On narrow screens, the first `Enter`
  shows the event, and the next opens the ticket. In list-only mode, opening
  a ticket selects it in the ticket list instead.
- `!` includes or hides automated updates and reminders. These never count
  as your actions, even when Asana attributes a reminder to your user ID.
- `r` rescans the selected period from the API, replacing its cached events,
  so deleted comments disappear. Events appear as each task loads, and the
  statusline counts scanned tasks. `I` or `Esc` from the event list returns
  to tickets; `?` shows all Activity keys.

Activity requires paid access to Asana's workspace search API. The statusline
shows scan coverage, and failed or incomplete requests show at the top of the
event list. Search indexing
can lag behind changes, and Asana consolidates stories, so this is not a
complete audit log. Current ownership and description mentions are labelled
as current context, not proof of who owned a task when an older event occurred.

### Feed panel

A `[3] Feed` panel sits under the ticket list whenever the list has a
bordered panel. Collapsed, it is one border line with each source's summary,
such as `3h 10m logged · 4 new · 2 unpushed`, each led by an icon when
`symbols` draws one (`nerd` draws them all). Expanded, it lists:

- **Upcoming** items from feeds, such as meetings, soonest first under a
  `Next` header, shown as `in 25m`.
- **Asana:** today's related Activity events (not your own actions or
  reminders); the summary counts new ones, as the Places panel does.
- **Agents:** each running agent once, from when it entered its state, such
  as `mocpa · completed`. Agents linked to no loaded ticket show as
  `no ticket`, so agents on other branches are visible somewhere. Agents
  already running when asanamate starts show no time.
- **Git:** uncommitted files and unpushed commits in the worktree checked out
  on each loaded ticket's branch, in the ticket's linked repos. A branch with
  no upstream shows `not pushed`.
- **Feeds:** lines from each `feed.commands` command; see
  [Feeds](docs/extensions.md#feeds). For Harvest time entries, add
  `asanamate-hrvst` after [native setup](#time-tracking-optional); feed-only setup needs no task ID.

Items linked to a ticket show its title. With `feed.expand = "auto"`, the
panel opens when the list leaves `feed.height` empty rows; it decides when a
view loads or the terminal resizes, never on a background refresh, so the
list does not jump. `F` expands or collapses it until the view changes. `3`
focuses it: `j`/`k` select an item, `enter` opens its ticket in the reader
(or its link), `space` selects its ticket in the list, and `esc` returns to
the list. While it has focus, a tab row lists `All` and each source with its
item count; `]` and `[` step through them to show one source only, and the
tab row stays while one is picked. A feed that fails shows a red row with its
error, and the items it keeps from its last answer turn muted. Feeds and the
git check run at start, every `feed.refresh_interval`, and on reload (`r`).
While the terminal is unfocused, they pause unless `feed.background_interval`
sets a slower interval.

```toml
[feed]
expand = "auto"
height = 12
refresh_interval = "1m"
commands = ["asanamate-hrvst"]
```

## List-only mode and scripting

- `asanamate --hide-preview` starts with the preview hidden, whatever
  `[layout]` says; `z` shows or hides it for the session. It is handy in a small
  popup or a tmux sidebar: pick a ticket, press `space` or `a`, and run an
  action. The Places panel is independent: `Z` toggles it, and it hides
  automatically below 160 columns (see [Layout](#layout)).

  ```tmux
  # Sidebar: the list only, 50 columns down the left of the window
  bind-key S split-window -hbf -l 50 "asanamate --hide-preview"
  # Popup: pick a ticket, run an action, and close
  bind-key T display-popup -E -w 60% -h 60% "asanamate --hide-preview --exit-on-action"
  ```

- `--exit-on-action` runs `background` actions like `exit` ones: asanamate
  quits, then runs the action, so a popup closes once the action finishes.
  `foreground` actions still return to the list.
- `asanamate list` prints tickets for other tools. The default is My Tasks with
  `list.default_view.filter` applied.
  - `--project <gid>` lists a project instead. The gid is the number after
    `/project/` in the project's URL.
  - `--filter "<query>"` overrides the filter. `--filter ""` shows everything.
  - `--format tsv` (default) prints `gid, section, due, title, url` separated
    by tabs. `--format jsonl` prints one JSON object per task with `start_on`
    when the task has a start date.
- `asanamate show <gid>` prints one ticket as Markdown. `--format json` prints
  JSON instead. `asanamate show --format feedback <gid>` prints the latest
  comment from someone else as JSON (`id`, `author`, `created_at`), or `null`
  if none exists.
- `asanamate read <gid>` opens one ticket in the reader, full screen, with no
  list, Places panel, or pane border. Add `--comment` before the gid to focus
  the comment editor with any saved draft. The reader's keys, ticket edits, and
  actions work as usual; `r` reloads only that ticket, the auto-update reloads
  it only when it changed in Asana, and
  `q` quits. `--exit-on-action` works as it does for the list.

  ```tmux
  # Popup: review the ticket picked with fzf
  bind-key R display-popup -E -w 80% -h 80% 'asanamate read "$(asanamate list | fzf | cut -f1)"'
  ```
- `asanamate conversations <gid | url>` and `asanamate conversation open`
  list and resume a ticket's saved conversations without an Asana token. See
  [Conversations](#conversations-optional).
- `asanamate doctor [<gid>]` checks that asanamate is ready to browse and
  which optional features can work, and, for a ticket, why agents link to it
  or not and what each pull request provider finds for it. See
  [Troubleshooting](#troubleshooting).

Pick a ticket with fzf:

```sh
asanamate list | fzf --delimiter '\t' --with-nth 2,4 --preview 'asanamate show {1}' | cut -f1
```

## Upgrading

When a release build opens the TUI, asanamate checks GitHub in the background
for a newer stable core release. An available update appears as an informational
toast with a link here and remains in Status history (Settings & tools, then
Status history). The check runs once per launch, times out after five seconds, and
silently skips network failures, rate limits, development builds, and prerelease
builds. It sends no Asana token or configuration to GitHub. Companion releases
do not trigger it.

After an update, the first launch of the TUI opens **What's new**: a short,
curated list of the features and changes in each release since the one you last
ran, newest first. It lists each highlight's title under its version and shows
the highlighted one in full beside the list; `/` searches them. It is built
into the binary, so nothing is fetched. Press `esc` to close it, or `d` to stop
it from opening on startup
(`whats_new.on_startup` in `settings.toml`). Reopen it any time from Settings &
tools (`,`, then `e`; `u` turns startup display back on), or print it with
`asanamate whats-new`. A fresh install and development builds never open it.

To update, follow [Release archive](#release-archive) with the new version, or
repeat [From source](#from-source) from an updated checkout. See
[Upgrade and uninstall](#upgrade-and-uninstall) for theme updates. Restart
asanamate afterward. The app does not download or install updates itself.

Upgrade steps for each release, such as moved settings and new adapter
binaries, are in [docs/migrations.md](docs/migrations.md) and at the top of
each [release's notes](https://github.com/sadmachine/asanamate/releases).
The TUI offers to update old configs at startup when stdin and stdout are terminals.
You can also run `asanamate config update` by hand. Both keep your values and
save timestamped backups before rewriting config and settings files. Other commands
report every pending change without prompting.

## Configuration

`~/.config/asanamate/config.toml` (or `$XDG_CONFIG_HOME/asanamate/config.toml`).
Hand edits to `config.toml`, `settings.toml`, theme files, and action files take
effect the next time asanamate starts. Settings saved in the TUI and actions
saved with the action builder (`A`) apply at once. Run `asanamate doctor` to check a change without starting the TUI.

| Key | Default | Meaning |
|---|---|---|
| `workspace` | set by setup | Asana workspace gid |
| `colors.*` | the theme's | per-role overrides on top of the theme: a color (`0`–`255`, `#rgb`, or `#rrggbb`) or a style table `{ fg, bg, bold, italic, underline, faint, reverse }`; see [Themes](#themes) |
| `list.default_view.filter` | `"is:open"` | starting filter, until the project has its own saved view; also the default for `asanamate list` |
| `confirm_writes` | `true` | write-back subcommands ask before writing |
| `layout.reader` | `true` | start with the reader beside the list; `z` shows or hides it for the session; `--hide-preview` starts with it hidden. See [Layout](#layout) |
| `layout.list_width` | `0` | fix the list pane at this many columns (at least 30), borders included, and give the reader the rest; the reader hides when fewer than 30 columns remain for it; `0` sizes the list automatically. See [Layout](#layout) |
| `layout.focus.resize` | `true` | give the focused pane the room: the list fits its titles while it (or the views or Feed panel) has focus, and shrinks to short titles while the reader has it; does nothing while `layout.list_width` is set. See [Layout](#layout) |
| `list.layout` | `"single"` | `single` (one line per ticket) or `multi` (title, then fields on a second line) |
| `list.fields` | `["section", "schedule"]` | default values shown with the title, in aligned columns in the `single` layout. Use `s`, then `c` to override columns per project. See [List fields and views](#list-fields-and-views) |
| `branch_field` | `""` | custom field holding the ticket's git branch (`$ASANAMATE_BRANCH`); empty uses the ticket's ID field, else the title slug |
| `agents.command` | unset (off) | opt-in agent tracking, such as `"asanamate-ccmux"`; see [Agents](#agents-optional) |
| `agents.background_interval` | `"0"` | interval between `agents.command` runs while the terminal is unfocused, at least `1s`; `"0"` pauses them. While focused, the command runs 5 seconds after each run finishes |
| `agents.states.<state>` | unset | extra raw statuses mapped onto a state (`working`, `waiting`, `completed`, `idle`), such as `working = ["busy"]`; a status equal to a state name already maps to it, and unmapped ones show as `unknown`. See [Agents](#agents-optional) |
| `agents.symbols.<state>` | unset | the symbol for one state (`working`, `waiting`, `completed`, `idle`, `unknown`), such as `waiting = "!"`; overriding `working` turns its spinner off |
| `agents.focus` | unset (off) | shell command that switches to one running agent from the `w` modal, reading `$ASANAMATE_AGENT_TARGET` and the other agent exports, such as `'ccmux switch "$ASANAMATE_AGENT_TARGET"'`; requires `agents.command` |
| `conversations.command` | `""` (off) | saved-conversation lookup, such as `"asana-sessions asanamate list"`; requires `conversations.open`; see [Conversations](#conversations-optional) and the [extension contract](docs/extensions.md#conversation-history) |
| `conversations.open` | `""` (off) | foreground opener reading a private selection snapshot, such as `"asana-sessions asanamate open"`; requires `conversations.command`. asana-sessions is not bundled |
| `symbols` | `unicode` on UTF-8, else `ascii` | `unicode`, `nerd`, or `ascii` for ticket markers and agent states |
| `icons.<name>` | unset | the icon for one name, replacing the symbol set's, such as `project = "\uec2f"`; `""` draws none and shows the label instead where there is one. Names: `user`, `due`, `my_tasks`, `project`, `project_color`, `view`, `filter`, `group`, `clock`, `branch`, `repo`, `clip`, `refresh`, `bell`, `warning`, `network`; the config template says where each shows |
| `reduced_motion` | OS setting | `true` shows static agent symbols instead of the spinner |
| `list.default_view.group_by` | `""` (ungrouped) | starting grouping, until the project has its own saved view: any `list.fields` name or [rule grouping](#rule-groupings); `b` picks another |
| `groupings` | built-in `state` and `now` | [rule groupings](#rule-groupings): `name`, then `[[groupings.sections]]` with a `label`, `match` filter queries, and optional `folded` |
| `list.default_view.sort.by` | `""` (Asana order) | starting sort, until the project has its own saved view: any list field, `schedule`, or `title`; `B` picks a field and direction; applies within groups or across an ungrouped list |
| `list.default_view.sort.direction` | `"asc"` | `asc` (earliest dates / A–Z) or `desc` (latest dates / Z–A); missing values always last |
| `list.header.style` | `"rule"` | group headers: `rule` (`── Label (n) ───`) or `bar` (reversed bar) |
| `list.background_interval` | `"0"` | automatic list reload interval while the terminal is unfocused, at least `1s`; `"0"` pauses reloads. On focus, the list, Activity, feeds, and agents catch up if their normal interval passed. Needs a terminal that reports focus; in tmux, `set -g focus-events on` |
| `list.new.section` | `false` | in My Tasks, list tickets with a `NEW` badge first, under a **New** header; a ticket you open stays there until you move away. See [Keys](#keys) |
| `images.mode` | `"auto"` | kitty graphics: `auto`, `kitty` (force on), or `off` |
| `images.inline` | `false` | cards view: draw images in descriptions and comments in place of their links (needs `images.mode` on and a terminal with kitty Unicode placeholders, such as kitty or Ghostty) |
| `activity.refresh_interval` | `"2m"` | background Activity scan interval, at least `1s`; `"0"` turns background scans off, and Activity then scans when opened. See [Activity](#activity) |
| `activity.background_interval` | `"0"` | background Activity scan interval while the terminal is unfocused, at least `1s`; `"0"` pauses scans |
| `feed.expand` | `"auto"` | Feed panel under the list: `auto` (expanded when the list leaves `feed.height` empty rows), `collapsed`, or `expanded`; `F` toggles it. See [Feed panel](#feed-panel) |
| `feed.height` | `12` | Feed panel rows when expanded, borders included; at least `3` |
| `feed.refresh_interval` | `"1m"` | how often feeds and the git check run, at least `1s`; `"0"` runs them only at start and on reload (`r`) |
| `feed.background_interval` | `"0"` | feed and git check interval while the terminal is unfocused, at least `1s`; `"0"` pauses them |
| `feed.commands` | `[]` | commands that answer the [feed protocol](docs/extensions.md#feeds), such as `["asanamate-hrvst"]` for today's Harvest time entries |
| `mouse.enabled` | `true` | the wheel scrolls the pane under the pointer, clicks focus panes and select rows, a double click runs `enter`, statusline hints run their key, reader links open, and a drag copies text from one pane; `false` leaves the mouse to the terminal. See [Mouse](#mouse) |
| `picker.type_first` | `false` | open pickers in search mode, so typing filters at once; `esc` leaves search for browse mode |
| `keys.<scope>.<name>` | see the template | key bindings: a list of keys per binding, such as `[keys.main] quit = ["q", "ctrl+q"]`; `[]` unbinds. Yank uses `keys.main.yank` and `keys.main.copy_selection`; legacy `copy_link` and `copy_comment` have no default keys and run from the command palette (`:`). Scopes: `main`, `activity`, `views`, `feed`, `filter`, `picker`, `form`, `form_field`, `input`, `builder`, `notice`. Keys are a character (`"j"`, `"?"`) or a key name with modifiers (`"ctrl+d"`, `"shift+tab"`, `"enter"`, `"space"`, `"pgdown"`); a letter with `ctrl` or `alt` is lower case, plus `shift` for the capital (`"ctrl+shift+q"`, not `"ctrl+Q"`); `ctrl+c` is reserved for quitting and protects unsent comments. `asanamate setup` and `asanamate config update` write every binding, commented, with its default |
| `keys.input.save_draft` | `["ctrl+d"]` | save a comment draft and close; other text inputs keep their editing controls |
| `reader.max_text_width` | `0` | cards view and comment editor: wrap description and comment text at this many columns (words are kept whole); `0` wraps at the pane width |
| `reader.comments.latest` | `3` | cards view: list only this many of the newest comments, or activity entries in the All tab, under a Show all row; `0` lists them all |
| `reader.comments.preview_lines` | `2` | cards view: cut each listed comment but the newest to this many lines of text, ending in `see more …` (`enter` shows it in full); `0` shows comments in full |
| `repo_source.root` | your setup directory, or empty | directory whose direct children with a `.git` entry (clones and worktrees) fill the repo picker; absolute or starting with `~`; empty: type a path |
| `repo_source.command` | unset | prints one repo path per line; replaces `repo_source.root` when set; see [Repo sources](docs/extensions.md#repo-sources) |
| `time_tracking.id` / `time_tracking.command` | unset (off) | provider ID for saved choices and command implementing the [time tracking JSON protocol](docs/extensions.md#time-tracking) |
| `pull_requests.commands` | `[]` (off) | commands implementing the [pull requests JSON protocol](docs/extensions.md#pull-requests), such as `["asanamate-github", "asanamate-gitlab"]`; each answers for the repos on its host. See [Pull requests](#pull-requests-optional) |
| `project_links.command` | unset (off) | command implementing the [project links JSON protocol](docs/extensions.md#project-links); its links preselect the repo picker and time form |
| `hooks[].on` | required | the event: `ticket_open`, `assign`, `complete`, or `new_activity`. See [Hooks](#hooks) |
| `hooks[].when` | `""` (every ticket) | a [filter](#filtering) query the event's ticket must match |
| `hooks[].once` | `false` | `true` runs the hook at most once per ticket, remembered across restarts |
| `hooks[].run` | required | `log_time`, `edit:<item>`, or `action:<file>` |

### settings.toml

`settings.toml` lives next to `config.toml`. A missing file uses defaults.
Edit it by hand or use Visual settings (`s`) and Settings & tools (`,`) in
the TUI. Each app write rereads the file,
keeps every other value, and rewrites it with the standard header. Custom
comments below the header are lost. Hand edits are not reloaded while running;
they take effect at the next start or the next app write.

| Key | Default | Meaning |
|---|---|---|
| `theme.name` | `"auto"` | `auto`, `ansi-dark`, `ansi-light`, or a file in `themes/`; `s`, then `t` opens the theme picker. See [Themes](#themes) |
| `theme.background` | `true` | draw the theme's own background and default text color; `false` keeps the terminal's. `s`, then `b` toggles. See [Themes](#themes) |
| `theme.auto.dark` | `"ansi-dark"` | theme for a dark terminal background when `theme.name = "auto"` |
| `theme.auto.light` | `"ansi-light"` | theme for a light terminal background when `theme.name = "auto"` |
| `list.separator` | `false` | frame tickets with shared separator lines; `s`, then `s` toggles |
| `list.header.spacing` | `false` | blank lines around group headers; `s`, then `h` toggles |
| `list.selection.style` | `"marker"` | `marker` or `bar`; `s`, then `l` toggles |
| `list.refresh_interval` | `"30s"` | automatic list reload interval, at least `1s`; `R` or `,`, then `i` saves a duration such as `"15s"` or `"1m"` with `ctrl+s` |
| `reader.view` | `"cards"` | `cards`, `streamlined`, or `markdown` (see [Layout](#layout)); `v` or `s`, then `v` steps to the next and saves |
| `reader.since.show` | `true` | list what others added to a My Tasks ticket since you last viewed it, above its description; `s`, then `w` toggles. See [Layout](#layout) |
| `layout.focus.dim` | `true` | draw unfocused panes faint; `s`, then `d` toggles |
| `whats_new.on_startup` | `true` | open What's new on the first launch after an upgrade; `d` in What's new turns it off, and `,`, then `u` toggles it. See [Upgrading](#upgrading) |

### List fields and views

The title is always shown. `list.fields` picks the other columns and their
order: the built-ins `section`, `schedule`, `start`, `due`, `assignee`, `initials` (the assignee's
initials as a colored badge, handy in shared projects), `project`, `tags`, and
`completed` (open/done). Any other name is matched to a custom field, ignoring
case and surrounding spaces. A column shows only when some visible ticket has
a value for it.

The `schedule` column shows the work window as a range such as **Sep 28–Oct 1**.
Tasks with only a deadline keep the relative due label, such as **today** or
**3d ago**. Color reflects deadline urgency. Choose `start` or `due` to show
just that date. A value shared by every ticket in a group can move to the
group header to save space.

Open visual settings with `s`, then press `c` to choose columns for the current
project (or My Tasks). Press `space` or `tab` to toggle a column,
`ctrl+up`/`ctrl+down` to change its order, and `enter` to save. Press `/` to
search; clear the search before reordering. `esc` clears search or cancels.
`ctrl+r` removes the project's override and restores the `list.fields` defaults. The title and agent badge remain independent of these
choices. Column choices persist across restarts and stay with the project
when applying named views.

The picker offers common fields and the custom fields attached to the project,
including fields with no values and fields on empty projects. My Tasks offers
custom fields from its loaded tasks. Selected custom fields are remembered by
Asana ID, so renames and duplicate names do not change which value is shown.
An unavailable selected field stays in the picker so it can be removed; its
column has no value on tasks where the field is absent.

`list.default_view.group_by` puts a `Value (count)` header above each group.
Choose a list field or a rule grouping, or use `start` or `due` to group by
one end of the schedule. `start` groups into Earlier, Starts today, Starts
tomorrow, Starts in next 7 days, Starts later, and No start date. `due`
groups into Overdue, Today, Tomorrow, Next 7 days, Later, and No due date.
Other fields use the first-seen order, with missing values last.

#### Rule groupings

A rule grouping sorts tickets into sections you define with
[filter](#filtering) queries: each ticket joins the first section with a
`match` query it satisfies, and the rest go to **Other**, last. Sections keep
the order you list them in. The built-in `state` grouping sorts your work by
where it stands:

```toml
[[groupings]]
name = "state"

[[groupings.sections]]
label = "Needs me"
match = ["agent:waiting"]

[[groupings.sections]]
label = "In review"
match = ["pr:open", "pr:draft"]

[[groupings.sections]]
label = "Active"
match = ["agent:working", "git:dirty", "git:unpushed"]

[[groupings.sections]]
label = "Blocked"
match = ["blocked:any"]

[[groupings.sections]]
label = "Ready"
match = ["is:open"]
```

The built-in `now` grouping decides what [Now](#now) lists:

```toml
[[groupings]]
name = "now"

[[groupings.sections]]
label = "Needs reply"
match = ["new:mention", "new:comment"]

[[groupings.sections]]
label = "Agent waiting"
match = ["agent:waiting"]

[[groupings.sections]]
label = "Review feedback"
match = ["review:changes", "checks:failing"]

[[groupings.sections]]
label = "New to you"
match = ["new:ticket", "new:assigned"]

[[groupings.sections]]
label = "Updated"
match = ["new:change"]

[[groupings.sections]]
label = "Waiting on others"
match = ["waiting:reply", "review:pending", "blocked:any"]
folded = true
```

A section with `folded = true` starts folded until the list remembers its own
folds; `-` opens it.

Add your own `[[groupings]]` the same way; each joins the `b` picker and can
be a `list.default_view.group_by` or a saved view's grouping. A grouping
named like a built-in one replaces it, so copy `state` or `now` above, or
uncomment it at the end of the generated `config.toml`, to change it.
Names must be unique, each section needs a label (not `Other`) and at least
one query, and a query with an unknown key, such as `agnet:waiting`, is an
error rather than title words.

`list.default_view.sort.by` sorts tickets within each group without changing
group order, or the whole list when ungrouped. Press `B` to pick a field and direction.
Start and due dates sort chronologically. `schedule` sorts by start date,
using the due date when a ticket has no start, then breaks ties by due date.
Other fields sort alphabetically,
ignoring case. Equal values keep Asana order. Missing or invalid dates sort last in both
directions. Pinned tickets keep their own order at the top. Sorting persists
per project and is included in saved views.

Press `-` to fold a group to its header, which keeps its count. The cursor
stops on a folded header, and `-` or `enter` opens it again; `+` folds every
group except the selected one, or opens them all. Pinned, Viewing, and New
always stay open, and selecting a ticket in a folded group, such as from
search, history, or `i`, opens that group. Folds persist per project, are
included in saved views, and clear when the grouping changes.

Custom fields are separate Asana objects, so two can share a name (for example
one per project). When that happens, asanamate uses the one attached to the
active project; otherwise the first with a value. Writes never guess:
`asanamate field` needs `--project` (actions pass it automatically). For example:

```toml
[list]
layout = "multi"
fields = ["section", "Status", "Branch Name", "due"]
```

Configs written by older versions of setup list repos with a generated
`find` command. It keeps working; to switch to the built-in listing, replace it
with the directory it searched:

```toml
[repo_source]
root = "~/code"
```

To pick repos from sesh or zoxide instead:

```toml
[repo_source]
command = "sesh list -z"
```

### Themes

`[theme] name` picks a built-in theme, a theme file, or
`auto`, which asks the terminal for its background color and uses
`theme.auto.dark` or `theme.auto.light` in `settings.toml`. The defaults
`ansi-dark` and `ansi-light` use ANSI color
numbers, so they follow your terminal's color scheme. These 47 additional
presets ship as separate TOML files in release archives and the source
checkout. The installation steps run `install-themes.sh`, which copies them
to `themes/<name>.toml` next to `config.toml`. It respects `XDG_CONFIG_HOME`
and keeps existing files, including any edits you made:

| Family | Dark presets | Light presets |
|---|---|---|
| One | `one-dark` | `one-light` |
| Monokai | `monokai` | |
| Tokyo Night | `tokyo-night`, `tokyo-storm`, `tokyo-moon` | `tokyo-day` |
| Sonokai | `sonokai`, `sonokai-andromeda`, `sonokai-atlantis`, `sonokai-maia`, `sonokai-shusia`, `sonokai-espresso` | |
| Dracula | `dracula` | |
| Nord | `nord` | |
| Gruvbox | `gruvbox-dark` | `gruvbox-light` |
| Gruvbox Material | `gruvbox-material-dark` | `gruvbox-material-light` |
| Catppuccin | `catppuccin-mocha`, `catppuccin-macchiato`, `catppuccin-frappe` | `catppuccin-latte` |
| Solarized | `solarized-dark` | `solarized-light` |
| Rosé Pine | `rose-pine`, `rose-pine-moon` | `rose-pine-dawn` |
| Kanagawa | `kanagawa-wave`, `kanagawa-dragon` | `kanagawa-lotus` |
| Everforest | `everforest-dark` | `everforest-light` |
| Nightfox | `nightfox`, `carbonfox` | `dayfox` |
| GitHub | `github-dark`, `github-dark-high-contrast` | `github-light`, `github-light-high-contrast` |
| Ayu | `ayu-dark`, `ayu-mirage` | `ayu-light` |
| Night Owl | `night-owl` | |
| Flexoki | `flexoki-dark` | `flexoki-light` |
| Palenight | `palenight` | |

`sonokai` uses Sonokai's default style. The five `sonokai-*` files use the
corresponding [upstream Sonokai styles](https://github.com/sainnhe/sonokai).
For example, set `name = "sonokai-espresso"` in `[theme]` for Espresso.
Everforest and Gruvbox Material use their default medium background. The
`github-*-high-contrast` presets suit low-vision use or bright rooms.

Each theme file's header names the upstream palette it adapts and that
palette's license. The license texts ship beside the theme files as
`themes/LICENSE.<family>`, such as `LICENSE.catppuccin` and
`LICENSE.tokyonight`.

To try themes without restarting, open visual settings with `s` and press `t`. The
theme picker lists every built-in theme and file in `themes/` beside a preview
of the highlighted one; `enter` applies it at once and keeps it for later
sessions in `settings.toml` as `theme.name`.

For a fixed preset in `settings.toml`:

```toml
[theme]
name = "tokyo-night"
```

To switch with the terminal background in `settings.toml`:

```toml
[theme]
name = "auto"

[theme.auto]
dark = "one-dark"
light = "one-light"
```

Presets adapt their palettes to the UI roles and reading pane Markdown.
Each preset also sets its own background and default text color while asanamate
runs, with a darker background for panes without focus. Dark presets draw the
focused pane slightly brighter than their upstream palette, to set it apart.
Your terminal's colors return when asanamate exits or opens an editor. To keep
your terminal's background, such as a transparent one, press `s`, then `b`, or
set `theme.background = false` in `settings.toml`. `ansi-dark` and `ansi-light`
always keep it. Terminals that cannot change their default colors ignore the
background. Palette references live in each standard
theme file under the repository's `themes/` directory. Standard themes are
not embedded in the binary; selecting one requires its installed file.

A theme file is `themes/<name>.toml` next to `config.toml`; the names
`auto`, `ansi-dark`, `ansi-light`, `dark`, and `light` are reserved. Edit a
standard file directly or copy it under another name. Setup and `asanamate config update` write
`themes/example.toml.example` to start from:

```toml
base = "dark"            # built-in theme for every color this file leaves out

[colors]
background = "#1a1b26"   # "#rrggbb" only; leave both out to keep the terminal's
foreground = "#c0caf5"
background_inactive = "#12131b" # panes without focus
accent = "#7aa2f7"
selection = { fg = "#bb9af7", bold = true }

[colors.mode]
normal = { fg = "#1a1b26", bg = "#7aa2f7", bold = true }

[colors.markdown]
link = { fg = "#7dcfff", underline = true }
```

Colors layer in order: the built-in base, the theme file, then `[colors]` in
`config.toml`. Each style field (fg, bg, bold, ...) layers on its own, so
`accent = "#ffffff"` keeps the theme's bold. Unset `header`, `selection`, and
`mode.normal` use `accent`; unset `mode.filter` uses `warn`. A mode pill
without a background is drawn reversed.

Project markers in the sidebar, ticket header, and Details, and enum custom
field values use `colors.asana` hue families. Asana dark and light shades
share the same family. Unset red, orange, yellow, green, teal, blue, purple,
pink, and gray use the foreground of `error`, `pinned`, `warn`, `ok`,
`working`, `accent`, `viewing`, `viewing`, and `muted`, respectively. Unknown
or unset Asana colors have no marker.

Leading bracket tags such as `[MOCPA]` use a stable color from `title_tags`
(case-insensitive), which defaults to `authors`. Set `title_tags = []` to
disable tag colors. Branch custom fields use `branch`, defaulting to the
`viewing` foreground. Existing themes need no new keys. Selected bars retain
their selection colors.

For example, in either a theme file or `config.toml`:

```toml
[colors]
branch = "#baa0f8"
title_tags = ["#78cee9", "#baa0f8", "#e3d367"]

[colors.asana]
orange = "#f3a96a"
pink = "#f76c7c"
```

| Role | Used for |
|---|---|
| `background`, `foreground` | the whole screen's background and default text, as one `#rrggbb` color each; set both. Unset keeps the terminal's; `theme.background = false` ignores them |
| `background_inactive` | the background of panes without focus, and of every pane behind a dialog, as a `#rrggbb` color. Unset draws all panes alike; `theme.background = false` ignores it |
| `accent` | informational status messages, reader headings, focused panel border, NORMAL and VIEWS pills |
| `border` | unfocused panel and card borders |
| `muted` | secondary text: distant due dates, list fields, and tickets in the Later and No due date groups |
| `highlight` | bar selection and the Places panel cursor |
| `ok`, `warn`, `error` | warning and error status messages (`warn`, `error`), due-date urgency, Today and Overdue group headers, positive time logged today (`ok`), and applied filter text (`warn`) |
| `working` | working coding agents |
| `header`, `selection` | group headers, selection marker |
| `pinned`, `viewing` | Pinned and Viewing section headers |
| `reacted` | comment reactions you made, drawn as pills |
| `new` | `NEW` badge on My Tasks tickets changed since you last viewed them |
| `more` | `+N more` badge on Activity events in a row on one ticket |
| `branch` | branch column, ticket header chip, and Details branch field |
| `title_tags` | stable colors for leading bracket tags in ticket titles; defaults to `authors` |
| `asana.red`, `.orange`, `.yellow`, `.green`, `.teal`, `.blue`, `.purple`, `.pink`, `.gray` | Asana project markers and enum option colors; `.purple` also colors a list subtask's marker and parent name |
| `authors` | comment authors' dots and gutters and `initials` badges, cycled |
| `mode.normal`, `mode.filter`, `mode.read`, `mode.edit` | statusline mode pills |
| `markdown.text`, `.heading`, `.h1`, `.link`, `.code`, `.code_block`, `.quote`, `.rule` | reading pane Markdown, on top of glamour's dark or light style |

Status messages begin with an information, warning, or error icon, following
the selected `symbols` set. Informational messages include progress and success
updates; warnings report unavailable choices or partial results; errors report
failed operations. These use the existing `accent`, `warn`, and `error` colors.

Info and warning messages briefly appear in a bordered toast covering the bottom
right of the statusline: 4 seconds for info, 6 seconds for warnings. A new
message replaces the toast. The border briefly highlights unless reduced motion
is enabled; the toast never takes focus or moves the panes. Routine progress
stays in the statusline. The latest message remains there after the toast closes
and while navigating.

Errors open an acknowledgment modal. Unrelated errors wait until the current
editor or picker closes; errors belonging to an editor stay inline. Repeated
identical background failures do not reopen a modal until that source recovers.
Press `y` to copy the full modal message without dismissing it; remap
these keys with `keys.notice.copy`.

Background connection failures use a separate network indicator beside the
auto-update interval instead of modals, toasts, or Status history. A network icon
(`⇄` in Unicode, Wi-Fi in Nerd Font, `(net)` in ASCII) precedes the status symbol:
gray `?` means no successful refresh yet, green `●` means connected, yellow `◐`
means reconnecting, and red `○` means unavailable for at least 30 seconds. ASCII
uses `?`, `+`, `~`, and `x`. Colors follow the theme's muted, OK, warning, and error
roles. The indicator reports Asana reachability, not the system's Wi-Fi state.

Open **Settings & tools > Connection status** (`,`, then `c`) for the last
successful check, current outage duration, failed attempt count, and latest
error. **Retry now** (`r`) refreshes Asana and checks enabled agents without
closing the menu; automatic refresh also continues there. Agent health is shown
separately and never changes Asana's
indicator; agent polling timeouts also stay out of ordinary notifications.
Repeated failures share one outage entry. Outages lasting less than 30 seconds
disappear on recovery; the latest 20 outages per source stay in memory for this
session. Select an entry, or press `y`, to copy its details. Successful refreshes
clear the indicator automatically. Failed writes, authentication and permission
errors, invalid responses, and other command failures still report errors normally.

Open Settings & tools (`,`), then Status history (`n`) to search the latest 100 messages
from this session, newest first, with timestamps and severity. Consecutive
identical messages share an entry with a repeat count. Selecting an entry copies
its full text to the clipboard. Press `y` to copy the highlighted message
without closing history (`keys.picker.copy`); while searching, use `ctrl+y`
or leave search with `esc` first. Progress is excluded. History stays in memory
and is discarded when the app exits; it is not written to `actions.log` or state.

### Time tracking (optional)

Harvest support is the bundled `asanamate-hrvst` provider (see [Install](#install)).
It calls Harvest API v2 directly; Node.js, npm, and hrvst-cli are not required.

1. Put `asanamate-hrvst` on `PATH`.
2. Create a personal access token at <https://id.getharvest.com/developers>.
   Export `HARVEST_ACCESS_TOKEN` in the environment that starts asanamate.
   Note the account ID; optionally export it as `HARVEST_ACCOUNT_ID`.
   Never put the token in config or command arguments.
3. Run `asanamate-hrvst setup`. It verifies your user and account with read-only
   requests, asks which capabilities to enable, and lists tasks by name, ID,
   and number of eligible projects. Feed-only setup skips task selection.
   Review and confirm nonsecret settings before saving. Setup never creates
   time entries or edits core config or shell startup files. Current exports
   do not persist into future shells.
4. Open `asanamate config` and merge the chosen snippets into existing tables;
   preserve custom providers and other feed commands. Do not duplicate tables:

```toml
[time_tracking]
id = "hrvst"
command = "asanamate-hrvst"

# Optional: add to existing feed.commands, preserving other commands.
[feed]
commands = ["asanamate-hrvst"]
```

Provider settings live in `$XDG_CONFIG_HOME/asanamate/harvest.toml`, default
`~/.config/asanamate/harvest.toml`, beside core config:

```toml
account_id = "123456"
task_id = "987654"
```

Both keys are optional; missing file means empty defaults. Present values must
be quoted positive numeric IDs. Unknown keys or malformed files fail with their
path. No secrets belong here. Setup saves with private permissions and atomic
replacement, backs up changed files as `harvest.toml.yyyy-mm-dd--hh-mm-ss.bak`
(adding `-2`, `-3`, ... when that name is taken, never overwriting a backup),
refuses concurrent edits, and writes nothing when values are unchanged. Cancellation or validation/network failure keeps settings.

`HARVEST_ACCOUNT_ID` overrides saved `account_id`. If any native credential
input exists (either environment variable, even empty, or saved account ID),
a complete valid native token/account pair is required; no legacy fallback
occurs. Otherwise the existing `~/.hrvst/config.json` login is read without
requiring hrvst-cli. Tokens are never copied. Legacy-only setup can explicitly
retain that login and saves no native account ID. Existing commands, provider
ID `hrvst`, and remembered choices continue working unchanged.

`--task-id ID` overrides saved `task_id`, including existing commands such as
`command = "asanamate-hrvst --task-id 987654"`. To adopt the saved default,
remove that flag yourself. Only form/log need a task; summary/feed do not.

`asanamate-hrvst check` validates local settings and credentials without network
access, reports remote access unverified, and succeeds without a default task.
`asanamate-hrvst check --online` explicitly verifies account/user identity and
assignments with read-only requests. Verify first use by opening `t` on a ticket
and pressing Esc without submitting, or checking today's feed. Entry creation
always requires a separate explicit form submission.

To disable tracking, remove the `[time_tracking]` keys. To disable the Harvest
feed, remove only its command from `feed.commands`. Restart after edits. To
remove native credentials, unset both environment variables in your launch
environment and remove `account_id` (or the provider file). Remove the legacy
login only if you also want to discard that fallback; revoke tokens in Harvest
when needed. Core browsing works independently of Harvest.

To be asked for time when you hand a ticket off, add these [hooks](#hooks).
Assigning a ticket to someone else or completing it then opens the log time
form; `esc` skips it. Unassigning, assigning to yourself, and reopening never
ask.

```toml
[[hooks]]
on = "assign"
when = "-assignee:@me -assignee:none"
run = "log_time"

[[hooks]]
on = "complete"
run = "log_time"
```

Press `t` on a ticket. If ticket belongs to several Asana projects, choose one.
The form shows the Harvest projects where your task is active, the task under
its real name, decimal hours, and the date; an error naming the task ID means
it is not active on any of your projects. Above the fields, it shows today's
hours per Harvest client, most first and including running timers, then this
ticket's tracked time. Press
Enter to edit a field, Tab to move, and Ctrl+S to log. Project and task choices
are remembered per Asana project after a successful log; hours starts empty,
and the date starts as today. Type the date as `YYYY-MM-DD` or `date -d` text
such as `yesterday` (relative dates need GNU date; see the CLI notes in
[Writing back to Asana](#writing-back-to-asana)).
Harvest notes contain ticket title; external reference links to Asana ticket
and chosen Asana project.

The ticket's header shows the time tracked after a clock icon, below the
local repo information; the Markdown reader shows it as **Time tracked**. It
shows total time first, then today's time: **3h 45m · 1h 15m today**. Today uses your
local calendar date and the entry's logged date, so backdated entries count
only toward the total. Providers without daily totals show only the total.
Both values use unrounded time from stopped entries linked to that exact ticket,
across projects and visible to your authenticated
account. Harvest permissions may limit this to your own entries. Running timers
and older entries without the ticket's external reference are excluded. The
summary refreshes with ticket details and after a successful log. Loading,
zero logged time, unsupported retrieval, and unavailable retrieval are distinct;
a lookup failure does not prevent reading the ticket or logging time.

Other trackers can implement the same protocol: the command reads one JSON
request (`form`, `log`, or an optional `summary`) on stdin and prints a JSON
reply. See [Time tracking](docs/extensions.md#time-tracking) for the request
and reply formats. Use a different provider `id` when changing trackers so
saved choices stay separate.

### Project links (optional)

A project links command tells asanamate where an Asana project lives in other
systems: its git repository and its time tracking project. When the repo
picker opens for a project without a linked repo, local repos whose remote
matches come first, marked `suggested`, with the cursor on the first; Enter
links it as if you had picked it. The time form preselects the suggested
tracker project unless you chose another one before. asanamate only reads
these links; it never writes them back. A lookup failure shows in the picker
or status line, and the picker and form work without suggestions.

Set the command in the config:

```toml
[project_links]
command = "your-provider"
```

imarc staff can use `asanamate-hub`, a provider for imarc's
[Hub](https://hub.imarc.net). It lives in the private
[imarc/asanamate-hub](https://github.com/imarc/asanamate-hub) repository,
whose README covers installing and linking it.

Other systems can implement the same protocol: the command reads one JSON
request on stdin and prints the project's links. See
[Project links](docs/extensions.md#project-links) for the formats.

### Pull requests (optional)

asanamate can show which pull requests belong to each ticket and where they
stand: open, draft, merged, or closed; checks passing, failing, or pending;
approved, changes requested, or waiting on a required review. GitLab merge
requests count as pull requests everywhere below. asanamate only reads them;
it never creates, merges, approves, or comments on one.

A pull request belongs to a ticket when its head (source) branch is the
ticket's branch (`$ASANAMATE_BRANCH`), or when its description links the
ticket's Asana task. Only tickets with a [linked repo](#keys) (`L`) are
looked up, since the repo's remotes say which host to ask.

Setup:

1. Install the bundled providers from the release archive (see
   [Install](#install)): `asanamate-github` for GitHub and GitHub
   Enterprise, `asanamate-gitlab` for GitLab.com and self-managed GitLab.
2. Install and log in to the host's CLI: [gh](https://cli.github.com) with
   `gh auth login`, or [glab](https://gitlab.com/gitlab-org/cli) with
   `glab auth login`. Log in once per GitHub Enterprise or self-managed
   GitLab host with `--hostname <host>`. The CLI keeps the token;
   asanamate never sees it.
3. List the providers you use:

   ```toml
   [pull_requests]
   commands = ["asanamate-github", "asanamate-gitlab"]
   ```

4. Link each project's repo with `L`, then restart asanamate.
   `asanamate extensions check github` (or `gitlab`) checks the CLI's login.

Each provider answers only for the repos on its host and skips the rest, so
list both when your repos live on both. A provider for another host, such as
Bitbucket or Gitea, goes in the same list next to them; see
[Pull requests](docs/extensions.md#pull-requests) for the protocol. When two
providers return the same pull request for a ticket, it shows once.
GitLab reports changes requested and missing approvals but not approval, so
`review:approved` matches GitHub pull requests only.

What shows where:

- **Reader:** a **Pull requests** section, after the details and before the
  description, lists each one as
  `#42 open · checks failing · changes requested  Fix login redirect`
  (GitLab: `!42`). Tab to one and press `enter` to open it in the browser;
  the jump menu (`'`) reaches the section with `p`. The markdown view lists
  them as links.
- **Filters:** `pr:`, `checks:`, and `review:` (see [Filtering](#filtering)),
  in `/`, saved views, hooks' `when`, and groupings.
- **Groupings:** the built-in `state` grouping puts a ticket with an open or
  draft pull request under **In review**, and [Now](#now) lists one with
  changes requested or failing checks under **Review feedback**.

The lookup runs with the [Feed panel](#feed-panel)'s refresh: when a list
loads, every `feed.refresh_interval`, and on reload (`r`). Each provider
lists a repo's recent pull requests once per run, not once per ticket. A
provider that fails keeps its previous results, and the Feed panel's summary
shows `pull requests failed`; `asanamate doctor <task-gid>` runs each provider
for that ticket and shows its errors.

## Actions

Press `A`, or choose **Build / edit actions** in Settings & tools (`,`, then `a`).
Choose **Create action** or an existing action. The builder provides every
standard action setting, including ordered form fields and select options.
Use j/k or arrows to move, Enter to edit, and Ctrl+S to accept a text
edit. Press `/` to search the current menu; Escape clears search and returns
to navigation. Outside search, Escape returns or discards the draft.
Help below the list starts with `nf-fa-circle_info` (`\uf05a`) for Nerd Font
symbols, or `(i)` for Unicode/ASCII, and describes the selected setting. It
stays visible in text editors. In particular, leaving **Input title** blank
disables free-text input.
The command editor supports multiple lines. Escape cancels a text edit or
returns from a nested form; changes remain in the draft. At the action form,
Ctrl+S or **Save action** validates and saves; Escape discards the draft.

New filenames must end in `.toml` and stay inside the actions directory.
Existing filenames stay fixed. Saved actions become available immediately.
The builder rejects duplicate shortcuts within a context and files changed
externally since opening. Saves from multiple builder sessions are serialized;
retry if another session is saving. Edits rewrite TOML formatting and comments,
but preserve the complete original in a timestamped `<filename>.<time>.bak`
file beside it. Backups are ignored by action loading. Opening and accepting an unchanged
command preserves its original text. Editing commands with tabs or control
characters requires acknowledging the text editor's whitespace conversion.

Each action is its own file in `~/.config/asanamate/actions/`, next to
`config.toml`. Every `*.toml` file there loads in file name order, so prefixes
such as `10-` and `20-` set the menu order. Other files, such as the
`pager.toml.example` and `claude-tmux.toml.example` that setup writes, are
ignored until renamed. Setup never overwrites an action file. A file holds one action,
with its keys at the top level:

```toml
# actions/claude.toml
name = "Start Claude"   # shown in the menu
key = "c"               # one character
mode = "background"     # foreground | background | exit
repo = true             # resolve the ticket's repo and run inside it
context = ""            # "" (everywhere) | "comment"; see below
command = '''git switch "$ASANAMATE_BRANCH" 2>/dev/null || git switch -c "$ASANAMATE_BRANCH" &&
tmux new-window -c "$ASANAMATE_REPO" -n "$ASANAMATE_SLUG" -e "ASANAMATE_TICKET_MD=$ASANAMATE_TICKET_MD" -e "ASANAMATE_GID=$ASANAMATE_GID" -e "ASANA_SESSIONS_TASK=$ASANAMATE_GID" 'claude "$(cat "$ASANAMATE_TICKET_MD")"' '''
confirm_writes = false  # optional per-action override
block = false           # background only: loading modal until the command exits
refresh = true          # reload the ticket after the command exits
```

Commands run with `/bin/sh -c`. Ticket data is available only through
environment variables and files. Always reference the variables, and never
paste ticket text into the command, because ticket content is untrusted.

Common variables are `$ASANAMATE_GID`, `$ASANAMATE_TITLE`,
`$ASANAMATE_BRANCH`, `$ASANAMATE_REPO`, and `$ASANAMATE_TICKET_MD` (the full
ticket as Markdown). [Actions](docs/extensions.md#actions) lists every
variable, the ticket files, and how output and exit status are handled.

Modes:

- `foreground`: suspends the TUI, runs in the same terminal, and resumes.
- `background`: runs detached. Output goes to `~/.local/state/asanamate/actions.log`.
- `exit`: quits asanamate, then runs the command. Best for popups.

Blocking and refresh: after a foreground or background action exits,
asanamate reloads the ticket so changes the command made, such as a branch
name written with `asanamate field`, show at once. Set `refresh = false` to
skip that. Set `block = true` on a background action to cover the TUI with a
loading modal until the command exits; esc closes the modal early, and the
command keeps running. `block` defaults to `false` and works only with
`mode = "background"`.

Context: an action with `context = "comment"` appears only when a comment is
highlighted in the cards view, listed before the other actions. Press `space`
or `a` on a comment to open the menu. Its key may repeat a key of an
everywhere action; the comment action wins while a comment is highlighted.

```toml
# actions/reply.toml
name = "Reply to comment"
key = "r"
context = "comment"
input = "Reply"
command = '''{ printf '> %s wrote:\n\n' "$ASANAMATE_COMMENT_AUTHOR"; printf '%s\n' "$ASANAMATE_COMMENT_TEXT" | sed 's/^/> /'; printf '\n'; cat "$ASANAMATE_INPUT_FILE"; } |
asanamate comment "$ASANAMATE_GID" -'''
```

Input: set `input` to a title, and asanamate asks for free-form text right
before running the action. Enter adds a newline, ctrl+s runs, and esc cancels.
Leaving it empty is fine. Each action run has its own input file and ticket
snapshot, so another run on the same ticket cannot overwrite its context.
For example, to put notes above the ticket in
Claude's first prompt:

```toml
# actions/claude-notes.toml
name = "Start Claude with notes"
key = "C"
mode = "background"
repo = true
input = "Notes for Claude"
command = '''git switch "$ASANAMATE_BRANCH" 2>/dev/null || git switch -c "$ASANAMATE_BRANCH" &&
p="$ASANAMATE_INPUT_FILE.prompt" &&
{ [ -s "$ASANAMATE_INPUT_FILE" ] && { cat "$ASANAMATE_INPUT_FILE"; printf '\n\nTicket information below.\n\n'; }; cat "$ASANAMATE_TICKET_MD"; } > "$p" &&
tmux new-window -c "$ASANAMATE_REPO" -n "$ASANAMATE_SLUG" -e "P=$p" -e "ASANAMATE_GID=$ASANAMATE_GID" -e "ASANA_SESSIONS_TASK=$ASANAMATE_GID" 'claude "$(cat "$P")"' '''
```

Actions can use the same form spec with static fields in TOML. Answers reach
the command through `ASANAMATE_PARAM_<ID>`:

```toml
# actions/deploy.toml
name = "Deploy"
key = "D"
command = '''deploy --target "$ASANAMATE_PARAM_TARGET" --replicas "$ASANAMATE_PARAM_REPLICAS" \
  --dry-run="$ASANAMATE_PARAM_DRY_RUN" --note "$ASANAMATE_PARAM_NOTE"'''
[[form.fields]]
id = "target"
label = "Target"
type = "select"
remember = true
default = "stage"
[[form.fields.options]]
id = "stage"
name = "Staging"
[[form.fields.options]]
id = "prod"
name = "Production"
[[form.fields]]
id = "replicas"
label = "Replicas"
type = "number"
default = "2"
[[form.fields]]
id = "dry_run"
label = "Dry run"
type = "bool"
default = "true"
[[form.fields]]
id = "note"
label = "Note"
type = "string"
```

Each field has an `id`, a `label`, a `type`, and an optional `default`:

| Type | Value passed to the command | `default` |
|---|---|---|
| `select` | the chosen option's `id`; needs `options` | an option `id` |
| `bool` | `true` or `false`; enter toggles it | `"true"` or `"false"`; `"false"` when omitted |
| `number` | any decimal, such as `-1` or `2.5` | a decimal |
| `string` | any single-line text; may be empty | any text |
| `hours` | positive decimal hours | not allowed |
| `date` | `YYYY-MM-DD`; typed as a date or `date -d` text such as `+1 day` | a `YYYY-MM-DD` date; today when omitted |

Write `default` as a TOML string, even for `bool`, `number`, and `date`
(`default = "true"`). Every field except `string` needs a value before the
form submits. Only `select` takes `options` and `remember`.

Remembered action choices use the chosen Asana project and action key. They
are saved when the form is submitted. Existing `input` actions keep their text
box; an action can use both.

For choices that change between runs, set `form.command` instead of static
`form.fields`. The command returns the same control spec as JSON; asanamate
shows its normal form, then passes submitted values as `ASANAMATE_PARAM_<ID>`.
Choosing a select option does not run the action; submit the form with `ctrl+s`.

```toml
name = "Resume conversation"
key = "r"
mode = "foreground"
command = 'node ~/.config/asanamate/helpers/resume-agent.mjs'

[form]
command = 'node ~/.config/asanamate/helpers/resume-agent.mjs form'
```

The example assumes your own helper implements both commands. See the
[dynamic form contract](docs/extensions.md#dynamic-action-forms) for the
request, response, and error handling.

| Form key | Default | Purpose |
|---|---|---|
| `form.command` | `""` (off) | Load fresh controls from a JSON command before each run |
| `form.fields` | empty | Static controls; cannot be combined with `form.command` |

**tmux note:** `tmux new-window` and `split-window` run their command in the
tmux server's environment, so `ASANAMATE_*` variables do not reach them. Pass
the ones you need with `-e NAME="$NAME"`, as in the example above.

The active project is the one picked for the repo when `repo = true`.
Otherwise it is the project you are viewing (if the ticket is in it), or the
ticket's only project.

Repo resolution: the first time a project's ticket runs a `repo = true` action,
you pick a repo from `repo_source` or type any path (`/`, the path, then
`ctrl+s`). asanamate
remembers it. Tickets in several projects always ask which project to use.
A ticket given its own repo with `L` (**This ticket only**) uses that repo
instead, skips the project question, and leaves every project link as it is.
The reading pane's header shows the local repo such an action will run in,
when it will not ask: the ticket's own repo, else its only project's link.

More examples:

```toml
# actions/branch.toml
name = "Create branch and record it"
key = "b"
mode = "foreground"
repo = true
command = '''git switch -c "feature/$ASANAMATE_SLUG" && asanamate field "$ASANAMATE_GID" "Branch Name" "feature/$ASANAMATE_SLUG"'''
```

```toml
# actions/session.toml
name = "Jump to repo session"
key = "s"
mode = "exit"
repo = true
command = 'sesh connect "$ASANAMATE_REPO"'
```

## Hooks

A hook opens a prompt or runs an [action](#actions) when something happens to
a ticket. Add `[[hooks]]` tables to `config.toml`; matching hooks run in file
order.

```toml
# Ask for a branch the first time you open a ticket without one.
[[hooks]]
on = "ticket_open"
when = "is:open branch:none"
once = true
run = "edit:branch"

# Open a tmux window for new activity on your tickets tagged agent.
[[hooks]]
on = "new_activity"
when = "assignee:@me tag:agent"
once = true
run = "action:tmux-open"
```

**Events** (`on`) happen only in the running TUI. CLI writes such as
`asanamate complete` raise none.

- `ticket_open`: the reader gains focus on a ticket (`enter`, `2`, or
  `tab`/`l` landing on it), or a ticket opens in the reader from Activity, the
  Feed panel, ticket history, ticket search, an Asana task link, or the jump
  menu. Moving the list selection and starting a comment do not count.
- `assign`: a TUI assignment succeeds, from the edit menu, **Edit multiple**,
  or a comment's staged edits. `when` sees the new assignee.
- `complete`: a TUI edit completes a ticket. Reopening never counts.
- `new_activity`: an [Activity](#activity) scan finds a related event that is
  new to its cache: not your own, not automatic, and not from the first scan
  that fills an empty cache. With `activity.refresh_interval = "0"`, scans
  run only when Activity opens.

**Conditions** (`when`) use the [filter](#filtering) language, such as
`"is:open branch:none"`. Empty matches every ticket.

**Targets** (`run`):

- `log_time` opens the log time form (needs [time tracking](#time-tracking-optional)).
- `edit:<item>` opens an edit menu item: `title`, `description`, `section`,
  `field`, `assign`, `due`, `add_project`, `remove_project`, or `branch`.
- `action:<file>` runs `actions/<file>.toml` as if picked from the action
  menu. `$ASANAMATE_EVENT` holds the event name (empty from the menu); for
  `new_activity` on a comment, the `$ASANAMATE_COMMENT_*` variables describe
  that comment. A hook's background action stays in the background with
  `--exit-on-action`. `new_activity` hooks run only background actions with
  no form, input, repo, or agent.

**Rules:**

- At most one prompt opens per event, the first matching one; background
  actions all run. One write that both assigns and completes opens at most
  one prompt.
- A prompt never opens over another menu, input, form, or the comment
  composer. That hook skips and asks next time.
- An edit a hook opened raises no hook events.
- `once = true` counts a hook as done for a ticket when its prompt opens, so
  `esc` answers it too. Changing the hook's `on`, `when`, or `run` starts it
  fresh.

## Agents (optional)

asanamate can show coding agents that another tool is running, such as
[ccmux](https://github.com/motherskitchenblr2/ccmux), next to their tickets.
It is off until you set a command that lists them. For ccmux, use the
`asanamate-ccmux` adapter:

```toml
branch_field = "Branch Name"

[agents]
command = "asanamate-ccmux"   # runs `ccmux show --json`
```

`asanamate-ccmux` ships in the release archive next to `asanamate`; extract it
with `tar -xzf "$archive" asanamate-ccmux` and move it to `~/.local/bin/` too
(see [Install](#install)). It must be on the `PATH` asanamate runs with.
It does not install ccmux; without ccmux, the status line and `doctor` show
`ccmux not installed` with a link to it.

Or use any tool with a command that prints `<path>\t<status>[\t<target>[\t<title>]]`
per agent ([Agent sources](docs/extensions.md#agent-sources) has the details),
plus a mapping from its statuses to asanamate's states:

```toml
[agents]
command = '''my-agents --tsv'''

[agents.states]        # a status equal to a state name maps to it already
working   = ["running", "busy"]
waiting   = ["permission", "input"]
completed = ["done", "finished"]
idle      = ["sleeping"]   # anything unmapped is "unknown"
```

The command runs every 5 seconds. While the terminal is unfocused, including
a tmux pane that is not shown or not the active one, it pauses unless
`agents.background_interval` sets a slower interval, and it runs again when
focus returns. In tmux, this needs `set -g focus-events on`.

With `asanamate-ccmux`, a session that
finished a turn you have not looked at yet counts as `completed`, and an
agent's title is ccmux's session summary, else its first prompt (one line, cut
to 60 characters), else its pane title. Agents link by the branch and repo
ccmux reports, so a session in a nested repo links to the project around it.

### Explicit conversation links

To link agents by the ticket attached to their saved conversation instead of
relying on Git branches, use the separately installed
[asana-sessions](packages/asana-sessions/README.md) companion:

```toml
[agents]
command = "asana-sessions asanamate agents -- asanamate-ccmux"
```

An exact provider/session match supplies the task GID. Explicit links override
branch and repo matching; status and terminal focus still come from the agent
source. Agents without a conversation link or usable native identity keep
branch/repo matching. Conflicting links match no ticket. Metadata lookup
failures also use branch/repo fallback. No conversation configuration is
required. See [extension contract](docs/extensions.md#optional-conversation-links)
for limits and automatic fallback when the companion is not installed.

### Agent status

ccmux can report a busy session as `idle`, Codex sessions most of all.
`asanamate-ccmux` therefore gives an `idle` session the state its agent last
reported itself, when that report is newer than ccmux's:

- **Claude Code** keeps a file per running session in
  `$CLAUDE_CONFIG_DIR/sessions/` (else `~/.claude/sessions/`). The adapter
  reads it as is; nothing to install.
- **Codex** reports through a Codex hook. `asanamate-ccmux setup` adds
  `asanamate-ccmux hook codex` to `$CODEX_HOME/hooks.json` (else
  `~/.codex/hooks.json`), after asking, saving the old file as a timestamped
  `hooks.json.<time>.bak`. Codex asks you to trust the new
  hooks on its next start, and needs hooks on (`[features] hooks = true`). The
  Codex hook writes one file per session in `$XDG_STATE_HOME/asanamate/agents/`
  (else `~/.local/state/asanamate/agents/`), with the tmux pane Codex runs
  in. ccmux reports no session ID for Codex, so the adapter takes the one the
  hook last recorded from the session's pane; that ID links the agent to its
  saved conversation. The hook records a pane only when it runs inside that
  pane: Codex's shared app-server daemon runs hooks outside every pane, so
  its sessions record none. A pane without a recorded session then takes the
  ID from `codex resume <id>` in its command line, but only while the pane
  title still shows that thread's name, since `/new` switches threads
  without changing the command line. A pane running a plain `codex`
  under the daemon has no session ID, so it links by git branch and
  repository only.
  Without the hook, Codex states fall back to the Codex pane title, and are
  inaccurate or wrong when the title format changes.

  The Codex hook runs `asanamate-ccmux` by its full path. After you move or
  reinstall it somewhere else, run `asanamate-ccmux setup` again: it finds the
  old hook, including one that runs `asanamate hook codex` from before
  v0.2.0, and offers to replace it with the current path. Your other hooks
  stay, and the old file is saved as a timestamped `hooks.json.<time>.bak`
  again. To remove the Codex hook, delete the entries whose command ends in
  `hook codex` from `hooks.json`.

Any status other than `idle` from ccmux is passed on as is, so
`[agents.states]` can map it.

**Linking.** An explicit task GID from the agent source takes precedence.
Otherwise, a ticket matches every agent whose working directory has
`$ASANAMATE_BRANCH` checked out, in the ticket's own repo when set, else a
repo linked to one of the ticket's projects (worktrees count as their repo). A project shared across repos that
is linked to just one of them pulls that repo's agents into every ticket it
holds; press `L` to unlink it.

Agents missing from a ticket usually come down to one of these:

- `branch_field` is unset, or empty for the ticket, so the branch is the title
  slug rather than the branch you work on. When a set `branch_field` is
  empty, the reading pane warns, and actions whose command uses
  `$ASANAMATE_BRANCH` ask before running. A branch typed there, other than
  the fallback, is saved for the ticket and used from then on in place of
  `branch_field`. Set branch in the `e` menu edits or removes it.
- The repo is on another branch or a detached HEAD. When a ticket has no
  agents, the reading pane lists the agents in its repos and the branch each
  one is on. Start agents with an action that switches to `$ASANAMATE_BRANCH`
  first, like the Start Claude example in [Actions](#actions).

`asanamate doctor [<gid>]` prints the agents asanamate sees, with their branches
and repos, and for a ticket, its branch, linked repos, and why each agent in
them does or does not match.

**Display.** Linked agents appear right-aligned on the ticket's title line,
most urgent first; more than four show as grouped counts (`⚠1 ◐3 ●2`). The
header sums them up, and tickets with a waiting agent get a yellow title. The
reading pane lists the ticket's agents with their titles and directories.

| State | unicode | ascii | Meaning |
|---|---|---|---|
| waiting | `⚠` | `(!)` | needs you (question or permission prompt) |
| working | spinner (`◐` with reduced motion) | `(~)` | busy |
| completed | `●` | `(+)` | finished, not yet looked at |
| idle | `○` | `(-)` | nothing happening |
| unknown | `?` | `(?)` | status not in the mapping |

`symbols = "unicode"` (default on UTF-8 locales), `"nerd"` (needs a Nerd Font),
or `"ascii"` (default otherwise) also sets the ticket markers (`□`/`✓`,
`[ ]`/`[x]`). Override single states with `[agents.symbols]`, e.g.
`waiting = "!"`. `reduced_motion = true` stops the spinner; unset, asanamate
follows the OS setting (macOS Reduce Motion, GNOME animations).

**Filtering.** `agent:any`, `agent:none`, and `agent:<state>`, for example
`agent:waiting` for "what needs me".

**Actions.** Every action gets the most urgent linked agent in
`ASANAMATE_AGENT_*` and all of them in `$ASANAMATE_AGENT_TARGETS`. An action
with `agent = true` needs one: it runs directly for a single agent, asks which
one (by title) when there are several, and refuses when there are none.

```toml
# actions/agent.toml
name = "Start agent in a worktree"
key = "c"
mode = "background"
repo = true
command = '''ccmux spawn claude --cwd "$ASANAMATE_REPO" --worktree "$ASANAMATE_BRANCH" --detach --prompt "$(cat "$ASANAMATE_TICKET_MD")" &&
asanamate field --yes "$ASANAMATE_GID" "Branch Name" "$ASANAMATE_BRANCH"'''
```

```toml
# actions/jump.toml
name = "Jump to agent"
key = "j"
mode = "exit"
agent = true
command = 'ccmux switch "$ASANAMATE_AGENT_TARGET"'
```

**Agents modal.** `w`, or `enter` on the reader's Agents section, lists the
ticket's running agents, then its saved conversations when
[Conversations](#conversations-optional) is on. Set `agents.focus` to switch
to an agent from it. The command runs in the background with the same
`ASANAMATE_*` exports as an `agent = true` action:

```toml
[agents]
command = "asanamate-ccmux"
focus = 'ccmux switch "$ASANAMATE_AGENT_TARGET"'
```

Ticket text becomes the agent's prompt, so anyone who can edit a ticket can
steer the agent. Be careful combining this with auto-approved tools.

## Conversations (optional)

asanamate can find a ticket's saved Claude Code and Codex conversations and
resume one in the terminal, even when neither asanamate nor ccmux started it.
A conversation is linked to a ticket by a marker at the end of its title:

```text
Fix task sorting [asana:1234567890]
```

Add the marker by renaming the conversation in its provider, with
`asana-sessions link`, or with the package's optional plugins, which add it
when a prompt contains one task link. The lookup and opener come from the separate
[asana-sessions](packages/asana-sessions/README.md) package, which needs Node
22 or later. Install it, then turn the feature on:

```toml
[conversations]
command = "asana-sessions asanamate list"
open = "asana-sessions asanamate open"
```

This release supports conversation protocol version 1, which asana-sessions
0.1.x implements. The two have their own version numbers; they need not match.
Any program implementing the
[protocol](docs/extensions.md#conversation-history) works too.

**In the TUI.** Press `w` on a ticket (or `enter` on the reader's Agents
section). The modal lists the ticket's running agents first, then one row per
saved conversation, newest first: title, provider, last activity, `active`/`inactive`/`unknown`,
and whether it is archived; the highlighted row shows its native session ID,
directory, and branch. Pick a row to **resume it in this terminal**; quitting
the conversation returns to the same ticket. A conversation that a running
agent reports by the same provider and session ID shows once, as the agent;
picking it runs [`agents.focus`](#agents-optional) to switch to it rather than
resuming a second copy. The lookup runs when the modal opens, with the running
agents already shown. **Refresh** looks again, showing
the last result, marked stale, until the new one arrives. A lookup that failed
or found only part of the history says so, with the provider's message; it is
never shown as "No linked conversations."

To focus an existing session instead, add a focus command to your agents
configuration (merge this into an existing `[agents]` table):

```toml
[agents]
command = "asanamate-ccmux"
focus = 'ccmux switch "$ASANAMATE_AGENT_TARGET"'
```

The TUI refreshes the conversation link and agent source when you select a
conversation. An exact `(provider, session_id)` match with a focus target
runs `agents.focus` without closing asanamate or taking its terminal. An idle
agent is still an open session. Multiple matches ask which target to focus;
the selection is checked again before focusing. A successful lookup with no
usable match uses `conversations.open`, preserving its activity checks.
Lookup or focus failures stop the operation; they never automatically resume
another copy. Focus failures point to `actions.log` in the state directory.

Both adapters are replaceable: they share only native conversation identity.
The conversation provider does not call or depend on the agent provider.
The CLI's `conversation open` continues to use the foreground opener.

**From the CLI.** Neither command needs an Asana token or reads Asana:

```sh
asanamate conversations https://app.asana.com/0/123/456   # or a task gid
asanamate conversations 456 --json                        # version-1 JSON
asanamate conversation open 456 --provider claude --session <session-id>
```

`conversations` exits nonzero when the lookup failed or was incomplete, after
printing what it found; with `--json` a failure is a diagnostic from provider
`source`. `conversation open` never picks a conversation for you: it looks
again and opens only that exact conversation, if it is still linked to the
ticket. Its opener gets no ticket exports.

What to expect:

- History is local: only this machine's provider homes (`CLAUDE_CONFIG_DIR`,
  `CODEX_HOME`) are searched. Archived conversations are included.
- Resuming does not restore Git. The recorded directory and branch are
  context; if the directory is gone, the opener asks for another one.
- The opener refuses a conversation that is open elsewhere; return to the
  window that owns it. Claude conversations whose activity is unknown are
  refused too, because Claude Code does not stop two processes resuming one.
- Session IDs are the providers' own; they differ from ccmux or Paseo agent
  IDs. A running agent matches a saved conversation only when its agent source
  reports the native provider and session ID, as `asanamate-ccmux` does.
- The plugins only add markers. Disabling or removing them keeps every link,
  and lookup works without them.

## Writing back to Asana

```sh
asanamate comment [--yes] <gid> "Opened PR https://..."   # "-" reads stdin
asanamate comment [--yes] --file report.pdf <gid> "Report" # repeat --file for more
asanamate title [--yes] <gid> "New title"
asanamate description [--yes] <gid> "**Updated details**" # "-" reads stdin; "" clears
asanamate batch [--yes] <gid> '[{"kind":"assign","value":"Ann Lee"},{"kind":"due","value":"2026-10-01"}]'
asanamate edit-comment [--yes] <comment-gid> "Updated text" # "-" reads stdin
asanamate delete-comment [--yes] <comment-gid>             # permanently deletes it
asanamate move    [--yes] [--project <gid>] <gid> "In Review"
asanamate move    [--yes] --my-tasks <gid> "Later"          # a section of your My Tasks
asanamate field   [--yes] [--project <gid>] <gid> "Branch Name" feature/fix-login
asanamate assign  [--yes] <gid> "Ann Lee"                   # or me; "" unassigns
asanamate due     [--yes] <gid> 2026-10-01                  # "" clears the date
asanamate start   [--yes] <gid> 2026-09-28                  # "" clears the date
asanamate project add    [--yes] <gid> <project-gid>
asanamate project remove [--yes] <gid> <project-gid>
asanamate complete [--yes] [--reopen] <gid>                 # --reopen marks it incomplete
asanamate react   [--yes] [--remove] <comment-gid> 👍       # --remove takes it back
asanamate create  [--yes] [--project <gid> [--section "To Do"] | --parent <gid>] \
                  [--assignee "Ann Lee"] [--due 2026-10-01 [--start 2026-09-28]] \
                  [--notes <markdown | ->] "Fix login"
```

The TUI's edits run the same code, so each one is also a command here.

To leave a comment for yourself to review and post later, save it as a draft
instead. Drafts write nothing to Asana, so they need no `--yes`:

```sh
asanamate draft <gid> - < comment.md     # the comment box opens with this text
asanamate draft --exists <gid>            # exit 0 when a draft is saved, 1 when not
```

A task holds one draft. `asanamate draft` refuses to replace a saved draft, so
it never overwrites text you are still editing; post or discard that one
first.

`asanamate batch` takes a JSON array, or `-` to read it from stdin. Each change
has `kind` and `value`. Kinds are `title`, `description` (Markdown), `assign`,
`due`, `start`, `complete` (`"true"` or
`"false"`), `field` (`target` names the field), `move` (`project` selects the
project, or `"my_tasks"`), `project_add`, and `project_remove` (`target` is the
project gid). Empty values clear the description, assignee, dates, or a custom
field. Every change is validated before the first write, with one confirmation
for the batch. To add both dates to a task without a deadline, put the `due`
change before the `start` change.
Writes run in array order and stop on failure; the error reports how many saved.
Retry only the remaining changes. Comments use `asanamate comment` separately.

To add or edit a start date in the TUI, press `e`, then `D` for **Set start
date**. Enter a date in `YYYY-MM-DD` format or use relative text such as
`+1 day`. Press `ctrl+s` to save. Submit an empty value to clear the date.
The reader displays the start date next to the due date. Select **Start**
and press `enter` to edit it or add it to a task with a deadline. Asana
requires a due date or time when setting a start date. For CLI creation,
pair `--start` with `--due`.

To edit a ticket's title or description in the TUI, press `e`, then `t` for
**Edit title** or `n` for **Edit description**. Both start with the current
value; `ctrl+s` saves and `esc` cancels. Titles must be nonempty and one line.
Descriptions accept Markdown; submitting an empty description clears it.
Use `ctrl+e` to open the text in `$VISUAL` or `$EDITOR`. Unchanged text is not
written. Both fields are also available under **Edit multiple**.

Description edits preserve existing mentions and inline images through
`[name](asana:<gid>)` and `![](asana:<gid>)` links in the editor. Keep these
links to retain their Asana identity. New `@Full Name` mentions work like
comments. Description edits do not upload local images; use ordinary links
for new images. The CLI commands replace the entire title or description,
with `-` reading a description from stdin and `""` clearing it.

To edit a comment in the TUI, select it in the reader, press `enter`, then
`e` for **Edit**. If the comment preview is clipped, the first `enter` expands
it; press `enter` again for the menu. Edit appears only when Asana allows you
to edit that comment.
The editor starts with the comment's Markdown; submit saves to the same
comment, keeping its reactions. Failed saves keep your text. Edit drafts are
saved separately for each comment and do not replace a new-comment draft.
`asanamate edit-comment` replaces a comment's text by gid; `asanamate show
--format json <gid>` lists comment gids under `comments`. Both entry points
check Asana's current edit permission before writing and reject empty text.

To delete a comment, open the same menu and press `d` for **Delete…**, then
confirm **Delete**. The confirmation starts on **Cancel**; `esc` also cancels.
Delete appears alongside Edit for comments Asana allows you to edit. Deletion
permanently removes the comment and its reactions. The CLI equivalent is
`asanamate delete-comment [--yes] <comment-gid>`. Both entry points recheck
Asana's current edit permission before deleting; a failed deletion keeps the
comment visible and reports the error.

Existing mentions and inline images use `[name](asana:<gid>)` and
`![](asana:<gid>)` in the edit box. Keep these links to preserve their Asana
identity; remove them to remove the mention or inline image. Formatting,
ordinary links, `@Full Name`, and local image uploads work like new comments.

`asanamate create` prints only the new ticket's gid, so scripts can chain it
(`gid=$(asanamate create --yes "Fix login")`). Without `--project` or
`--parent`, the ticket goes to your My Tasks, assigned to you. `--parent`
makes a subtask and cannot be combined with `--project`. `--assignee` takes a
name or `me` like `asanamate assign`, and `--notes` takes the description in
Markdown like a comment (`-` reads stdin), without image uploads.

`asanamate assign` takes a workspace user's full name (case-insensitive), or
`me` for yourself, and refuses a name two users share. Dates, in `asanamate
due`, `create --due`, `field`, and the TUI, take `YYYY-MM-DD` or anything
`date -d` accepts, such as `tomorrow` or `+1 day`, and are saved as
`YYYY-MM-DD`. Relative dates need GNU date; on macOS, `brew install coreutils`
provides `gdate`, which asanamate uses when installed. `asanamate move
--my-tasks` works only on tickets assigned to you, since Asana shows a
ticket's My Tasks section only to its assignee. Wherever a command takes a
name (a section, field, option, or user), a gid works too.

`asanamate react` takes a comment's gid, which `asanamate show --format json
<gid>` lists under `comments`. Asana does not document writing reactions, so
asanamate reads the comment back after each one and fails if the reaction did
not change.

`asanamate field` takes the value as typed for text fields, a number, a date,
or an option name (case-insensitive). Multi-select and people
fields take a comma-separated list of option names or users' full names, such
as `"Frontend, Backend"`; the list replaces the field's current value. `""`
clears any field.

Each command asks on the terminal before writing unless `--yes` is given,
`ASANAMATE_CONFIRM_WRITES=0` (or `false`) is set, or `confirm_writes = false`.
`ASANAMATE_CONFIRM_WRITES=1` (or `true`) asks even when the config says not
to; any other non-empty value is an error. With no
terminal available (for example, a background action), a write that needs
confirmation is refused.

Comments from the CLI or TUI accept Markdown: `**bold**`, `*italic*`,
`~~strikethrough~~`, inline code, fenced code blocks, links, lists, blockquotes,
and pipe tables. Tables become native Asana tables, with the Markdown header
as the first row; column alignment is not preserved.
Put code fences on their own lines:

````markdown
Here are the values:

```json
{"enabled": true}
```
````

For multiline CLI comments, use stdin so the shell does not interpret backticks:

```sh
asanamate comment <gid> - <<'COMMENT'
**Example**

```json
{"enabled": true}
```
COMMENT
```

Code and link text do not expand `@Full Name` mentions. Raw HTML stays literal.
Headings become bold. Lists inside quotes and code blocks or quotes inside
lists are flattened to supported formatting.

A local image, `![](~/Desktop/shot.png)`, is attached to the task and shown
inline in the comment; a comment can be only an image. Paths are relative to
the working directory, `~/` is your home directory, and a path with spaces
needs angle brackets: `![](<~/My Shots/a.png>)`. Only image files qualify, up
to 100 MB each. The confirmation lists the files to upload. Asana adds an
"attached" entry to the task's activity for each upload; asanamate deletes it
after posting, so the image shows only in the comment and stays in the task's
attachments. Images on the web
(`https://...`) keep only their alt text. In the TUI comment box, `alt+v`
saves the clipboard image to a temporary file and inserts its Markdown.

User mentions display their names without profile links. Other links stay intact.
Fenced code blocks preserve whitespace but do not add syntax highlighting.

In a comment (from the CLI or the `e` menu), `@Full Name` mentions a
workspace user and notifies them, the same as in Asana. Matching ignores case
and picks the longest name that fits, so `@victoria andersen` tags Victoria
Andersen even if a Victoria also exists. An `@` inside a word, or one that
matches no one or two people with the same name, stays as plain text.

In the TUI comment box, typing `@` and a letter suggests up to five people
from the workspace, whose names start with what you typed or have a word that
does. `down`/`up` move, `tab` or `enter` inserts the selected `@Full Name`,
and `esc` closes the suggestions. A person whose name another user shares is
inserted as a `[@Name](asana:<gid>)` link so the right person is mentioned.

## tmux

```tmux
# Popup (pair with exit-mode actions)
bind-key A display-popup -E -w 90% -h 90% asanamate
# Quick-pick popup: list only
bind-key T display-popup -E -w 60% -h 60% "asanamate --hide-preview --exit-on-action"
# Pane (pair with background actions)
bind-key a split-window -h asanamate
# Needed for inline images inside tmux
set -g allow-passthrough on
```

## Troubleshooting

`asanamate doctor` checks what browsing needs, without running actions or
writing anything: the config and actions load, the token is accepted, and
the workspace is reachable. For optional features it checks less:

- `error` lines block browsing: an invalid config, a missing or rejected
  token, or an inaccessible workspace. `doctor` exits nonzero when any appear.
- `warning` lines name a missing tool and the feature that needs it. An `ok`
  tool is on your `PATH`; `doctor` does not try it.
- `repo_source` lists the repos in `repo_source.root`; a custom
  `repo_source.command` is `unchecked`.
- Recognized extensions reuse `asanamate extensions check <id>` checks. Harvest and
  Hub checks confirm local credential availability without contacting either
  service. ccmux checks its local session list. `connection unverified` means
  remote access was not checked. Opening the time form (`t`) or repo picker
  (`L`) on a ticket contacts the configured service and shows any error.
- `agents` also lists agents for branch matching. Custom agent and feed
  commands retain their existing read-only queries. Known Harvest feeds use
  the local extension check instead of contacting Harvest.
- `off` features are not configured. Custom time tracking and project links
  remain `unchecked`; follow their own verification instructions.
- Copy to clipboard, image paste, inline images, and Nerd Font symbols
  depend on your terminal, which `doctor` cannot test.
- An `agents` warning ending in `exit status 127` means the shell cannot
  find the agents command, such as `asanamate-ccmux`: install it on your
  `PATH` (see [Agents](#agents-optional)).
- A `codex_hook` warning means Codex still runs `asanamate hook codex`, which
  v0.3.0 drops; run `asanamate-ccmux setup` to replace it.
- A `conversations` row appears only when `[conversations]` is set. A warning
  names a configured command that is not on your `PATH`, such as
  `asana-sessions`. With a ticket gid, `doctor` also looks up its
  conversations and prints any provider diagnostics; run
  `asana-sessions doctor` for provider, plugin, and version details. An
  `unavailable` lookup means no provider history was found.

With a ticket gid, it also explains why each agent links to that ticket or not.

Harvest diagnostics: run `asanamate-hrvst check` for local settings, then
`asanamate-hrvst check --online` for explicit read-only account checks.
Incomplete native credentials never fall back to a legacy account. Authentication
rejection means check your token; inaccessible accounts mean check account ID
and permissions. Empty assignments or an ineligible task need an admin assignment
or rerunning setup. For rate limiting, wait before retrying. Network failures,
timeouts, and server failures do not mean you must replace credentials. If entry
creation has uncertain success, check Harvest before submitting again; the
provider never retries creation automatically.

## Moving to another machine

1. Install asanamate on the new machine (see [Install](#install)). For Harvest,
   include `asanamate-hrvst`, export your token in its launch environment, and
   run `asanamate-hrvst setup` or copy the nonsecret `harvest.toml` defaults.
   A legacy login remains usable without hrvst-cli; no token import is needed.
2. Set `ASANA_ACCESS_TOKEN` there the same way as before (see [Token](#token)).
   Never copy the token inside a file with the others; create a new token at
   <https://app.asana.com/0/my-apps> if you prefer.
3. Copy `~/.config/asanamate/` (config, actions, and themes). If a path in it differs
   on the new machine, such as `repo_source.root`, edit it; paths starting
   with `~` carry over.
4. Optionally copy `~/.local/state/asanamate/state.toml` to keep repo links,
   saved branches, saved views, recent projects, and Harvest project choices.
   Repo links are absolute paths: an action whose linked repo is missing asks
   you to pick it again, and `L` relinks or unlinks any of them.
5. Install the tools your own actions use, and the optional tools you had on
   (see [Optional features](#optional-features)). Run `hrvst login` again for
   time tracking.
6. Run `asanamate-ccmux setup` if you use the Codex hook; it adds or repairs
   the Codex hook for the new path.
7. Run `asanamate doctor` and fix what it reports.

The state file, ticket exports (`tickets/`), and the action log hold project
names, ticket text, and comments from your workspace; treat them as private.
Exports and the agent status files are rebuilt as you use asanamate, so there
is no need to copy them.

## Files

- Config: `~/.config/asanamate/config.toml`
- Settings changed from the TUI: `~/.config/asanamate/settings.toml`
- Actions: `~/.config/asanamate/actions/*.toml`
- Themes: `~/.config/asanamate/themes/*.toml`
- State (repo links, saved branches, saved views, recent projects, the cached project list, ticket history, seen My Tasks tickets, and the tickets each `once` hook has run for): `~/.local/state/asanamate/state.toml`
- Ticket exports: `~/.local/state/asanamate/tickets/<gid>/`
- Background action log: `~/.local/state/asanamate/actions.log`
- Activity cache (the last 30 days of Activity events): `~/.cache/asanamate/activity.json`

`$XDG_CONFIG_HOME`, `$XDG_STATE_HOME`, and `$XDG_CACHE_HOME` are honored.

The optional [asana-sessions helper and native plugins](packages/asana-sessions/README.md)
are installed and released independently (`asana-sessions/vX.Y.Z`, protocol 1,
package 0.1.x). Core archives contain no Node runtime or provider tools.
