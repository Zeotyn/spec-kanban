## Context

herdr reads keybindings and sidebar rows only from the user's `config.toml` (`HERDR_CONFIG_PATH` overrides the path); a plugin manifest declares actions, panes, events and builds, nothing more. The repository ships `herdr-config.toml` with the snippet, and the README tells the user to copy it in two places. The binary sits under herdr's plugin directory and is not on `PATH`, so a shell command is awkward; an action is reachable from anywhere. herdr offers `herdr config check` and `herdr server reload-config`.

See proposal.md for why.

## Goals / Non-Goals

**Goals:**
- One step after install gives a working keybinding and sidebar.
- Never lose or reorder what the user wrote; safe to run again.

**Non-Goals:**
- No setup at install time, no uninstall cleanup, no other herdr settings.

## Decisions

### D1: Edit the file as text, verify with herdr
A small package (`internal/herdrconf`) finds tables and keys by line: table headers (`[ui]`, `[ui.sidebar.spaces]`, `[[keys.command]]`), `key = value` lines inside them and the `rows = [ … ]` array up to its closing bracket. It inserts lines and never rewrites lines it did not add, so comments and order stay. Correctness is checked by `herdr config check` afterwards, with the backup restored on failure. The check also runs before the edit: it exits 1 on warnings such as an unknown key, so only a failure with other output than before counts.
Alternative: a TOML library. That lost because it is a new dependency and re-encoding drops the user's comments and layout.

### D2: What counts as "already there"
- Keybinding: any `[[keys.command]]` block with `command = "spec-kanban-open"`. A block with `key = "prefix+o"` and another command is a conflict.
- Rows: a row line containing `$kanban_change`, `$kanban_stage` or `$kanban` (the last matched as the token `"$kanban"`, so it does not match the other two).
- Widths: present with a value ≥ 34 / ≥ 36.

### D3: Where new lines go
- Keybinding block: appended at the end of the file.
- Rows: before the closing `]` of `rows`; a missing `[ui.sidebar.spaces]` table is appended at the end with herdr's default rows (`["state_icon", "workspace"]`, `["branch", "git_status"]`) first, as in the snippet.
- Widths: right after the `[ui]` header, or a smaller value replaced in its line; a missing `[ui]` is appended as a new table (never a second `[ui]` header).
The snippet rows come from one Go constant that a test compares with `herdr-config.toml`, so the action and the file cannot drift.

### D4: Popup for the report
The manifest gets a pane `setup` (popup) running `kanban setup --wait`, and the action `spec-kanban-setup` opens it the way `spec-kanban-open` opens the Board. `--wait` keeps the report on screen until a key is pressed; plain `kanban setup` prints and exits, for shells and tests.

### D5: Backup
`config.toml.bak-spec-kanban-<YYYYMMDD-HHMMSS>` next to the file, written only when something changes.

## Risks / Trade-offs

- [`prefix+o` is herdr's default for `open_notification_target`] → The existing snippet already takes it; setup keeps that key for continuity and reports when a `[[keys.command]]` uses it. A user who wants herdr's default keeps it by binding the action elsewhere, which the README shows.
- [Unusual TOML layout, e.g. `rows` written inline on one line or tables in dotted-key form] → The line finder does not recognise it, adds a duplicate, and `herdr config check` fails → the backup is restored and the report says to apply the snippet by hand.
- [herdr not running] → The edit stays, the reload failure is reported, and the next herdr start reads the file.
