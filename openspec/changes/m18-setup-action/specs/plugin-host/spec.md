## ADDED Requirements

### Requirement: Setup adds the plugin's herdr config
The plugin SHALL provide an action `spec-kanban-setup` that opens a popup running `kanban setup` and shows its report until a key is pressed. `kanban setup` SHALL edit herdr's config file (`HERDR_CONFIG_PATH` when set, else `~/.config/herdr/config.toml`, created when missing) so that:
- a `[[keys.command]]` entry binds `prefix+o` to `spec-kanban-open`, unless an entry for `spec-kanban-open` exists; when another entry already uses `prefix+o`, it SHALL add none and report the conflict;
- `[ui.sidebar.spaces]` `rows` holds the rows `$kanban_change` (bold when its bar is full), `$kanban_stage` and `$kanban` (dim) of the repository's snippet: rows already naming one of these tokens SHALL stay as they are, the missing ones SHALL be appended after the existing rows, and a missing table SHALL be added with herdr's default rows followed by them;
- `[ui]` holds `sidebar_width` of at least 34 and `sidebar_max_width` of at least 36, raising smaller values and keeping larger ones.

It SHALL keep everything else in the file, comments and order included. Before writing it SHALL copy the file to a backup next to it; it SHALL run `herdr config check` before and after writing, and when the check after writing fails with other output than before it SHALL restore the backup and report the check's output; the same failure as before (issues the user's config already had) SHALL be reported and the edit kept. Then it SHALL run `herdr server reload-config`, reporting a failure without undoing the edit. The report SHALL list each item as added, already there or skipped with the reason, and name the backup. When nothing is missing it SHALL write nothing and make no backup.

#### Scenario: Fresh config
- **WHEN** `config.toml` has no keybinding for spec-kanban, no `[ui.sidebar.spaces]` and no sidebar width, and the user invokes `spec-kanban-setup`
- **THEN** the file gains the keybinding, the table with herdr's default rows and the three kanban rows, and both widths; the check passes, the config is reloaded and `prefix+o` opens the Board

#### Scenario: Own rows kept
- **WHEN** `[ui.sidebar.spaces]` has the user's own rows and none of the kanban tokens
- **THEN** the user's rows stay first and unchanged, and the three kanban rows follow them

#### Scenario: Run twice
- **WHEN** the user runs `kanban setup` a second time
- **THEN** the file is unchanged, no backup is written and the report lists every item as already there

#### Scenario: Key taken
- **WHEN** another `[[keys.command]]` entry already uses `prefix+o`
- **THEN** no keybinding is added and the report names the conflict and how to bind `spec-kanban-open` to another key

#### Scenario: Check fails
- **WHEN** `herdr config check` rejects the edited file
- **THEN** the backup is restored, the report shows the check's output, and the command fails

#### Scenario: Issues already there
- **WHEN** `herdr config check` already reports an issue for the user's config, such as an unknown key, and reports the same after the edit
- **THEN** the edit stays, the report shows the issue, and the config is reloaded

#### Scenario: Wider sidebar kept
- **WHEN** `[ui]` sets `sidebar_width = 40`
- **THEN** it stays 40

## MODIFIED Requirements

### Requirement: Keybinding opens the Board
The repository SHALL provide a herdr config snippet that binds `prefix+o` to the `spec-kanban-open` action. The setup action (see "Setup adds the plugin's herdr config") SHALL add it, and the README SHALL name the setup action first and the snippet as the manual way.

#### Scenario: Snippet applied
- **WHEN** the user copies the snippet into `~/.config/herdr/config.toml`, reloads the config, and presses `prefix+o`
- **THEN** the Board opens exactly as if the action had been invoked

#### Scenario: Applied by setup
- **WHEN** the user invokes `spec-kanban-setup` after installing and presses `prefix+o`
- **THEN** the Board opens exactly as if the action had been invoked
