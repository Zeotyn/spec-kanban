## 1. Wave record and drop reasons

- [x] 1.1 Test first: `cache.Wave` round-trips `Reasons`, `HandedOff` and `Watcher`, and an old record without them decodes to zero values
- [x] 1.2 Add the three fields to `cache.Wave` with `omitempty`
- [x] 1.3 Test first: `wave drop 1 c4-foo "API conflicts"` records the reason; a second drop without a reason keeps it; a drop with a new reason replaces it; output stays `dropped c4-foo`
- [x] 1.4 Implement the reason in `wave` (`cmd/kanban/wave.go`) and update the usage text

## 2. Coordinator prompt and finish text

- [x] 2.1 Test first: `CoordinatorPrompt` contains `wave drop <N> <change> "<why>"`, step 3 asks for the reason with the drop, and step 5 says to end the turn after finishing
- [x] 2.2 Update `CoordinatorPrompt` in `internal/start/wave.go`
- [x] 2.3 Test first: the finish text lists dropped members as `c4-foo (why)` and leaves out the parentheses without a reason; the fallback variant adds the `herdr pane close <pane>` step before the worktree removal
- [x] 2.4 Extract the finish text into one function used by both the watcher and the fallback

## 3. Coordinator watch and finish as Handoff

- [x] 3.1 Test first, with a fake runner: `WatchCoordinator` changes nothing on a settle while the wave is not finished; after the wave is finished, the next settle closes the pane, then tells the Main pane once; it returns when the agent is gone
- [x] 3.2 Implement `WatchCoordinator` in `internal/start` (reuse `getAgent`, `agent wait` and `Tell`, with the notification fallback)
- [x] 3.3 Test first: `wave finish` with a live watcher pid marks the wave finished, sends nothing and prints the end-your-turn line; with pid 0 or a dead pid it sets `HandedOff` and tells the Main agent with the close step; a second sender sees `HandedOff` and sends nothing
- [x] 3.4 Implement the pid check (`syscall.Kill(pid, 0)`) and the `HandedOff` guard in `wave finish` and in the watcher

## 4. Wave start split

- [x] 4.1 Test first: `PrepareWave` returns the existing errors (not open, not in Ready, not on the base) without creating a worktree or record, and on success returns pane, tab and path with the record written
- [x] 4.2 Split `start.Wave` into `PrepareWave` (runs in the Board) and `LaunchWave` (launch, focus and forget on failure)
- [x] 4.3 Change `boardWave.Start` to run `PrepareWave` in the Board, then spawn `wave-launch <N>`; `wave-launch` reads the record, runs `LaunchWave`, writes its pid as `Watcher` and runs `WatchCoordinator`; a failed launch still goes through `fail` with step `wave`
- [x] 4.4 Add `Wave.Base func() string` to `board.Wave`, filled from `worktree.Base(cfg.Base, git)`

## 5. Board overlays

- [x] 5.1 Test first: with 3 marks, `s` shows a box listing the three Changes, `from main` and `y start · any other key cancels`; `y` shows `starting wave…`; `n` closes the box and keeps the marks; without a base the `from` line is missing
- [x] 5.2 Add the shared `box` helper (rounded frame like help, max 60 cells, centered with `lipgloss.Place` in the body area) and use it for the wave question
- [x] 5.3 Test first: a `startedMsg` error opens the failure box titled `<step> failed` with the wrapped error and `any key closes`; the next key or click only closes it; `ctrl+c` quits; a `Notice()` error stays in the footer; a wave failure keeps the marks
- [x] 5.4 Implement `m.failed`/`m.failedStep` and the key and mouse handling; wrap the busy-agent error in a notice type in `cmd/kanban`

## 6. Logging box failures

- [x] 6.1 Test first: a box failure from Start, act, resume or a wave appends one record with the right step and Change, and records the opening as seen; a notice error writes nothing
- [x] 6.2 Add `shown`, which logs a box failure marked as shown, and call it from the Board's callbacks in `cmd/kanban/main.go` and `wave.go`

## 7. Docs and checks

- [x] 7.1 README: the coordinator tab closes after `wave finish`; `wave drop` takes a reason; failures show in a box
- [x] 7.2 CHANGELOG under Unreleased, including the behaviour change that the coordinator tab no longer stays open
- [x] 7.3 `go test -race ./...`, `go vet ./...`, `gofmt -l .` and `openspec validate m22-wave-lifecycle --strict` pass
