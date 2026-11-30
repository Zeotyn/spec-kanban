## 1. Config editing

- [x] 1.1 `internal/herdrconf`: find tables, keys and the `rows` array by line; add the keybinding, the kanban rows (appended or with a new table with herdr's default rows) and the widths (raise only) as in design D1–D3; report per item added, already there or skipped; table tests for a missing file, an empty file, own rows, a second run, a taken `prefix+o`, larger widths and a file with comments that must stay byte for byte outside the added lines
- [x] 1.2 Test that the rows and keybinding the package adds match `herdr-config.toml`

## 2. Command and action

- [ ] 2.1 `cmd/kanban`: subcommand `setup [--wait]`: config path from `HERDR_CONFIG_PATH` or `~/.config/herdr/config.toml`, backup only when something changes (design D5), `herdr config check` with restore on failure, `herdr server reload-config` with its failure reported, report printed; `--wait` waits for a key; usage text; tests with a fake runner
- [ ] 2.2 `herdr-plugin.toml`: action `spec-kanban-setup` and popup pane `setup`, opened like the Board (design D4)

## 3. Docs

- [ ] 3.1 README: Quick start at the top (install, then `herdr plugin action invoke spec-kanban-setup`), Install and Sidebar point to it and keep the manual snippet as the fallback, including how to bind the action to another key; CHANGELOG `## Unreleased`

## 4. Verification

- [ ] 4.1 `go test -race ./...`, `go vet ./...`, `gofmt -l .` pass
- [ ] 4.2 `openspec validate m18-setup-action --strict` passes

## Smoke test (user, in herdr)

These have no checkboxes: they do not count as tasks, and only the user runs them.

- With a copy of your config (`HERDR_CONFIG_PATH=/tmp/herdr-test.toml`, starting empty), run `kanban setup`: the file gets the keybinding, the rows and the widths, and `herdr config check` passes. Run it again: nothing changes. Then invoke `spec-kanban-setup` on your real config: the popup lists everything as already there
