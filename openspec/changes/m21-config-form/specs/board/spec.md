## MODIFIED Requirements

### Requirement: Edit the config from the Board
`c` on the Board SHALL open the settings form (see "Settings form") over the Board. When the form closes with changes, the Board SHALL read the config again: hidden Phases, the wave size and every later Start, Verify and Archive SHALL use the new settings (except `source` and the `base` Spec Kit reads merged Features against, which apply when the Board opens next), all marks SHALL be cleared when they exceed a lowered wave size, and a config that is broken SHALL show the config warning in the footer until the next key and mean the fallback settings, as at opening. When the config directory cannot be determined, `c` SHALL show a short notice and open no form. The selection and the filter SHALL stay. The key help SHALL list `c`.

#### Scenario: Change instructions for good
- **WHEN** the user presses `c`, selects the instructions row, presses `⏎`, writes `with TDD` in the editor, quits it and presses `esc`
- **THEN** the Board is shown again, and the next `s` sends `/opsx:apply <change> with TDD`

#### Scenario: Hide a Phase
- **WHEN** the user presses `c`, marks Archived in the hide row and presses `esc`
- **THEN** the Board no longer shows the Archived column

#### Scenario: No config yet
- **WHEN** no `config.json` exists and the user presses `c`
- **THEN** the form opens with every setting at its default and marked as default, and no file is created until a change is saved

#### Scenario: Broken config
- **WHEN** the user presses `E` in the form, leaves invalid JSON in the editor and quits it
- **THEN** the form shows the config warning naming the file and the problem and the default values for that level, and after `esc` the Board's footer shows the warning

#### Scenario: Lowered wave size
- **WHEN** 3 Ready Cards are marked, the user presses `c`, lowers the wave size to 2 and presses `esc`
- **THEN** no Card is marked anymore

## ADDED Requirements

### Requirement: Settings form
The settings form SHALL list one row per setting, `agent`, `worktree`, `base`, `commit`, `source`, `hide`, `wave.size`, `instructions` and `prompt`, each with a short label, its value, and where the value comes from: `project`, `global` or `default`. It SHALL show the level being edited, Global or Project, and `tab` SHALL switch between them; the Project level SHALL name the Project. `j`/`k` (and the arrow keys) SHALL select a row. Below the rows the form SHALL show a help text for the selected row, saying what the setting does and which values it takes, and a key line. The controls SHALL be:
- on/off (`worktree`, `commit`): `space` toggles;
- choice (`agent`: automatic and herdr's agent kinds; `source`: automatic, `openspec`, `speckit`; `base`: current branch and the Project's local branches): `←`/`→` (and `h`/`l`) step through the choices;
- Phases (`hide`): `←`/`→` move between the five Phases and `space` toggles one; the last shown Phase SHALL not be hidden, and the form SHALL say so;
- number (`wave.size`): `←`/`→` lower or raise it, never below 2;
- text (`instructions`, `prompt`): `⏎` SHALL suspend the form and open the field's value alone in the user's editor (`$EDITOR`, `vi` when unset) in a temporary file; when the editor exits, the text without trailing line breaks SHALL become the value, and an empty text SHALL unset it. A `prompt` without `{change}` SHALL be refused with a notice and the old value kept.
When `prompt` is set in the effective settings, the `instructions` row SHALL be dimmed and say `ignored because prompt is set`. On the Project level, `⌫` SHALL remove the Project's value of the selected row, so the row shows the inherited value again. `esc` SHALL close the form and save each level that was changed (see the kanban-config spec); `u` SHALL discard all changes of both levels and keep the form open; `E` SHALL open the current level's file in the user's editor as is, read it again when the editor exits, and discard unsaved changes of that level first. A file that is broken SHALL open with a warning naming it and the problem, and with that level empty. The key help of the Board SHALL list `c` as opening the settings.

#### Scenario: See all settings
- **WHEN** the global `config.json` is `{"commit": true}`, there is no Project config, and the user presses `c`
- **THEN** the form lists all nine settings, `commit` shows on with `global`, `worktree` shows on with `default`, and the help text describes the selected row

#### Scenario: Override for this Project
- **WHEN** the user presses `c`, `tab` to the Project level, selects `base`, steps to `develop` and presses `esc`
- **THEN** the Project config holds `"base": "develop"`, the global `config.json` is unchanged, and the next Start in this Project uses `develop`

#### Scenario: Inherit again
- **WHEN** the Project config sets `base` to `develop`, the user selects `base` on the Project level, presses `⌫` and `esc`
- **THEN** the Project config no longer has `base`, and the row shows the global or default value

#### Scenario: Prompt without the Change
- **WHEN** the user edits `prompt` to `go on` and quits the editor
- **THEN** the form says the prompt needs `{change}` and keeps the old value

#### Scenario: Instructions ignored
- **WHEN** `prompt` is set
- **THEN** the `instructions` row is dimmed and says `ignored because prompt is set`

#### Scenario: Discard
- **WHEN** the user toggles `commit`, presses `u`, then `esc`
- **THEN** no file is written and the Board does not reload

#### Scenario: Last shown Phase
- **WHEN** four Phases are hidden and the user tries to hide the fifth
- **THEN** it stays shown and the form says at least one Phase must stay
