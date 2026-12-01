## Context

`config.Parse` decodes into a struct of pointers (`raw`), validates it, and fills a `Config` on top of `Default()`. `config.Load(dir)` reads `dir/config.json`. Callers in `cmd/kanban` load the config before they know the Project in some paths (`kanban start`, `escalate`, `stage`, `sync`), because `sources(cfg)` needs the `source` preference to build `detect`. `internal/cache` already keys per-Project files by a 16-hex-digit SHA-256 prefix of the path and treats a file whose `project` field differs as missing.

## Goals / Non-Goals

**Goals:**
- Per-Project settings that stay private to the user, layered per key over the global file.
- One loading function for every caller that knows its Project.

**Non-Goals:**
- No file in the repository, no team layer, no UI (m21-config-form).

## Decisions

### D1: Layer the raw pointers, validate once
Split `Parse` into `decode(b) (raw, error)` (JSON, unknown keys, types) and `build(raw) (Config, error)` (rules and defaults). Layering merges two `raw` values: every non-nil pointer of the Project raw replaces the global one; `wave.size` merges inside `wave`. `build` runs on the merged raw, so the rules (`prompt` needs `{change}`, at least one Phase shown, `instructions` ignored when `prompt` is set) hold for the result. A Project raw that fails `decode` or whose own `build` fails is dropped as a whole, so a broken Project file never half-applies.
Alternative: merge two built `Config` values. Rejected: a `Config` cannot tell "set to the default" from "not set", so a Project could not set `worktree` back to `true` or `hide` back to `[]`.

### D2: `LoadFor(dir, project)`
`Load(dir)` stays for the global file. `LoadFor(dir, project)` returns the layered `Config` and a warning that names the file(s) with problems. The Project file is `dir/projects/<hash>.json`, using the same hash as `internal/cache` (moved into a tiny shared helper or duplicated in two lines; duplication is fine). The `project` key is accepted only in Project files and must equal `filepath.Clean(project)`; a mismatch means "missing".

### D3: Two-step Source preference
Callers that must find the Project first (`kanban start`, `escalate`, `stage`, `sync`, `wave`) load the global config, call `project.Find` with its `detect`, then call `LoadFor` for the found Project and build `sourceFor` from the layered settings. `detect` is the same for both Sources (it only asks whether either tool is present), so the first step never finds a different Project. The sidebar sync loads per Project it refreshes.

### D4: Board reload
`boardConfig.Reload` calls `LoadFor(dir, proj)`. `c` still opens the global `config.json`; editing a Project file by hand works and is picked up on reload. m21 adds the form for both levels.

### D5: Docs
README Settings: a short "Per-Project settings" paragraph with the path pattern (`herdr plugin config-dir spec-kanban` + `/projects/`), the layering, the `project` key and the moved-Project limit. CHANGELOG under Unreleased.

## Risks / Trade-offs

- [Hand-writing the hashed file name is awkward] → Accepted for m20; m21's form creates the file. Until then the README names the hash rule (first 16 hex digits of SHA-256 of the absolute path).
- [Project moved] → Its settings silently stop applying; documented. The file stays and can be renamed by hand.
- [Two warnings at once] → One footer line naming both files; it may be truncated on a narrow Board, as long warnings already are.
