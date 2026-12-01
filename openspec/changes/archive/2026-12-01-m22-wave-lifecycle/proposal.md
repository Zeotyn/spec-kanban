## Why

A wave never ends cleanly. After `kanban wave finish` the coordinator's tab stays open, as the waves spec demands. The Main agent then removes the wave worktree while the coordinator still runs in it. Members already close their pane at their Handoff, so the coordinator is the only agent left behind.

The Board also hides the two moments that matter. It asks `start wave of N? y/n` in the one-line footer. It runs every wave check (Ready, plan on the base) in the detached launch after it has closed, so a failed wave start reaches the user only as a small herdr notification. Users miss both.

## What Changes

- **`wave finish` is the coordinator's Handoff.** The detached wave launch watches the coordinator as it watches a member. `wave finish` checks the members, marks the wave finished and prints that the Handoff follows when the turn ends. When the coordinator settles after that, the watcher closes the coordinator's pane, then hands the finish prompt to the Main agent. The Main agent keeps the empty-input-line wait and the fallback notification `spec-kanban: wave <N> finished`. The pane closes before the Main agent removes the worktree.
- **Fallback without a watcher.** When the coordinator's watcher is gone (herdr or the machine restarted), `wave finish` hands the finish prompt to the Main agent itself, as it does today. The prompt then also asks the Main agent to close the coordinator's pane before it removes the worktree.
- **Drop with a reason.** The command becomes `kanban wave drop <N> <change> ["<why>"]`, which records an optional reason. The finish prompt lists each dropped member with its reason. The coordinator prompt asks for the reason at the drop instead of in a final report, because no one reads that report once the pane closes.
- **Wave question in a box.** With 2 or more marks, `s` opens a centered box over the Board instead of the footer question. The box lists the marked Changes and the base the wave branches from, and says `y start · any other key cancels`. It shows `starting wave…` while the wave starts.
- **Failure box.** A Start, resume, Verify, Archive or wave start that fails while the Board is open shows a box with the error. The box stays until any key or click and uses the same overlay as the wave question. Short notices stay in the footer, for example `only Ready cards join a wave`, `<name> is not in Review`, a busy agent or a Draft Card.
- **Wave checks before the Board closes.** The wave's checks, plan commits and worktree run in the Board, as Start's preparation already does. Only the coordinator's launch is handed to the background. A Change that left Ready or a plan missing on the base now shows in the failure box, with the marks kept.
- **Box failures are logged.** A failure shown in the box is also appended to `failures.log`, so `kanban failures` lists it. The next opening of the Board does not show it again.

## Capabilities

### New Capabilities

### Modified Capabilities
- `waves`: The wave record keeps drop reasons and whether its Handoff went out, and the coordinator is watched. `wave finish` hands off through the watcher, which closes the coordinator's pane. `wave drop` takes a reason. The coordinator prompt asks for that reason.
- `board`: The wave question becomes a box. Failures of Start, resume, Verify, Archive and wave start show in a failure box. The wave checks run before the Board closes. A failure the box showed is not shown again at the next opening.
- `failure-log`: Failures shown in the Board's failure box are recorded too. Footer notices are still not recorded.

## Impact

- `cmd/kanban/wave.go`: the finish and drop commands, a coordinator watch in the detached wave launch, the split of `launchWave` into a Board part and a detached part.
- `internal/start/wave.go`: `Wave` is split into the preparation (checks, commits, worktree, record) and the coordinator's launch. `CoordinatorPrompt` text changes.
- `internal/start/watch.go`: a small coordinator watch loop next to `Watch`, reusing `Tell`.
- `internal/cache/cache.go`: `Wave` gains `Reasons`, `HandedOff` and `Watcher` (pid).
- `internal/board/board.go`: one overlay helper for the wave question and the failure box. `startedMsg` errors go to the box, and precondition notices stay in the footer.
- `cmd/kanban/main.go`: logging box failures, plus `boardWave` passing the base and the Board-side wave preparation.
- No new dependency. README and CHANGELOG get notes about the closing coordinator tab and `wave drop … "<why>"`.
