## 1. Stage record and command

- [x] 1.1 `internal/cache`: `WriteStage`, `ReadStages`, `ClearStage` with the round rule (first `review` 1, `review` after `fix` +1, `fix` keeps it, `implement` none), atomic writes, unknown names rejected (design D2); tests
- [x] 1.2 `cmd/kanban`: Project resolution shared by `escalate` and `stage`; subcommand `stage <change> implement|review|fix` with usage errors for missing args, `handoff` or other names, and a Change that is not open; usage text; tests
- [x] 1.3 `internal/start`: stage sentence; Board prompt and wave member prompt put it before the Escalation sentence, `kanban start` does not; tests

## 2. Who sets the stage

- [x] 2.1 Handoff records `handoff` keeping the round; Start from the Board (`s`, `S`) and a wave member's start clear the stage, resume keeps it (design D4); tests
- [ ] 2.2 Holding: a function that turns records, herdr's agents and the open Changes into current, stopped or handoff, current for all when herdr cannot be asked (design D3); tests

## 3. Card and sidebar

- [ ] 3.1 `internal/board`: `stageLine` with full and short form, `■ stopped in …` and `✓ ready to merge` (design D5); table tests for each width and state
- [ ] 3.2 Board: the lookup also returns the stages; open Cards with a stage get the line below the Progress bar; key help explains the symbols; golden files updated
- [ ] 3.3 Sidebar: token `kanban_stage` for the Change `kanban_change` shows, looked up across the checkouts of the repository, cleared without a stage; config snippet gets the `$kanban_stage` row; tests

## 4. Docs

- [ ] 4.1 README: stages, the `stage` command and the new snippet row; CHANGELOG `## Unreleased`: stage line on Cards and in the sidebar

## 5. Verification

- [ ] 5.1 `go test -race ./...`, `go vet ./...`, `gofmt -l .` pass
- [ ] 5.2 `openspec validate m17-review-stages --strict` passes

## Smoke test (user, in herdr)

These have no checkboxes: they do not count as tasks, and only the user runs them.

- Start a Ready Change with `s` and watch its Card: `implement`, then `review 1`, `fix 1`, `review 2`, and `✓ ready to merge` after the Handoff; the sidebar row of its worktree shows the same in short form. Close an agent tab mid-review: the Card shows `■ stopped in review …`
