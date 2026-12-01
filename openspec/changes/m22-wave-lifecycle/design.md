## Context

See proposal.md for motivation. How waves work today:

- **Board:** `boardWave.Start` only spawns `kanban wave-launch <changes…>`. The Board quits as soon as the spawn succeeds (`startedMsg` with a nil error). `launchWave` and `start.Wave` then run detached: Ready check, plan commits, the check that each plan is on the base, worktree, wave record, coordinator launch and tab focus. Every failure goes to `fail()`, which writes `failures.log` and shows a herdr notification. That small notification is the message users miss.
- **Coordinator:** Nobody watches the coordinator. `wave finish` tells the Main agent directly through `tell`/`tellOrQueue`.
- **Members:** Each member is watched by `start.Watch` in its detached `wave-member` process. `handoff` runs `pane close`, then `Tell`.
- **Board view:** `View` renders exactly one of help, form, detail or Board. The wave question (`m.asking`), the notices and `starting…` are one footer line each.

## Goals / Non-Goals

**Goals:**
- The coordinator's pane closes at its Handoff, before the Main agent removes the worktree.
- A failed wave start, and every Board-run failure, is visible until the user dismisses it.
- The smallest diff, reusing `Tell`, `fail` and the help overlay's frame.

**Non-Goals:**
- No Stall for the coordinator. It escalates itself, and it waits for members by design.
- No restart of a dead watcher. Members do not get one either.
- No compositing of a box over the visible Cards. See decision 5.

## Decisions

1. **The coordinator watch is a small loop, not `start.Watch`.** `Watch` is built around a Change: it loads tasks, checks the checkout, sends Stalls and records sessions. The coordinator's finished condition is the wave record, not tasks. A separate `start.WatchCoordinator(name, settled func() (finished bool), handoff func(pane string), run)` is about 25 lines and reuses `agent wait`/`getAgent`:
   1. Wait until the agent settles, as `Watch` does.
   2. Re-read the wave record. If the wave is finished and the Handoff has not gone out, record the Handoff as sent, run `pane close`, then `Tell(run, main, pane, text)`. If no Main agent takes the prompt, show the notification `spec-kanban: wave <N> finished`.
   3. Otherwise re-read the agent (as `Watch` does, to catch a turn that passed meanwhile), wait for `working` and loop.
   4. When the coordinator goes away (tab closed, herdr gone), read the record once more: a wave finished but not handed off still gets its prompt, without the pane close. On exit the watcher sets `Watcher` back to 0.

   It runs in the detached `wave-launch` process right after `LaunchUnfocused`, the same way `waveMember` runs `watch`. *Alternative:* generalise `Watch` with a `finished` callback. That touches every member and Start path for a different trigger, so it was rejected.

2. **`wave finish` knows whether a watcher runs through a pid in the wave record.** The watch process writes `os.Getpid()` into `Wave.Watcher` before it loops. `wave finish` treats the watcher as alive when `syscall.Kill(pid, 0)` succeeds.
   - **Alive:** `wave finish` marks the wave finished and prints the end-your-turn line. The watcher sends the prompt at the next settle.
   - **Dead or 0** (herdr restarted, machine rebooted, record from before m22): `wave finish` sets `HandedOff` and tells the Main agent itself, as today. One extra step asks the Main agent to `herdr pane close <coordinator pane>` before `git worktree remove`.

   A `HandedOff` flag in the record makes the prompt go out once even if both paths race: whoever writes `HandedOff` first sends. The record is one file per wave, and only these two writers touch the flag. *Alternatives:* `wave finish` always spawns a short-lived handoff waiter. That drops the agreed watcher from the wave start, and it leaves an unwatched coordinator closed by hand without any signal, so it was rejected. Another option was a heartbeat file, which adds more moving parts than a pid check. PID reuse after a reboot is possible but harmless: the only effect is that no prompt goes out until the user notices, and the Board's badges are already gone. Record it as a risk.

3. **Drop reasons** become `Wave.Reasons map[string]string` (`omitempty`). `wave drop N c why…` joins `rest[1:]`. The finish text renders `c4-foo (why)` for each dropped member. `waveMain`'s usage check stays as it is, and `member()` accepts `len(rest) >= 1`.

