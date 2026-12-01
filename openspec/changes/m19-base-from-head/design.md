## Context

`worktree.Base(configured, git)` is the one place that decides the base, and every user calls it again when it needs a base: `start.place` (new worktree, plan commit, "not on" check), `start.Wave` (branch `wave-<N>`), `start.Watch` handoff text, and the Spec Kit merge check (`speckit.(*Source).archive`). Wave members already pass `wave-<N>` as their base, and the wave record already stores its base for `wave finish`. Per-Change state lives in the user state directory as one small file per Change under `<kind>/<hash(project)>/<change>` (sessions, mains, attention, stages), written atomically by `internal/cache`.

## Goals / Non-Goals

**Goals:**
- Configured `base` wins; else the current branch; the old detection only for a checkout on no branch.
- The base a Change's branch really started from is what its Handoff and the Spec Kit merge check use.

**Non-Goals:**
- No new config key, no migration of existing branches, no record for branches Start did not create.

## Decisions

### D1: Reorder `worktree.Base`, keep its signature
`Base(configured, git)`: configured → `git branch --show-current` (non-empty) → `origin/HEAD` (local else remote) → `main`/`master`/`develop` → `"HEAD"`. Every caller gets the new rule without signature changes. The old step "current branch" moves from last to second.
Alternative: a new config value such as `"base": "@current"`. Rejected: opt-in, and the user wants the current branch as the default.

### D2: Record the base where the branch is created
`cache.WriteBase(user, proj, change, ref)` / `ReadBase(user, proj, change) (string, bool)` / `ReadBases(user, proj) map[string]string`, stored as plain text under `bases/<hash(project)>/<change>` in `cache.UserDir()` next to the Main records, so a worktree agent and the Board agree. `start.place` writes it only on the path that creates a new branch (`ref = worktree.Base(...)`), after `createWorktree` succeeds; reuse paths write nothing. Wave members go through the same path with `Base: wave-<N>`, so they record `wave-<N>`. It also records when `createWorktree` fails but the branch exists afterwards (herdr made it but its output was broken), and never records `HEAD`, which names no branch to merge back into. Recording is best effort: a failed write does not fail Start (the Handoff falls back to the rule).
`place` gets the record function injected (a field on `Worktree`, e.g. `Record func(change, base string)`, nil in tests that do not care), so `internal/start` stays free of direct cache paths, like the other injected runners.

### D3: Readers prefer the record
- Handoff: `cmd/kanban` passes `cmp.Or(base, recorded, cfg.Base)` as `Watched.Base`: a wave member's wave branch first (a member that reused an older branch keeps that branch's earlier record), then the record, then the configured base, and `watch.go` keeps calling `worktree.Base(w.Base, git)`, which returns a non-empty `Base` as is. The record is written before the agent is launched, so reading it when the watcher starts is the same as reading it at the Handoff, and `internal/start` needs no new field.
- Spec Kit: `speckit.New(git, base, bases func(project string) map[string]string)`. `archive` groups the Review Features by `bases[name]`, else the rule's base, and runs `git branch --merged <base>` once per distinct base. A failing call archives none of that group.

Apart from a wave member's wave branch, the record wins over a later change of `base` in the config: it states where the branch came from, which is what a merge needs.

### D4: No cleanup
Records are a few bytes and are replaced by the next Start that creates the branch again. Nothing deletes them, like sessions and Main records.

### D5: Docs
A new ADR 0011 "Base from the current branch" supersedes the base paragraph of ADR 0007 (0007 gets a one-line pointer). README's worktree section and the `base` setting describe the new order; CHANGELOG notes the behaviour change under Unreleased.

## Risks / Trade-offs

- [The user plans on a feature branch by accident] → Worktrees start there and the Handoff merges back there. That is the point of the change; `base` in the config restores a fixed target.
- [Detached HEAD] → Falls back to the old detection, so CI-like or mid-rebase states behave as before.
- [Speckit with many distinct bases] → One git call per base; in practice one or two.
- [Existing worktrees started before this change] → No record, so their Handoff uses the new rule (current branch). Users who switch branches before such a Handoff see the old drift once.
