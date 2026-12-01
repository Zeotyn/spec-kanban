<p align="center">
  <img src="docs/assets/spec-kanban.svg" alt="spec-kanban" width="240">
</p>

<p align="center">
  <a href="https://github.com/Zeotyn/spec-kanban/actions/workflows/pipeline.yml"><img src="https://github.com/Zeotyn/spec-kanban/actions/workflows/pipeline.yml/badge.svg?branch=main" alt="Pipeline"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/Zeotyn/spec-kanban" alt="License: MIT"></a>
</p>

# spec-kanban

A [herdr](https://herdr.dev) plugin that shows a project's [OpenSpec](https://github.com/Fission-AI/OpenSpec) changes or [Spec Kit](https://github.com/github/spec-kit) features as a kanban board.

![spec-kanban: navigating the board, filtering by milestone, opening a Change's details and the key help](docs/assets/demo.gif)

## Quick start

```sh
herdr plugin install zeotyn/spec-kanban --ref release
herdr plugin action invoke spec-kanban-setup
```

The setup adds the `prefix+o` keybinding and the [sidebar](#sidebar) rows to herdr's config. Press `prefix+o` in a project to open the board.

## Requirements

- herdr ≥ 0.9.3
- macOS or Linux
- Go, only to install a commit that is not a release

## Install

Install from branch `release`, which always points at the newest release (see [Releases](https://github.com/zeotyn/spec-kanban/releases)); this downloads its checksum-verified binary and needs no Go:

```sh
herdr plugin install zeotyn/spec-kanban --ref release
```

`herdr plugin update` then brings each new release. To pin one version, install its tag with `--ref v<version>`; `update` keeps it, and to upgrade you install the new tag. Installing without `--ref` takes `main`, which builds from source with Go unless `main` is exactly a release.

Then run the setup action once:

```sh
herdr plugin action invoke spec-kanban-setup
```

It opens a popup that adds what the plugin needs to herdr's `config.toml` (`$HERDR_CONFIG_PATH`, else `~/.config/herdr/config.toml`, created when missing) and lists each item as added, already there or skipped: the keybinding `prefix+o` for the `spec-kanban-open` action, the [sidebar](#sidebar) rows, and `sidebar_width = 34` and `sidebar_max_width = 36` in `[ui]` (larger values stay, and the max is raised to a wider `sidebar_width` you set). It only inserts lines and raises smaller widths, so your comments and order stay, and running it again changes nothing. Before writing it saves the file as `config.toml.bak-spec-kanban-<date>-<time>` next to it; when `herdr config check` reports new issues afterwards, it restores the file and shows them. Then it runs `herdr server reload-config`. `kanban setup` in a shell does the same without the popup.

`prefix+o` opens the board for the project of the focused pane; `q` or `Esc` closes it.

**Manual setup.** To keep your config yourself, copy the parts of [`herdr-config.toml`](herdr-config.toml) you want into `~/.config/herdr/config.toml` and run `herdr server reload-config`. `prefix+o` replaces herdr's default binding for `open_notification_target`. When another `[[keys.command]]` already uses `prefix+o`, the setup adds no keybinding and says so. To bind the board to another key, copy the `[[keys.command]]` block and change its `key`, for example `key = "prefix+k"`; the setup then finds the action bound and leaves it.

## Keys

![The Board: Changes as Cards in Phase columns, the selected Card framed in the accent colour](docs/assets/board.png)

| Key | Board | Details |
| --- | --- | --- |
| `h` `l` / `j` `k` | column / Card | – / scroll |
| `gg` `G`, `ctrl+d` `ctrl+u` | first/last Card, half page | top/end, half page |
| `1`–`5` / `1`–`4`, `Tab` | jump to column | switch tab |
| `Enter` | open details | – |
| `e` | edit `tasks.md` | edit the shown document |
| `c` | open the settings form (see [Settings](#settings)) | – |
| `r` | reload | – |
| `o` | sort the open columns by name, by creation date, then back to default | – |
| `s` | start the Change in a new agent tab in its worktree; with 2 or more marks, start a [wave](#waves) | – |
| `S` | start with adjusted instructions: edit the pre-filled `start>` line, `Enter` starts, `Esc` cancels | – |
| `space` | mark a Ready Card for a wave | – |
| `v` `a` | verify / archive a Review Change through an agent | – |
| `/` `n` `N` | filter Cards by name, next/previous match | – |
| `?` | key help | key help |
| `q` `Esc` | close (`Esc` first clears a filter, then the marks) | back to the Board |

`?` shows all keys and the version; any key closes the help.

An open Card's last line shows its creation date before the age of its last change, as `11-17 · 3h` (`2025-11-17 · 4w` for another year), from `created` in the Change's `.openspec.yaml` or the `**Created**:` line of a Feature's `spec.md`. Without a date, or in a Card too narrow for it, only the age shows. `o` sorts Draft, Ready, In Progress and Review by name in natural order (`m2` before `m10`), then by creation date newest first with undated Cards last, then back to the default order; Archived keeps its order. The footer shows `sort: name` or `sort: date` while it is not the default, and each opening of the Board starts with the default.

While a Draft Card is selected, the footer starts with why it is in Draft: `draft: design missing` (or several, like `draft: specs, design missing`) for planning artifacts neither done nor skipped, `draft: no tasks` when they are all planned but `tasks.md` holds no task, and `draft: planning unknown` when the planning state could not be read. The keys follow, short when the full ones do not fit.

<p>
  <img src="docs/assets/detail.png" alt="Details of a Change: its tasks with the next open one on top, and tabs for proposal, design and specs" width="62%">
  <img src="docs/assets/help.png" alt="The key help with the plugin version" width="30%">
</p>

`e` opens `$EDITOR` (`vi` when unset) inside the popup. GUI editors need their wait flag, for example `EDITOR="code -w"`, or the Board reloads before you have saved.

`/` opens a prompt in the footer; every key typed there is text and filters the columns at once, ignoring case. `Enter` keeps the filter, `Esc` clears it, `Backspace` on an empty prompt closes it. `m1` (or `M1`) matches only the Changes with milestone badge M1, not `m10-…` or `fix-m1-…`. The filter shows in the header and stays across reloads.

`s` works on Ready and In Progress Cards. It opens a new tab named after the Change in a git worktree of the project and closes the Board at once; the tab then gets focus, the agent starts in it and gets the prompt (`/opsx:apply <change>` plus `instructions` unless `prompt` is configured, see [Settings](#settings)). Before the agent starts, the plugin waits for the shell prompt by typing a probe line (a `kanban-ready-…` line in the tab is its answer), so a shell rc that asks a question no longer swallows the agent command. If that Change already has an agent, `s` focuses it instead. Errors before the Board closes show in a box over the Board until the next key or click, later ones (agent not ready, prompt not sent) as a herdr notification. A start that fails because the shell or the agent did not become ready shows the pane's last lines in the notification. Known limit: a shell that does not read `""` as an empty string, like nushell, fails the probe. On a Review Card, `s` reopens the Change's recorded session (see [Handoff](#handoff)) in its worktree without a prompt, or focuses its running agent; without a recorded session, or for an agent kind that cannot resume, the footer says why not, as it does on Draft and Archived Cards. A green `●` before a Card's name marks a Change with a Running agent; a red `⚑` in its place marks a Change that waits for you (see [Handoff](#handoff)). From a shell, `kanban start <change>` does the same without the Phase check.

`S` on a Ready or In Progress Card opens a `start>` line in the footer holding the configured `instructions`, or the whole `prompt` when one is set. Edit it and press `Enter`: the Change starts as with `s`, with the line in place of the configured text, for this start only. A blank line sends the Source's command alone. `Esc`, or `Backspace` on an empty line, closes it. On a Card with a running agent `S` focuses it as `s` does; with 2 or more marks it asks you to clear them first. The Card menu's "Start with…" does the same.

`v` and `a` send `/opsx:verify <change>` and `/opsx:archive <change>` for a Review Card, exactly that, without `prompt` or `instructions`. When the Change's agent is idle in its tab, the command goes to it and its tab gets focus; while that agent works or waits for an answer, the footer says so (`m1-board-view is working: wait until it is idle`) and nothing is sent. Without an agent, a new one starts where `s` would start it, in the Change's worktree, and gets the command. Either way the Board closes, nothing watches the agent and no [Handoff](#handoff) follows: read the result in the agent's tab. After Archive in a worktree, merging its branch and removing the worktree stay up to you or the Main agent. On a Card outside Review, `v` and `a` only show a notice.

The worktree is a checkout on a branch named like the Change, created by herdr at `<dir>/<repo>/<change>`, where `<dir>` is `[worktrees] directory` in herdr's config (default `~/.herdr/worktrees`). New branches start from the branch the project is checked out on, or from `base` when set; only on a detached HEAD from the default branch (`origin/HEAD`, else `main`, `master` or `develop`). kanban records the base of each branch it creates, and the Handoff merges back into that base even after you switch branches. An existing checkout on that branch is reused. The Change must be committed on the start branch before you press `s`; otherwise Start reports that the Change is not on the base. With `"commit": true`, Start commits the Change's uncommitted files itself as `docs: plan <change>` when the project is checked out on that branch; a wave does this for each member. The Board and the sidebar read the Change's Progress from its worktree. The plugin never removes a worktree or deletes a branch; after a [Handoff](#handoff) the Main agent removes the worktree. Without a git repository, `s` opens the tab in the project.

### Mouse

The Board and the details also work with the mouse; the keys stay as they are.

- Click a Card to select it, click the selected Card again to open its details.
- The wheel over a column selects the next or previous Card there, like `j`/`k`. In the details it scrolls three lines per step.
- In a narrow popup, which shows one column at a time, click `◀` or `▶` for the previous or next column.
- Right-click a Card for its Card menu: `▶ Start  s` on Ready and In Progress Cards, `↻ Resume  s` on Review Cards, faint on Draft and Archived Cards, where it only says why not. Below it `✓ Verify  v` and `⇥ Archive  a`, faint outside Review. Click an entry or press its key to do what that key does; any other click or key closes the menu. A right click in the details opens the menu for the shown Change.
- The actions in the footers (`⏎ details`, `e edit tasks`, `s start`, `/ filter`, `r reload`, `? help`, `q close`; `e edit`, `? help`, `q back` in the details) act like their key, and a click on a tab in the details shows that document.
- A click closes the key help, like any key. While the filter prompt is open or a Start runs, the mouse does nothing.

Since the popup takes the mouse, select text by holding your terminal's modifier while dragging, usually `Shift`.

### Handoff

After `s` the plugin watches the agent in the background. Each time it stops after working, the plugin checks the Change's Progress (in its worktree):

- **Finished** (all tasks completed, or the agent archived the Change, in the project or in its worktree) and not waiting for input: the agent's pane closes, and with it its tab when nothing else is open there. The agent in the pane you opened the Board from, the **Main agent** (any kind), gets a prompt like `m1-board-view is finished (7/7 tasks). Please review it and archive it with /opsx:archive m1-board-view.` For a Change in a worktree it asks instead to review it, merge branch `m1-board-view` into the base it was created from, archive it, then run `git worktree remove <path>`, never with `--force`, keeping the branch, and to stop if the merge or the removal does not go through cleanly. The Main agent merges and removes; `git worktree remove` refuses a checkout with uncommitted work, so nothing is lost. The prompt also names the command that reopens the session (for example `claude --resume <id>`) when the agent kind supports it.
- **Not finished** (tasks left) or waiting for input: the tab stays open and watching goes on. There is no notification; herdr's sidebar shows a blocked agent.

When the Main agent cannot take the prompt (the Board was opened from a shell pane, the pane is gone, or the Main agent waits at a dialog), nothing is typed and the Change gets the attention marker `⚑` (see below) until it is archived, started or resumed. Watching ends with the Handoff or when the agent's tab is closed. `kanban start` from a shell is not watched. A Resume from the Board is watched like a Start, but the plugin evaluates the agent only after its first turn, so reopening a finished session does not hand it off at once.

**Escalation.** A worker that cannot continue without a human runs `kanban escalate <change> <reason>`. The Main agent gets a prompt with the Change, its Progress, the reason, the agent's tab and worktree and the tasks file. It does the step itself when it may, or tells you exactly what to do, and then lets the worker continue with `herdr agent prompt`. The worker's pane stays open. A Start from the Board appends this sentence to its prompt, after `instructions` and after a configured `prompt`: `If you cannot continue without a human, run <kanban> escalate <change> "<what you need>" and end your turn.`, where `<kanban>` is the absolute path of the plugin binary. `kanban start` from a shell, Resume, Verify and Archive send no sentence. Whether or not a Main agent takes the prompt, the Change gets the attention marker `⚑`, and the command tells the worker which happened.

**Stages.** An agent loops through implement, review and fix until a review finds nothing; the Board shows where it is. A Start from the Board puts one more sentence before the Escalation sentence: `Run <kanban> stage <change> implement when you start implementing, <kanban> stage <change> review before each review round and <kanban> stage <change> fix before fixing what a review found.` `kanban stage <change> implement|review|fix` records the stage for the Board's Project, as `escalate` finds it, prints nothing and sends no prompt; any other stage name, `handoff` included, fails. The first `review` is round 1, each `review` after a `fix`, or after `handoff` when a resumed agent reviews again, starts the next round, and `fix` keeps its review's round. The Handoff records `handoff`; a new Start from the Board removes the stage, a resume keeps it. An open Card with a stage gets a line below its Progress bar:

```
implement ✓ › review 2 ● › fix › handoff     current stage review, round 2
✓●○○ review 2                                 the same on a narrow Card: ✓ done, ● current, ○ to come
■ stopped in review 2                         the agent went away before the Handoff
✓ ready to merge                              handed off
```

The stage does not change the Card's Phase: a Change whose tasks are all checked sits in Review while its agent still fixes review findings, and its line says so. Agents that do not report a stage show no line, and while herdr cannot be asked for its agents a stage counts as current.

**Stall.** When a watched agent stops with its Change unfinished, has not escalated and does not work again within 10 minutes, the Main agent gets one prompt for that stop. It says the worker stopped without asking for help and how to read its output and let it continue. With the prompt, whether or not a Main agent takes it, the Change gets the attention marker `⚑`.

**Typed input.** A prompt to the Main agent (Handoff, Stall, Escalation and the wave prompts) never types into input you started. For a `claude` Main agent, kanban reads its input box on the screen: an empty box gets the prompt at once, even while you sit in that pane; while the box holds text, it checks again every 2 seconds and sends once you have submitted or cleared it. For other agent kinds, or when the box is not on the screen, it waits while the pane is focused instead. After 10 minutes it gives up without typing, and the prompt counts as not taken: the Change gets `⚑`, or a wave shows its notification. `kanban escalate`, `kanban wave escalate` and `kanban wave finish` do not wait: they hand such a prompt to a background process and print `Queued for the Main agent. End your turn.`

**Attention marker.** A red `⚑` before a Card's name, in place of the `●`, and a `⚑<n>` at the start of the sidebar's `kanban` line show the Changes that wait for you: after an Escalation, after a Stall, and after a Handoff no Main agent took. An Escalation or Stall marker goes away as soon as the Change's agent works again or its tab is closed; a Handoff marker when the Change is archived. A new Start or resume from the Board clears it too. herdr notifications now only report failures: `start failed`, `run failed` and `resume failed`.

The agent kind and session herdr reports are recorded per project and Change under `sessions/` in the plugin's state directory (`$HERDR_PLUGIN_STATE_DIR`, else the user cache directory's `spec-kanban`). Sessions of `claude`, `copilot`, `codex`, `opencode`, `cursor` and `gemini` can be reopened with `s` on the Review Card; the worktree is reopened, or recreated from its branch after it was removed. The Main pane of each started Change, its attention marker and its stage are kept under `mains/`, `attention/` and `stages/` in the user cache directory's `spec-kanban` instead, since the worker's pane, where `kanban escalate` and `kanban stage` run, has no `$HERDR_PLUGIN_STATE_DIR`.

### Waves

A wave starts several Ready Changes at once and brings them back to you as one branch. Mark Ready Cards with `space` (a `✓` shows before the name, the footer counts the marks) and press `s`: with 2 or more marks a box over the Board lists the marked Changes and the base the wave starts from, and `y` starts the wave (any other key cancels and keeps the marks). The Board checks the members, commits their plans when `commit` is on and creates the wave worktree before it closes, so a Change that left Ready or a plan missing on the base shows in the failure box. Marks survive the filter and reloads, all go when `c` lowers `wave.size` below their count, a Card that leaves Ready loses its mark, `Esc` clears them, and a wave holds at most `wave.size` Changes (default 5). Waves need `worktree` on and an OpenSpec Project.

The wave gets branch `wave-<N>` from the base in its own worktree and a **coordinator** agent named `wave-<N>`, with a prompt that names the members and their proposals. kanban starts no member itself: the coordinator reads the proposals, decides the order and starts each member with `kanban wave start <N> <change>` once the members it builds on are merged. A member branches off `wave-<N>`, starts without taking focus, and treats the coordinator as its Main agent: its Handoff, Stall and Escalation go to the coordinator. Members do not archive. The coordinator reviews each member, merges it into `wave-<N>`, resolves conflicts, runs the tests, archives the Change there with `/opsx:archive` and removes the member's worktree. Cards of an active wave's members show `≋<N>`.

| Command (run by the coordinator) | Does |
| --- | --- |
| `kanban wave start <N> <change>` | starts a member, as above |
| `kanban wave drop <N> <change> "<why>"` | takes a member out of the wave and records why (optional); its agent, worktree and branch stay, and it is an ordinary Change again |
| `kanban wave escalate <N> "<reason>"` | asks the Main agent for help, or shows the herdr notification `spec-kanban: wave <N> needs you` |
| `kanban wave finish <N>` | refuses while a member is neither archived on `wave-<N>` nor dropped; otherwise marks the wave finished and tells the coordinator to end its turn |

When the coordinator ends its turn after `wave finish`, its pane closes (and with it the wave's tab, when nothing else is open there), and then the Main agent gets one prompt: review `wave-<N>`, merge it into the base and remove the wave worktree. It names the archived members and the dropped ones with their reasons. Without a Main agent herdr shows the notification `spec-kanban: wave <N> finished`. When nothing watches the coordinator any more (herdr or the machine restarted since the wave started), `wave finish` sends that prompt itself and asks the Main agent to close the coordinator's pane first.

Wave records live under `waves/` in the user cache directory's `spec-kanban`. The plugin never merges, removes a worktree or deletes a branch itself.

## Spec Kit

A directory with both `.specify` and `specs` is a Spec Kit Project; its Work items are the Features, the folders `specs/<name>/` that hold a `spec.md`. A Project is read by one Source only: OpenSpec when it has `openspec/changes`, Spec Kit otherwise, or Spec Kit when both are present and `source` is `speckit`. The no-Project notice and `kanban start` name both tools.

- **Phases** come from the files: Draft without tasks, Ready with `tasks.md` and nothing checked, In Progress, Review with all tasks checked. A Feature in Review whose branch (named like the Feature) is merged into its base (the one recorded when Start created the branch, else the base by the rule) and no longer checked out becomes Archived, without a date; with no such branch, an unmerged one, one still checked out (its worktree not yet removed), or when git fails, it stays in Review. A squash merge or a deleted branch leaves it in Review too. `**Status**` in `spec.md` and `checklists/` are ignored.
- **Planning marks** `P S D T` on Draft and Ready Cards: `P` is always `-`, `S` is `spec.md`, `D` is `plan.md`, `T` is `tasks.md`, for example `- S D T`.
- **Details** have the tabs Tasks and Spec, then Plan and Research when those files exist.
- **Start** writes `.specify/feature.json` (`{"feature_directory":"specs/<name>"}`) into the checkout the agent works in before it starts, so Spec Kit finds the Feature. With `worktree` off that is the Project, and it overwrites your current feature. The [Handoff](#handoff) asks the Main agent to delete the file in the worktree, unless git tracks it, before `git worktree remove`.
- **Prompt**: the implement command of the agent kind being started, from `.specify/integration.json`: `/speckit-implement` (claude), `$speckit-implement` (codex, zcode), `/speckit.implement` for integrations with the separator `.`. Without the file, `/speckit-implement`. It has no `{change}`, since `feature.json` names the Feature. `instructions` follow it; a configured `prompt` replaces it and applies to every Project.
- **Verify and Archive** do not exist: Spec Kit has no step after implementing that checks or archives a Feature. The Card menu shows only Start or Resume, and `v` and `a` say so.
- Commit `specs/<feature>` before pressing `s`; otherwise Start reports that the Feature is not on the base.
- herdr agent names must start with a lowercase letter, so the agent of `001-user-login-email` is named `f-001-user-login-email` (`herdr agent list`). herdr allows at most 32 characters, so a longer agent name keeps its first 25 characters and ends in `-` and 6 hex characters of the name's SHA-256: `update-a-change-from-its-base-branch` runs as `update-a-change-from-its-302ef9`. The tab, workspace and branch keep the full name.

## Settings

`c` on the Board opens a settings form. It lists all nine settings with their value, where it comes from (`project`, `global` or `default`) and a help text for the selected row.

- `tab` switches between the Global level and the Project level (shown by the Project's name); `j`/`k` select a row.
- `space` toggles an on/off setting; on the `hide` row it hides or shows the Phase selected with `←`/`→` (one Phase must stay shown). `←`/`→` (`h`/`l`) step through the choices of `agent` (automatic, then the agent kinds), `source` (automatic, `openspec`, `speckit`) and `base` (current branch, then the Project's local branches), and change `wave.size` (never below 2).
- `⏎` on `instructions` or `prompt` opens the value alone in `$EDITOR` (`vi` when unset). Trailing line breaks are dropped, an empty value unsets it, and a `prompt` without `{change}` is refused. While `prompt` applies, the `instructions` row is dimmed: `ignored because prompt is set`.
- `⌫` unsets the row on the current level: on the Project level the value is inherited again, on Global it goes back to the default.
- `u` discards all changes. `E` opens the current level's file in `$EDITOR` as it is (created when missing; a Project file then holds only its `project` key) and reads it again, dropping the unsaved changes of that level.
- `esc` saves the changed levels and closes the form; the Board reloads (hidden Phases, wave size and later Starts apply at once; `source`, and the `base` Spec Kit reads merged Features against, at the next opening). If saving fails, the form stays open and shows the error.

Saving writes only the keys set on that level, atomically. An empty Global level is saved as `{}`, an empty Project level removes its file, and nothing is written when nothing changed. A file that is broken (unreadable, invalid JSON or invalid values) opens in the form with a warning and that level empty; saving first copies it to `<file>.bak`. Pressing `c` and closing the form without a change creates no file.

The values live in `config.json` in the plugin's config directory, which `herdr plugin config-dir spec-kanban` prints, and per Project in `projects/<id>.json` (see [Per-Project settings](#per-project-settings)); you can also edit them by hand. The file is optional; every key is too:

```json
{
  "agent": "codex",
  "instructions": "with ponytail, TDD and review loops",
  "hide": ["Archived"]
}
```

| Key | Default | Meaning |
| --- | --- | --- |
| `agent` | unset | Agent kind `s` starts, one of `herdr agent start --help`'s `--kind` values (`claude`, `codex`, `gemini`, `opencode`, …) |
| `source` | unset | `openspec` or `speckit`; which Source reads a Project that both tools recognise (default OpenSpec). Ignored for a Project only one tool recognises |
| `instructions` | unset | Text appended after one space to the Source's command, verbatim (`/opsx:apply <change>`, or Spec Kit's implement command). Ignored when `prompt` is set; the Board then shows a warning |
| `prompt` | Source's command | Complete override of the text sent to the agent; every `{change}` becomes the Change name, and it must contain one. Applies to every Project whatever its Source, wins over `instructions` |
| `worktree` | `true` | `false` opens the agent's tab in the project instead of a git worktree |
| `base` | current branch | Non-empty branch or ref new worktrees start from; overrides the current branch (on a detached HEAD, the detected default branch) |
| `commit` | `false` | `true` commits a Change's uncommitted files (only those under its directory, with your hooks) as `docs: plan <change>` before Start creates its worktree, when the project is checked out on the base branch |
| `hide` | `[]` | Phases whose columns the Board leaves out, ignoring case; at least one must stay |
| `wave` | `{"size": 5}` | `size`: the most Changes a [wave](#waves) holds, an integer of at least 2 |

The kind `s` starts is `agent` when set, else the agent running in the pane the Board was opened from (for `kanban start`, the pane it runs in), else `claude`. OpenSpec names its commands per tool, so with a kind other than `claude` set `prompt` to the command OpenSpec installed for that tool (`openspec init --tools <tool>`). Spec Kit's command follows the kind by itself (see [Spec Kit](#spec-kit)). A `prompt` such as `/opsx:apply {change}` also reaches Spec Kit Projects and breaks their Start; use `instructions` to add words to either tool's command.

The file is read when the Board opens, when the settings form closes after a save or `E` (hidden Phases, wave size and later Starts, Verifies and Archives use the new settings; `source`, and the `base` Spec Kit reads merged Features against, apply at the next opening), and when `kanban start` runs. If it is broken (invalid JSON, an unknown key, a value breaking the rules above), all settings fall back to their defaults: the Board shows the problem in its footer until the next key, and `kanban start` prints it to stderr.

### Per-Project settings

A Project can override any key in its own file, `projects/<id>.json` in the same config directory, where `<id>` is the first 16 hex digits of the SHA-256 of the Project's absolute path (`printf %s "$PWD" | shasum -a 256 | cut -c1-16` in the Project's root; a path reached through a symlink differs from the resolved one, and only the path kanban works in matches). The file holds the key `project`, the Project's absolute path, and any keys of `config.json`:

```json
{
  "project": "/work/shop",
  "base": "develop",
  "hide": []
}
```

Each key it sets wins over `config.json`, which wins over the default; keys it leaves out are inherited. `wave.size` counts as its own key, and a `prompt` from either file makes `instructions` from either file ignored; a Project cannot unset a global `prompt`. Nothing is ever written into the Project, so the file stays private to you and a cloned repository cannot change your settings. A file whose `project` is another path is ignored; after you move or rename a Project, its settings no longer apply until you rename the file and update `project`. A broken Project file (the problems above, or a missing `project`) is ignored with a warning naming it, and the global settings apply. In the settings form, `tab` switches to the Project level, which writes this file; a Project file you edit by hand with `E` is read again when the form closes.

## Sidebar

The plugin writes two lines into each workspace's Space rows in the sidebar, for the project its panes work in (the focused pane's project wins), and a third between them while the change has a [stage](#handoff):

```
▰▰▰▱▱▱ 3/6 m1-board-view
✓●○○ review 2
3 draft · 2 ready · 1 review
```

The first line is the most recently modified change with its progress; it turns bold once all its tasks are done (the bar is full only then); both lines use the terminal's own colours, since herdr token rows only take hex. The stage line uses the Card's short form and is looked up in the other checkouts of the repository too, so a worktree workspace shows the stage the Board's project recorded. The last line counts the open changes per column; `wip` stands for In Progress. When changes wait for you (see [attention marker](#handoff)), it starts with `⚑<n>`, for example `⚑1 1 ready · 1 review`. When the line gets too long, Draft is dropped first; `⚑<n>` always stays. Workspaces outside a project show nothing.

herdr refreshes the lines on startup, when an agent's status changes and when a pane gets focus or a pane or workspace is created; the plugin also refreshes them when it sets an attention marker. To show them, run the setup action (see [Install](#install)), or edit `~/.config/herdr/config.toml` by hand as in [`herdr-config.toml`](herdr-config.toml): add `sidebar_width = 34` and `sidebar_max_width = 36` to your existing `[ui]` table (a second `[ui]` header is a TOML error), copy the `[ui.sidebar.spaces]` table, and run `herdr server reload-config`. If you used herdr-openspec, replace its `$openspec` and `$openspec_change` rows; they stay empty once that plugin is disabled.

## Troubleshooting

A Start, Verify, Archive, resume or wave that fails while the Board is open shows in a box titled `<step> failed`, which any key or click closes; a busy agent, a Draft Card and other short notices stay in the footer. One that fails after the Board closed shows a herdr notification `spec-kanban: <step> failed` (`start`, `run`, `resume` or `wave`) whose body ends with `Details: kanban failures`. The notification is gone after a few seconds, so each one is also recorded in `failures.log` in the user cache directory's `spec-kanban`, with the time, the Project, the Change (a wave's Changes, separated by spaces), the step and the full error, including the pane's last lines. Failures shown in the Board's box are recorded too, and the next opening does not show them again. The log keeps the newest 100 failures of all Projects.

- `kanban failures` in a Project, or in any checkout of its repository, prints that Project's failures, oldest first.
- `kanban failures --all` prints the failures of every Project, also outside any Project.

A new `claude` agent sometimes leaves its first prompt typed but not submitted in its input box. After every launch with a prompt (Start, Verify or Archive in a new tab, a wave's coordinator and members) kanban checks for 5 seconds that the prompt went in, and while the box still holds it, sends Enter, up to 3 times. When that does not help, the launch fails with `the prompt was typed but not submitted in tab <change>`, shown as `spec-kanban: start failed` (or `run` or `wave`) and recorded in the log. Press Enter in the agent's tab to send it. Text you typed into the new tab yourself is never submitted.

herdr refuses to start an agent while the pane's shell is still drawing its prompt (a slow prompt like starship in a new worktree), with the error `agent_pane_busy`. kanban tries such a start again every 250 ms for up to 5 seconds (Start, Verify, Archive, a wave's agents and resume alike). When herdr still refuses the pane, the start fails with `herdr kept refusing the pane as busy in tab "<change>", <kind> was not started`, shown as `spec-kanban: start failed` (or `run`, `resume` or `wave`) with the pane's last lines, which show what the shell is doing.

When the Board opens and its Project failed since the Board's last opening (or in the last 24 hours, the first time), the footer shows the newest failure once until the next key, for example `run failed s001-plugin-bundles-hooks 4m ago: shell did not reach its prompt…`. A config warning takes its place; the failure then shows at the next opening.

## Development

`herdr plugin link` does not run the build step, so build the binary yourself after every change:

```sh
herdr plugin link ~/code/spec-kanban
go build -o bin/kanban ./cmd/kanban
herdr plugin action invoke spec-kanban-open
herdr plugin log list
```

Tests: `go test ./...` (rewrite golden views with `go test ./... -update`).

To release: bump `version` in `herdr-plugin.toml`, add a `## <version> - <YYYY-MM-DD>` section to [`CHANGELOG.md`](CHANGELOG.md), commit on `main`, then tag and push:

```sh
git tag v<version> && git push origin v<version>
```

The release workflow refuses a tag that does not match the manifest, builds the binaries, publishes them with the changelog section as notes and then moves branch `release` to the tag, fast-forward only. If that last step fails (for a tag that is not ahead of `release`, or because GitHub refuses the job's token a push that brings in changes under `.github/workflows/`), the release is still published; fast-forward the branch by hand when it should follow: `git push origin 'v<version>^{commit}:refs/heads/release'`.

## Credits

- [herdr-openspec](https://github.com/FlorisKr/herdr-openspec) by FlorisKr: the original OpenSpec plugin for herdr. Its board popup and sidebar rows were the starting point for this plugin.
- [magentic](https://github.com/MarDonhauser/magentic) by MarDonhauser: the Phase derivation and the starting of agents from the board follow its approach.