4. **The wave start splits at the same seam as Start.** `start.Wave` becomes:
   - `PrepareWave`, which runs in the Board: the checks, `commitPlan`, the on-base check, `createWorktree` and `record`. It returns pane, tab and path.
   - `LaunchWave`, which runs detached: `LaunchUnfocused` with the coordinator prompt, then `tab focus`, then the coordinator watch. If `LaunchUnfocused` fails, it forgets the record, as today.

   `boardWave.Start` runs `PrepareWave` in the Board's command and spawns `wave-launch <N>`. The detached process reads the wave record for pane and members. This mirrors `startOne` (`Prepare` in the Board, `spawn("launch", …)`), so "fails before the Board closes" means the same thing for both. The base for the wave box comes from `worktree.Base(cfg.Base, git)` through a new `Wave.Base func() string`. That is cheap: one `symbolic-ref`, or `cfg.Base`.

5. **One overlay helper for the wave box and the failure box.** `box(title, body, last string) string` renders a rounded frame, using the help view's border style, at most 60 cells wide or the view's width minus 4. `lipgloss.Place` centers it in the body area: `View` renders header, the placed box in place of `body()` and the footer. Help keeps its own full view, and only the frame style is shared.
   - **State:** a new `m.failed string` field holds the error and `m.failedStep` holds the step. When `m.asking` is set, the wave box shows.
   - **Keys:** an open failure box swallows the next key or click and closes. `ctrl+c` quits.

   *Alternative:* true compositing over the Cards. lipgloss v1 has no layer support, and line-splicing ANSI strings is fragile, so it was rejected. Replacing the body is clear enough, because the header stays visible.

6. **Which errors go to the box.** Every `startedMsg` error goes to the box, except precondition errors. The Board already sets those as notices before it runs anything: not in Review, has no, Draft, Archived, wave Blocked, only Ready, wave size. The busy-agent error comes back through `act`'s `startedMsg`. It is wrapped in a small `notice` error type in `cmd/kanban` (`errors.As`), and the Board keeps it in the footer. The Board learns the type through a `board.Notice` interface, `interface{ Notice() bool }`, so that `internal/board` does not import `cmd`.

7. **Logging box failures.** The Board's callbacks wrap their error. `startOne`, `act`, resume and `boardWave.Start` call `cache.AppendFailure` with step `start`, `run`, `resume` or `wave` before they return a non-notice error. The record carries `Shown: true`, and "Unseen failure on opening" skips shown records. Moving the opening time instead would also hide older unseen failures and break the config-warning rule. This stays in `cmd/kanban`, next to `fail`, as `shown(step, proj, change, err)`.

## Risks / Trade-offs

- [The coordinator never settles after `wave finish`, for example because it keeps working] → The pane stays open until it does. That is correct: it has not ended its turn.
- [PID reuse makes a dead watcher look alive] → No prompt goes out. The user sees the coordinator's end-your-turn line and the open tab. It is rare and needs a reboot between start and finish. Accepted.
- [Both the watcher and the fallback send] → Avoided because `HandedOff` is set before sending. A torn read across two processes is the same window as the existing wave record writes, so it is accepted.
- [herdr goes away between `wave finish` and the coordinator's settle] → The watcher records the Handoff and cannot deliver it, since herdr is gone. The prompt is lost, as it was before m22. Accepted.
- [`agent wait` fails while the coordinator still runs, and the coordinator runs `wave finish` before the watcher clears its pid] → `wave finish` leaves the prompt to a watcher that is exiting. It needs a herdr glitch in a window of one file read. Accepted.
- [The Board now runs the worktree creation for a wave, so it stays open longer, about 1 to 2 s] → The same cost Start already has. The box says `starting wave…` meanwhile.
- [A wave record written before m22 has no `Watcher`] → It is treated as dead, which gives today's behaviour plus the close step.

## Migration Plan

Nothing to migrate. Old wave records decode with zero values: no watcher, no reasons, not handed off. Rollback means reverting the commit. An active wave started before the upgrade finishes through the fallback.
