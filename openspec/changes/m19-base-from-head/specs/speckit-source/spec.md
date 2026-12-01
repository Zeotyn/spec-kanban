## MODIFIED Requirements

### Requirement: Merged branch archives a Feature
A Feature whose tasks are all completed SHALL be Archived when a local branch named exactly like the Feature exists, is merged into the Feature's base, that is, its tip is reachable from that base, and is checked out in no checkout. The Feature's base SHALL be the one recorded for it when its branch was created (see the agent-start spec), and without a record the base as Start determines it (the configured `base`, else the branch the Project's checkout is on). A branch still checked out (a worktree, or the Project itself) SHALL leave the Feature in Review, since a branch without commits of its own counts as merged while it may hold the agent's uncommitted work. An Archived Feature SHALL show no archive date. A branch that is not merged, or no such branch, SHALL leave the Feature in Review. A Feature with tasks left SHALL never be Archived, so a branch just created from the base does not archive it. The merge state SHALL be read with at most one git call per distinct base per load, and only when some Feature has all its tasks completed; when git fails for a base, no Feature with that base SHALL be Archived.

#### Scenario: Merged after review
- **WHEN** Feature `001-user-login-email` has all 9 tasks checked in the Project and branch `001-user-login-email` is merged into `main`, its recorded base
- **THEN** the Card `001-user-login-email` is in Archived and shows `archived` without a date

#### Scenario: Branch switched after the merge
- **WHEN** branch `001-user-login-email` was created from `main`, is merged into `main` but not into `feature-x`, and the Project's checkout is now on `feature-x`
- **THEN** the Card `001-user-login-email` stays in Archived

#### Scenario: Fresh branch
- **WHEN** Start just created branch `002-export` from `main` and the Feature has 0 of 6 tasks checked
- **THEN** it is in Ready

#### Scenario: Done but not merged
- **WHEN** a Feature has all tasks checked on branch `003-search`, which has commits not in its base `main`
- **THEN** it is in Review

#### Scenario: Done but not committed in its worktree
- **WHEN** the agent of `004-reports` checked all tasks in its worktree on branch `004-reports` without committing, so the branch tip is still the base
- **THEN** it is in Review, and the Handoff asks to merge, delete the worktree's `.specify/feature.json` and remove the worktree

#### Scenario: Worked on the base without a branch
- **WHEN** a Feature has all tasks checked and no branch of its name exists
- **THEN** it stays in Review

#### Scenario: Nothing to check
- **WHEN** no Feature has all its tasks completed
- **THEN** the load runs no git call for merge state
