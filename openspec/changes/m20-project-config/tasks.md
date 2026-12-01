## 1. Layered parsing

- [x] 1.1 Test first: splitting `Parse` into decode and build keeps every existing `config_test.go` case green
- [x] 1.2 Split `Parse` into `decode` (JSON, unknown keys, types) and `build` (rules, defaults); `Parse` = decode + build
- [x] 1.3 Test first: merging a Project raw over a global raw per key, `wave.size` on its own, `prompt` from the Project ignoring global `instructions`, `hide: []` and `worktree: true` overriding global values

## 2. Project file

- [x] 2.1 Test first: `LoadFor(dir, project)` with no Project file, a matching one, a `project` mismatch (treated as missing), a missing `project` key, an unknown key, invalid JSON, a broken global plus a good Project file, both broken (warning names both)
- [x] 2.2 Implement `LoadFor` reading `dir/projects/<hash>.json` (first 16 hex digits of SHA-256 of the cleaned absolute path) and the `project` key accepted only there

## 3. Callers

- [x] 3.1 `showBoard` and `boardConfig.Reload` use `LoadFor(cfgDir, proj)`
- [x] 3.2 `kanban start`, `escalate`, `stage`: global config to find the Project, then `LoadFor` for the settings and `sourceFor`
- [x] 3.3 `watch`, `wave` subcommands and `sync` use `LoadFor` for their Project
- [x] 3.4 Test: a `kanban start` in a Project with a Project config that sets `base` and `instructions` uses both (cmd-level test with a temp config dir)

## 4. Docs

- [x] 4.1 README Settings: per-Project settings paragraph (location, `project` key, layering, moved-Project limit, nothing in the repository)
- [x] 4.2 CHANGELOG under Unreleased

## 5. Check

- [x] 5.1 `go test -race ./...`, `go vet ./...`, `gofmt -l .` clean; `openspec validate --strict m20-project-config`
