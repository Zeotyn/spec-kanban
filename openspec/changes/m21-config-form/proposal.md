## Why

Configuring spec-kanban means knowing the README: `c` opens an empty `{}` in `$EDITOR`, and nothing shows which settings exist, what they do, which values are allowed, or which value applies right now. A typo makes all settings fall back to their defaults. With the Project config from m20-project-config there are two files and a layering rule, which a raw editor makes even harder to follow.

## What Changes

- **Settings form:** `c` on the Board opens a form listing every setting with its current value, instead of `$EDITOR`. Each row has a control that fits its type: on/off (`worktree`, `commit`), a choice (`agent` with "automatic" plus herdr's kinds, `source` automatic/openspec/speckit, `base` "current branch" plus the Project's local branches), a set of Phases (`hide`, at least one shown), a number (`wave.size`, at least 2), and long text (`instructions`, `prompt`), which `⏎` opens alone in `$EDITOR`.
- **Help:** a help text for the selected row under the list, and a key line.
- **Two levels:** `tab` switches between Global and Project. Each row shows where its value comes from (project, global or default). `⌫` on the Project level removes the Project's value so it is inherited again.
- **prompt vs instructions:** the one that does not apply is dimmed and says "ignored because prompt is set".
- **Saving:** `esc` closes the form and saves the changed levels; `u` discards all changes. Only set keys are written. A broken file opens with a warning; saving over it first keeps a copy as `<file>.bak`.
- **Raw file:** `E` in the form opens the current level's JSON file in `$EDITOR`, as `c` does today.
- After saving, the Board reloads the settings as after `c` today.

Non-goals: no new settings, no team layer, no new dependency (built with Bubble Tea and the Board's styles).

**Depends on m20-project-config** (Project config file and layering) and is best done after m19-base-from-head (the `base` choice offers "current branch").

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `board`: "Edit the config from the Board" opens the settings form; a new requirement describes the form.
- `kanban-config`: new requirement for how the plugin writes a config file (only set keys, backup of a broken file, Project file with its `project` key).

## Impact

- **Code:** `internal/board` (form model, view, keys, mouse not required), `internal/config` (encoding a raw config back to JSON, choice lists, per-key source), `cmd/kanban` (wiring the form's load/save and the branch list), `internal/editor` reuse for single fields.
- **Docs:** README (`c` row in the key table, Settings section), CHANGELOG.
- No new dependencies.
