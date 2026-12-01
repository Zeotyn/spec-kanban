## Why

All settings are global: one `config.json` for every Project. Some settings belong to a Project rather than to the user, such as `base` (a company repository plans on `develop`), `source`, `commit` or `hide`. Today the user has to edit the global file whenever they switch Projects. The settings must stay private to the user: a file in the repository could be committed by accident, would clutter every Project, and would let a cloned repository steer the user's agent.

## What Changes

- **Project config:** an optional file per Project in the plugin's config directory, `projects/<hash of the Project path>.json`, holding a `"project"` field with the Project's absolute path and any of the global keys. It is never written into the Project.
- **Layering per key:** a key set in the Project config wins over the global `config.json`, which wins over the default. Keys left out are inherited.
- **Validation:** the same keys and rules as the global file. A broken Project config is ignored with a warning naming its file; the global settings then apply.
- **Readers:** the Board, its reload after `c`, `kanban start`, the watcher, waves, `escalate`, `stage` and the sidebar sync use the layered settings of the Project they work on.
- **Moved Projects:** a Project config is found by the Project's path; after a move or rename it is no longer found (documented).
- `c` on the Board still opens the global `config.json` in m20; the settings form comes in m21-config-form.

Non-goals: no config inside the repository, no team-shared layer, no form, no migration.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kanban-config`: new requirements for the Project config with its layering, and for a broken Project config.

## Impact

- **Code:** `internal/config` (Project file path, raw layering, `LoadFor(dir, project)`), `cmd/kanban` (every `config.Load` call that knows the Project; the Source preference is read in two steps: global to find the Project, then layered).
- **Docs:** README Settings section, CHANGELOG.
- Relation to m19-base-from-head: `base` can now be set per Project; m19's rule (configured `base`, else the current branch) reads the layered value. No conflict in code beyond the shared README paragraph.
