## Why

Without a configured `base`, a new worktree starts from the remote's default branch (`origin/HEAD`), else `main`, `master` or `develop`. Teams that plan on another branch (an integration branch, a release branch, a long-running feature branch) get worktrees from the wrong place and the error `<change> is not on main`, although the Change is committed on the branch they are on. The branch the user is checked out on is where the Change was planned, so it is the better default. The base is also detected again at every use: the Handoff asks to merge into whatever the base is when the agent finishes, so a later `git switch` in the Project would send the merge to the wrong branch once the current branch is the default.

## What Changes

- **Base rule (both Sources):** the configured `base` wins; without one, the base is the branch the Project's checkout is on. Only when the checkout is on no branch (detached HEAD, mid-rebase) does the old detection apply: `origin/HEAD`, else `main`, `master`, `develop`.
- **Recorded base:** when Start or a wave member creates a new branch for a Change, the plugin records the ref that branch started from in its state directory. The Handoff prompt and the Spec Kit merge check use the recorded base, since it is where the branch really came from (the configured `base` at that time, the current branch, or `wave-<N>`); without a record they use the base rule.
- **`commit: true`** now usually applies, since the current branch is the base by default.
- **Waves:** branch `wave-<N>` starts from the base by the new rule; the wave record already keeps its base for `wave finish`.
- **Spec Kit:** a Feature is Archived when its branch is merged into its recorded base, else into the base by the rule; the merge state takes one git call per distinct base.
- **BREAKING (behaviour):** a Project whose checkout sits on a branch other than its default branch now gets worktrees from that branch. Set `base` to keep the old target.

Non-goals: no new config key; no change to an existing Change branch (it keeps its own history); no automatic rebase or merge.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-start`: "Base of a new worktree" uses the current branch and records the base; "Start commits the plan when configured" scenarios follow the new default.
- `agent-handoff`: the Handoff merges into the recorded base.
- `speckit-source`: "Merged branch archives a Feature" checks against the recorded base.
- `waves`: the wave branch starts from the base by the new rule.

## Impact

- **Code:** `internal/worktree` (`Base` order), `internal/cache` (base record per Change), `internal/start` (record on branch creation, Handoff reads it), `internal/source/speckit` (per-Feature base), `cmd/kanban` wiring.
- **Docs:** README (worktree section, `base`), CHANGELOG, a new ADR superseding the base paragraph of ADR 0007.
- No new dependencies; the Card cache format is unchanged.
