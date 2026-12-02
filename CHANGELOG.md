# Changelog

## Unreleased

## 0.7.0 - 2026-12-02

- **Behaviour change:** the coordinator's tab of a wave no longer stays open. After `kanban wave finish` the coordinator ends its turn, its pane closes, and only then does the Main agent get the finish prompt, so the wave worktree is no longer removed under a running agent. When nothing watches the coordinator any more (after a herdr or machine restart), `wave finish` sends the prompt itself and asks the Main agent to close the coordinator's pane first.
- `kanban wave drop <N> <change> "<why>"` records why a member was dropped; the finish prompt lists each dropped member with its reason. The coordinator prompt asks for the reason at the drop instead of in a final report.
- Board: the wave question is a box over the Board listing the marked Changes and the base. A Start, resume, Verify, Archive or wave that fails while the Board is open shows in a box until the next key or click, and is recorded in `failures.log`; short notices like a busy agent stay in the footer.
- A wave's checks, plan commits and worktree now run before the Board closes, so a Change that left Ready or a plan missing on the base shows in the failure box with the marks kept.

## 0.6.1 - 2026-12-01

- Release pipeline: the install from a new release tries up to 5 times, 5 seconds apart, while GitHub does not serve the assets yet, so branch `release` moves after each release. A failed release job can be re-run: it keeps the existing release and continues with the install and the branch move.

## 0.6.0 - 2026-12-01

- Per-Project settings: a Project can override any key of `config.json` in `projects/<id>.json` in the plugin's config directory, holding `"project"` with its absolute path; each key it sets wins over the global file. Use it for a `base`, `source`, `commit` or `hide` that differs per Project. The file never lives in the repository. A broken one is ignored with a warning, and the global settings apply. See the README's Settings section for the file name.
- Settings form: `c` on the Board now opens a form instead of `config.json` in `$EDITOR`. It lists all nine settings with their value, their origin (project, global or default) and a help text, on a Global and a Project level (`tab`); `←`/`→` step through choices, `space` toggles, `⏎` edits `instructions` and `prompt` in `$EDITOR`, `⌫` unsets a row, `u` discards changes and `E` opens the level's file as is. `esc` saves only the keys set on each level, atomically, and the Board reloads as before. A broken file is copied to `<file>.bak` first and opens with a warning. Pressing `c` no longer creates `config.json`.
- **Behaviour change:** without `base` in the config, a new worktree and a wave's `wave-<N>` now start from the branch the project is checked out on, not from the default branch. Only a detached HEAD falls back to `origin/HEAD`, `main`, `master` or `develop`. A Change planned on `develop` no longer fails with `is not on main`, and `"commit": true` now applies on any branch. Set `base` to keep a fixed target.
- kanban records the base of each branch Start or a wave member creates. The Handoff asks to merge into that base, and a Spec Kit Feature is Archived when its branch is merged into it, even after you switch the project to another branch.
- Setup: the new action `spec-kanban-setup` (`herdr plugin action invoke spec-kanban-setup`) adds the `prefix+o` keybinding, the sidebar rows and the sidebar widths to herdr's `config.toml` in a popup and lists each item as added, already there or skipped. It keeps your comments and order, writes a backup next to the file first, restores it when `herdr config check` reports new issues, and reloads the config. A second run changes nothing; an existing `prefix+o` binding is kept and reported. `kanban setup` does the same in a shell. The README starts with a Quick start.

## 0.5.0 - 2026-11-30

