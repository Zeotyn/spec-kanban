## 1. Config: descriptors and saving

- [x] 1.1 Test first: one descriptor per setting with key, label, help, kind; choice options for `agent` (automatic + `Kinds`) and `source`
- [x] 1.2 Implement the descriptor table in `internal/config`
- [x] 1.3 Test first: a row's value and origin from Project raw, global raw or default
- [x] 1.4 Test first: `config.Save` writes only set keys, `{}` for an empty global level, removes an empty Project file, keeps the `project` key, backs up a broken file to `.bak`, writes atomically, refuses an invalid level
- [x] 1.5 Implement value/origin lookup and `config.Save`

## 2. Form

- [x] 2.1 Test first: `c` opens the form with all nine rows, origins and help text; `j`/`k` select; `tab` switches level and names the Project
- [x] 2.2 Test first: controls — `space` on bool, `←`/`→` on choice, Phases toggle with the last shown Phase refused, number never below 2, `⌫` on the Project level inherits
- [x] 2.3 Test first: text rows open the editor with the value alone; trailing newlines trimmed; empty unsets; `prompt` without `{change}` refused with a notice
- [x] 2.4 Test first: `instructions` dimmed with `ignored because prompt is set` when `prompt` is in effect
- [x] 2.5 Test first: `esc` saves only changed levels and reloads the Board; `u` discards; `E` opens the level's raw file and re-reads it; a broken file opens with a warning
- [x] 2.6 Implement the form mode in `internal/board/form.go` and the mode switch in `board.go`; key help lists `c` as settings

## 3. Wiring

- [x] 3.1 `cmd/kanban`: `board.Config` gets `Levels`, `Save`, `Branches`, `Paths`; branches from `git branch --format=%(refname:short)` of the Project
- [x] 3.2 Test: saving a Project-level `base` from the form is used by the next Start (cmd-level, temp config dir)

## 4. Docs

- [x] 4.1 README: key table `c` row, Settings section describes the form, keeps the key table
- [x] 4.2 CHANGELOG under Unreleased

## 5. Check

- [x] 5.1 `go test -race ./...`, `go vet ./...`, `gofmt -l .` clean; `openspec validate --strict m21-config-form`
