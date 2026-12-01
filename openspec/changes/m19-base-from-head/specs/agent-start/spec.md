## MODIFIED Requirements

### Requirement: Base of a new worktree
A new worktree's branch SHALL start from the base: the configured `base` when set, otherwise the branch the Project's checkout is on, whatever the Source. Only when the checkout is on no branch (a detached HEAD, for example during a rebase) SHALL the base be the branch `origin/HEAD` points at, using the local branch of the same name when it exists and the remote branch otherwise, and when `origin/HEAD` is not set, the first existing local branch of `main`, `master` and `develop`. When Start creates a new branch for a Change, the plugin SHALL record per Project and Change, in its state directory, the ref that branch started from, replacing an earlier record of that Change, also when the branch exists although creating the worktree failed, and never `HEAD`, which names no branch; a Start that reuses an existing branch SHALL record nothing. Before creating anything, Start SHALL check that the Change's directory exists on the ref the new worktree starts from (the existing branch named like the Change, otherwise the base), and SHALL otherwise fail with a message naming the Change and that ref.

#### Scenario: Current branch is the base
- **WHEN** no `base` is configured, `origin/HEAD` points at `origin/main`, and the Project's checkout is on `develop`
- **THEN** the new worktree's branch starts from `develop`, and `develop` is recorded as the Change's base

#### Scenario: Default branch from origin
- **WHEN** no `base` is configured, the Project's checkout is on no branch, and `origin/HEAD` points at `origin/develop` with a local `develop`
- **THEN** the new worktree's branch starts from `develop`

#### Scenario: No local copy of the default branch
- **WHEN** no `base` is configured, the Project's checkout is on no branch, `origin/HEAD` points at `origin/main`, and no local `main` exists
- **THEN** the new worktree's branch starts from `origin/main`

#### Scenario: No origin
- **WHEN** no `base` is configured, the Project's checkout is on no branch, the repository has no `origin/HEAD`, and it has local branches `master` and `develop`
- **THEN** the new worktree's branch starts from `master`

#### Scenario: Configured base
- **WHEN** the config sets `base` to `release/2.x` and the Project's checkout is on `develop`
- **THEN** the new worktree's branch starts from `release/2.x`, and `release/2.x` is recorded as the Change's base

#### Scenario: Existing branch records nothing
- **WHEN** a branch `m1-board-view` already exists and the user starts `m1-board-view`
- **THEN** Start works on that branch and leaves any recorded base of `m1-board-view` as it was

#### Scenario: Change not committed on the base
- **WHEN** Change `m1-board-view` exists in the Project's checkout but not on the base `main`
- **THEN** no worktree, branch, tab or agent is created and Start reports that `m1-board-view` is not on `main`

### Requirement: Start commits the plan when configured
When the config sets `commit` to `true` and a Start or a wave would create a new worktree from the base, Start SHALL first commit the uncommitted files of each Change it starts, when all of these hold: the Project is a git checkout, its current branch is the base (a local branch of that name), and the Change's directory in the checkout has uncommitted changes, including new files. Without a configured `base` the current branch is the base, so only a checkout on no branch prevents the commit. The commit SHALL hold only the files under that Change's directory, whatever else is staged or changed, SHALL be one commit per Change with the message `docs: plan <change>`, and SHALL run the repository's hooks. When the commit fails, Start SHALL fail with git's error and create nothing. In every other case, and when `commit` is `false`, Start SHALL commit nothing and check the base as before. When a Change is not on the base and nothing was committed, the error SHALL say how to fix it: `<change> is not on <ref>: commit it there, set base, or set "commit": true`. A Change that already has its own branch SHALL never be committed by Start.

#### Scenario: New Change committed on Start
- **WHEN** `commit` is `true`, the Project is on `main`, no `base` is configured, and `openspec/changes/m15-sort-name-date` exists only uncommitted, while `README.md` is staged too
- **THEN** Start commits only `openspec/changes/m15-sort-name-date` as `docs: plan m15-sort-name-date`, `README.md` stays staged and uncommitted, and the worktree is created from `main` with the Change in it

#### Scenario: Committed on a non-default branch
- **WHEN** `commit` is `true`, no `base` is configured, `origin/HEAD` points at `origin/main`, the Project's checkout is on `feature-x`, and the Change exists only uncommitted
- **THEN** Start commits the Change on `feature-x` and creates the worktree from `feature-x`

#### Scenario: Edited plan committed
- **WHEN** `commit` is `true`, the Change is on the base, and its `tasks.md` has uncommitted edits
- **THEN** Start commits the edit before creating the worktree, so the worktree holds the edited `tasks.md`

#### Scenario: Checkout on another branch
- **WHEN** `commit` is `true`, the config sets `base` to `main`, the Project's checkout is on `feature-x`, and the Change is not on `main`
- **THEN** Start commits nothing and fails with `m15-sort-name-date is not on main: commit it there, set base, or set "commit": true`

#### Scenario: Commit off
- **WHEN** `commit` is `false` or not set and the Change exists only uncommitted
- **THEN** Start commits nothing and fails with the same message

#### Scenario: Hook refuses
- **WHEN** `commit` is `true` and the repository's pre-commit hook refuses the commit
- **THEN** Start fails with git's error and creates no worktree, tab or agent

#### Scenario: Wave
- **WHEN** `commit` is `true`, the Project is on `main`, and a wave is started with `m15-a` and `m15-b`, both only uncommitted
- **THEN** `m15-a` and `m15-b` are committed as two commits before branch `wave-<N>` is created from `main`