- Fixed: a Start failed with `claude did not become ready` when the shell was still drawing its prompt (a slow prompt like starship in a new worktree) and herdr refused the pane as `agent_pane_busy`. kanban now tries such an agent start again every 250 ms for up to 5 seconds, for Start, Verify, Archive, waves and resume. A pane that stays busy fails with `herdr kept refusing the pane as busy in tab "<change>", <kind> was not started` and the pane's last lines.
- Stages: an open Card shows where its agent's loop is, below the Progress bar: `implement ✓ › review 2 ● › fix › handoff`, or `✓●○○ review 2` on a narrow Card, `■ stopped in review 2` when the agent went away before the Handoff and `✓ ready to merge` after it. Agents report their stage with the new `kanban stage <change> implement|review|fix`, which a Start from the Board and wave members now ask for in their prompt; each review after a fix starts a new round. The Phase still comes from the files. The key help explains the symbols.
- Sidebar: the new token `kanban_stage` shows the stage of the Change `kanban_change` shows, in the short form. Add its row from [`herdr-config.toml`](herdr-config.toml) between `$kanban_change` and `$kanban`.
- `S` starts a Change with adjusted instructions: a `start>` line pre-filled with the configured `instructions` (or the whole `prompt`) lets you edit the text for this start only; nothing is saved. A blank line sends the Source's command alone; `Esc`, or `Backspace` on an empty line, cancels. The Card menu offers "Start with…".
- `c` opens `config.json` in `$EDITOR`, creating it as `{}` when missing; when the editor exits, the Board reloads the config and applies hidden Phases, the wave size and the settings of later Starts; marks over a lowered wave size are cleared. `source`, and the `base` Spec Kit reads merged Features against, apply at the next opening.
- New config key `commit` (default `false`): with `true`, Start and a wave commit a Change's uncommitted planning files on the base as `docs: plan <change>` before they create the worktree, only when the project is checked out on the base branch, and only the files under the Change's directory.
- The refusal for a Change missing from the base now names the fix: `<change> is not on <ref>: commit it there, set base, or set "commit": true`.
- Sort: `o` sorts the open columns by name (natural order), then by creation date (newest first, undated last), then back to the default order; the footer shows `sort: name` or `sort: date`. Archived keeps its order, and the Board opens with the default sort.
- Creation date: open Cards show when the Change or Feature was created before the age, as `11-17 · 3h`, read from `created` in `.openspec.yaml` or the `**Created**:` line of `spec.md`. The cache is rebuilt once.

## 0.4.1 - 2026-11-17

- Install from branch `release`: `herdr plugin install zeotyn/spec-kanban --ref release` follows the newest release, so `herdr plugin update` brings each new release with its downloaded binary. The release pipeline moves the branch after each release. Installs pinned with `--ref v<version>` stay as they are; reinstall with `--ref release` to switch.

## 0.4.0 - 2026-11-17

