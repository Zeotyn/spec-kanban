## MODIFIED Requirements

### Requirement: Starting a wave
Starting a wave of Changes from the Board SHALL first check that each Change is open and in Ready. Then it SHALL create branch `wave-<N>` from the base a new worktree would use (the configured `base`, else the branch the Project's checkout is on, as the agent-start spec determines it), in a new worktree workspace labelled `wave-<N>`. In it, it SHALL start the coordinator, an agent of the kind Start would launch, named `wave-<N>`, only at the shell prompt as for Start, and submit the coordinator prompt (see "Coordinator prompt"). It SHALL record the wave and focus the coordinator's tab. It SHALL start no member itself. When a step fails, it SHALL stop, record no wave, and report the step and herdr's or git's error, as Start does.

#### Scenario: Wave of three
- **WHEN** the user starts a wave of `f5-bar`, `m12-escalation` and `c4-foo` from a Board opened in pane `p1` of a Project whose base is `main`
- **THEN** branch `wave-1` exists from `main` in a worktree workspace labelled `wave-1`, an agent `wave-1` runs there and receives the coordinator prompt naming the three Changes, the wave records `p1` as its Main pane, and none of the three is started

#### Scenario: Wave from the current branch
- **WHEN** no `base` is configured and the Project's checkout is on `develop` while `origin/HEAD` points at `origin/main`
- **THEN** branch `wave-1` starts from `develop`, and `wave finish 1` asks to merge `wave-1` into `develop`

#### Scenario: A member is no longer Ready
- **WHEN** `c4-foo` was started by another Board after it was marked, and the user starts the wave
- **THEN** no wave is started and the error says `c4-foo` is not in Ready
