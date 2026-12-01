# plugin-host Specification

## Purpose

Defines how the spec-kanban plugin is built and hosted by herdr: how it is installed, how the open action finds the Project, and how the Board pane opens and closes.
## Requirements
### Requirement: Plugin builds on install
The plugin SHALL provide its `kanban` binary during `herdr plugin install`. When the installed commit is a release whose binary for the machine's OS and architecture can be downloaded and verified against the release checksums, the install SHALL use that binary and SHALL NOT need a Go toolchain. In every other case the plugin SHALL build the binary from source, and the installation SHALL fail with herdr's build error when the binary cannot be built. For a linked development checkout, the repository SHALL document a single command that builds the binary at the path the manifest uses.

#### Scenario: Install of a release without Go
- **WHEN** a user runs `herdr plugin install zeotyn/spec-kanban --ref v<version>` for a published release on a supported OS and architecture, on a machine without a Go toolchain
- **THEN** the install succeeds with the downloaded, checksum-verified binary and `kanban --version` prints `<version>`

#### Scenario: Install from GitHub with Go available
- **WHEN** a user runs `herdr plugin install zeotyn/spec-kanban` on a machine with a Go toolchain
- **THEN** the install succeeds and the plugin's actions can be invoked without further steps

#### Scenario: Install without Go
- **WHEN** a user installs a commit that has no matching release binary (or the download or verification fails) on a machine without a Go toolchain
- **THEN** the install aborts, the plugin is not registered, and herdr shows the failed build command

#### Scenario: Linked checkout
- **WHEN** a developer links the checkout with `herdr plugin link` and runs the documented build command
- **THEN** invoking the open action launches the freshly built binary

### Requirement: Open action opens the Board for the invoking Project
Invoking the `spec-kanban-open` action SHALL open the Board as a popup covering 90% of the terminal width and height. The Board SHALL show the Project that contains the working directory of the pane the action was invoked from; when that pane has no working directory, the Board SHALL use the focused workspace's working directory. A Project is the nearest directory at or above it that any Source recognises: one containing `openspec/changes` (OpenSpec), or one containing both `.specify` and `specs` (Spec Kit).

#### Scenario: Pane inside a Project
- **WHEN** the action is invoked from a pane whose working directory is `<project>/internal/ui`, and `<project>/openspec/changes` exists
- **THEN** a popup opens showing the Board for `<project>` with the Project's directory name as its title

#### Scenario: Pane inside a Spec Kit Project
- **WHEN** the action is invoked from a pane whose working directory is `<project>/src`, and `<project>` contains `.specify/` and `specs/`
- **THEN** a popup opens showing the Board for `<project>` with its Spec Kit Features

#### Scenario: Pane outside any Project
- **WHEN** the action is invoked from a pane whose working directory has no ancestor containing `openspec/changes` or both `.specify` and `specs`
- **THEN** a popup opens with a notice that no project was found, naming both markers as the way to fix it

#### Scenario: herdr cannot open the popup
- **WHEN** the action is invoked while herdr reports the UI as busy (for example, settings are open)
- **THEN** no popup opens and the action's log entry contains herdr's error

### Requirement: Keybinding opens the Board
The repository SHALL provide a herdr config snippet that binds `prefix+o` to the `spec-kanban-open` action. The setup action (see "Setup adds the plugin's herdr config") SHALL add it, and the README SHALL name the setup action first and the snippet as the manual way.

#### Scenario: Snippet applied
- **WHEN** the user copies the snippet into `~/.config/herdr/config.toml`, reloads the config, and presses `prefix+o`
- **THEN** the Board opens exactly as if the action had been invoked

#### Scenario: Applied by setup
- **WHEN** the user invokes `spec-kanban-setup` after installing and presses `prefix+o`
- **THEN** the Board opens exactly as if the action had been invoked

### Requirement: Board closes on q and Esc
The Board SHALL close its popup and return focus to the previously focused pane when the user presses `q` or `Esc`.

#### Scenario: Close with q
- **WHEN** the Board is open and the user presses `q`
- **THEN** the popup closes and the previously focused pane has focus again

#### Scenario: Close with Esc
- **WHEN** the Board is open and the user presses `Esc`
- **THEN** the popup closes and the previously focused pane has focus again

### Requirement: Branch release follows the newest release
The repository SHALL keep a branch `release` that points at the commit of the newest published release. After a `v<version>` release is published, the release pipeline SHALL move `release` to that tag's commit by fast-forward only; when the tag's commit is not a descendant of `release`, the pipeline SHALL leave the branch unchanged and fail that step. Before it moves the branch, the pipeline SHALL install from the published release and SHALL retry that install for a bounded time while GitHub does not serve the release's assets yet. A re-run of the release job for a tag whose release already exists SHALL keep the published release unchanged and continue with the install and the branch move. The README SHALL document installing with `--ref release` so that `herdr plugin update` brings each new release.

#### Scenario: Update brings the newest release
- **WHEN** a user installed with `herdr plugin install zeotyn/spec-kanban --ref release` at `v0.4.0`, `v0.5.0` was published since, and the user runs `herdr plugin update spec-kanban`
- **THEN** the plugin is at the commit of `v0.5.0` with its downloaded, checksum-verified binary, and `kanban --version` prints `0.5.0`

#### Scenario: No new release
- **WHEN** the user runs `herdr plugin update spec-kanban` and no release was published since the install
- **THEN** herdr skips the plugin as unchanged, even when `main` has new commits

#### Scenario: Tag behind the branch
- **WHEN** a tag `v0.4.1` is pushed on a commit that is not a descendant of `release`, which points at `v0.5.0`
- **THEN** the release `v0.4.1` is published, `release` still points at `v0.5.0`, and the pipeline shows the failed branch step

#### Scenario: Assets not served yet
- **WHEN** the release `v0.6.0` was just created and GitHub answers 404 for its `commit.txt` for the first few seconds
- **THEN** the install step tries again, installs the downloaded binary once the assets are served, and `release` moves to the commit of `v0.6.0`

#### Scenario: Re-run after a failed step
- **WHEN** the release job for `v0.6.0` failed after the release was created and is re-run
- **THEN** the existing release and its assets stay as they are, the install step passes, and `release` moves to the commit of `v0.6.0`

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

