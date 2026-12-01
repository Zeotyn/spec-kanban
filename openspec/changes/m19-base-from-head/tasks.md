## 1. Base rule

- [x] 1.1 Test first: `worktree.Base` returns the configured base, else the current branch, and only on an empty `branch --show-current` falls back to `origin/HEAD`, `main`/`master`/`develop`, `HEAD` (update `TestBase`)
- [x] 1.2 Reorder `worktree.Base` and its doc comment

## 2. Base record

- [x] 2.1 Test first: `cache.WriteBase`/`ReadBase`/`ReadBases` round trip, replace, missing and unreadable records, Projects kept apart
- [x] 2.2 Implement the record under `bases/<hash(project)>/<change>` in the user state directory, written atomically

## 3. Start records the base

- [x] 3.1 Test first: `start.place` calls the injected recorder with the base only when it creates a new branch, not on reuse, not on failure; a wave member records `wave-<N>`
- [x] 3.2 Add the recorder to `start.Worktree` and call it after `createWorktree` succeeds
- [x] 3.3 Wire it in `cmd/kanban` for `kanban start`, the Board's Start and Run, and `wave start`

## 4. Readers use the record

- [x] 4.1 Test first: the Handoff text names the recorded base when there is one, else the rule's base (scenario "Branch switched after Start")
- [x] 4.2 Pass the recorded base as `start.Watched.Base` from `cmd/kanban` (`handoffBase`), so the Handoff uses it
- [x] 4.3 Test first: Spec Kit `archive` checks each Feature against its recorded base, one `branch --merged` per distinct base, a failing base archives none of its Features, no call when nothing is complete
- [x] 4.4 Add the lookup to `speckit.New` and group by base in `archive`; wire it in `cmd/kanban`

## 5. Docs

- [x] 5.1 ADR 0011 "Base from the current branch", pointer in ADR 0007
- [x] 5.2 README: worktree section and `base` setting describe the new order and the recorded base
- [x] 5.3 CHANGELOG under Unreleased, marked as a behaviour change

## 6. Check

- [ ] 6.1 `go test -race ./...`, `go vet ./...`, `gofmt -l .` clean; `openspec validate --strict m19-base-from-head`