- Fixed: a Start whose first prompt stayed typed but not submitted in Claude's input box sat idle until the Stall. After every launch of a new `claude` agent with a prompt (Start, Verify or Archive in a new tab, a wave's coordinator and members), kanban checks that the prompt went in and sends Enter up to 3 times; when that does not help, the launch fails with `the prompt was typed but not submitted in tab <change>`.
- No prompt into typed input: a Handoff, Stall, Escalation or wave prompt waits while the Main agent's input line holds text you typed, checks every 2 seconds, and goes out once the line is empty; for agent kinds other than `claude` it waits while the Main pane is focused. After 10 minutes it is not sent and counts as not taken. `kanban escalate`, `kanban wave escalate` and `kanban wave finish` print `Queued for the Main agent. End your turn.` instead of waiting.
- Draft reason: while a Draft Card is selected, the Board footer starts with why the Change is in Draft, like `draft: design missing` or `draft: no tasks`, before the keys.
- Failure log: every `spec-kanban: <step> failed` notification (start, run, resume, wave) is also recorded with its full error in `failures.log` in the user cache directory, which keeps the newest 100. `kanban failures` prints the current Project's failures, `kanban failures --all` those of every Project. The notification body now ends with `Details: kanban failures`, and the Board shows its Project's newest failure since its last opening once in the footer.
- Waves: mark Ready Cards with `space` and press `s` to start them as a wave on branch `wave-<N>`. A coordinator agent starts the members with `kanban wave start`, merges and archives each on the wave branch, and hands the wave to the Main agent once with `kanban wave finish`; `kanban wave drop` and `kanban wave escalate` cover the rest. Members show `≋<N>` and do not archive themselves. New config key `wave` with `size` (default 5). `Esc` clears marks before it closes the Board.
- Attention marker: a red `⚑` before a Card's name, in place of the green `●`, and a `⚑<n>` prefix on the sidebar's `kanban` line show the Changes that wait for you after an Escalation, a Stall or a Handoff no Main agent took. It goes away when the agent works again or its tab is closed, or, after a Handoff, when the Change is archived, started or resumed.
- Removed: the `finished`, `needs you` and `stalled` notifications; the attention marker replaces them. herdr notifications now only report failures (start, run, resume and wave).
- Escalation: a worker that cannot continue without a human runs `kanban escalate <change> <reason>` and the Main agent gets a prompt at once. A Start from the Board appends a sentence to its prompt that tells the agent how.
- Stall: a watched agent that stopped unfinished and does not work again within 10 minutes, without having escalated, gets one prompt to the Main agent.
- Resume from the Board is watched like a Start: Handoff, Stall and Escalation apply. The plugin evaluates a resumed agent only after its first turn.
- Removed: the "stopped at x/y tasks" and "waits for input" notifications. Stall replaces the first; herdr's sidebar shows a blocked agent.
- Mouse: click a Card to select it and again to open its details, scroll a column or the details with the wheel, click `◀`/`▶` in a narrow popup, tabs in the details and the actions in both footers. A right click on a Card, or in its details, opens the Card menu, whose entry starts or resumes the Change like `s`. Hold `Shift` (or your terminal's modifier) while dragging to select text.
- Verify and Archive: `v` and `a` on a Review Card, or the Card menu's new entries, send `/opsx:verify <change>` or `/opsx:archive <change>` to the Change's idle agent, or start a new one in its worktree; without a watcher or Handoff. Spec Kit has neither.
- Ready is a queue: fixes first, then milestones by number (`m9` before `m10`), then the rest in natural name order (`c2` before `c10`), so editing a Ready Change no longer moves its Card. Draft, In Progress and Review keep newest first.
- Fixed: a Change or Feature whose agent name would exceed herdr's 32 characters starts with a shortened agent name, like `update-a-change-from-its-302ef9`, instead of being refused. Names that fit keep their agent name.
- Fixed: starting an agent in a new tab whose shell rc asks a question (like the oh-my-zsh update prompt) typed `laude`. The plugin now waits for the shell prompt with a probe line before every start, resume, verify and archive, and a start that still fails shows the pane's last lines in the notification.

## 0.3.0 - 2026-11-02

- Spec Kit Source: a Project with `.specify` and `specs` shows its Features on the Board, in the details and in the sidebar, and `s` starts the implement command of the agent kind in a worktree after writing `.specify/feature.json`; the Handoff asks to delete that file before removing the worktree. A Feature whose tasks are done and whose branch is merged is Archived. A Project with both tools is read as OpenSpec unless `source` says otherwise. The no-project notice and the `kanban start` error name both tools.
- New config keys `source` (`openspec` or `speckit`) and `instructions` (text appended to the Source's command; `prompt` still replaces everything and wins).
- Renamed from openspec-kanban to spec-kanban, since more spec tools than OpenSpec are planned: the repository is github.com/zeotyn/spec-kanban, the plugin id is `spec-kanban` and the action `spec-kanban-open`. Re-link or re-install the plugin, update the keybinding's `command`, and move `config.json` from `plugins/config/openspec-kanban` to `plugins/config/spec-kanban`.

## 0.2.0 - 2026-10-30

- Worktrees: `s` starts the agent in its own git worktree on a branch named after the Change, based on the repository's default branch, so work in the main checkout goes on in parallel; the Board and the sidebar read Progress from the worktree. The `worktree` and `base` settings turn this off or pick the base.
- Handoff: once an agent started from the Board has finished all tasks, its pane closes and the agent in the pane the Board was opened from is asked to review, merge, archive and remove the worktree; otherwise a herdr notification shows the Progress.
- Resume: `s` on a Review Card reopens the recorded session of claude, copilot, codex, opencode, cursor or gemini.

## 0.1.0 - 2026-10-30

First release.

- Board: a popup with the workspace's OpenSpec changes as Cards in Phase columns (Draft, Ready, In Progress, Review, Archived), vim navigation, and an instant open from a validated cache.
- Details: a Change's documents in tabs, coloured with the terminal's own palette; `e` edits the shown document in `$EDITOR`.
- Sidebar: the project's latest Change with its progress and the open Changes per column in herdr's Space rows.
- Start: `s` on a Ready or In Progress Card starts an agent in a new tab with `/opsx:apply <change>`; a `●` marks Changes with a Running agent; `kanban start <change>` does the same from a shell.
- Filter: `/` filters Cards by name, `n` and `N` walk the matches.
- Settings: `config.json` sets the agent kind, the prompt and hidden Phases; `?` shows the keys.
- Install: a release installs without Go by downloading its verified binary; `kanban --version` prints the version.
