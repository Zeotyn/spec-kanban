## Why

spec-kanban needs no config of its own, but two things only exist in herdr's `~/.config/herdr/config.toml`: the keybinding that opens the Board and the sidebar rows that show `$kanban_change`, `$kanban_stage` and `$kanban`. A plugin manifest cannot declare either, so after `herdr plugin install` the user must copy them by hand. The README explains this in two places far apart (Install and Sidebar), so new users miss the sidebar part, and without the keybinding the Board is only reachable through `herdr plugin action invoke spec-kanban-open`. Installing should be close to plug and play.

## What Changes

- **New action `spec-kanban-setup`:** it opens a popup that runs `kanban setup` and shows what it did until a key is pressed.
- **`kanban setup`:** it adds what spec-kanban needs to herdr's `config.toml` (`HERDR_CONFIG_PATH` when set):
  - the keybinding `prefix+o` → `spec-kanban-open`, unless the action is already bound;
  - the rows `$kanban_change`, `$kanban_stage` and `$kanban` in `[ui.sidebar.spaces]`, appended to existing rows or with herdr's default rows when the table is missing;
  - `sidebar_width = 34` and `sidebar_max_width = 36` in `[ui]`, only raising smaller values.
  It writes a backup first, changes nothing that is already there, runs `herdr config check` and restores the backup when the check fails, then runs `herdr server reload-config`. A second run changes nothing.
- **README Quick start** at the top: install, then the setup action, in two lines; the manual snippet stays as the fallback for users who keep their config themselves.

Non-goals: no setup during `herdr plugin install` (the install does not change the user's config without being asked); no removal on uninstall; no other herdr settings.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `plugin-host`: new requirement for the setup action and `kanban setup`; the keybinding requirement names the setup action as the way to apply the snippet.

## Impact

- **Code:** `cmd/kanban` (subcommand `setup`, usage), a new package for editing herdr's config as text, `herdr-plugin.toml` (action and pane).
- **Docs:** README (Quick start, Install, Sidebar), CHANGELOG.
- No new dependencies: the config is edited as text, so the user's comments and order stay.
