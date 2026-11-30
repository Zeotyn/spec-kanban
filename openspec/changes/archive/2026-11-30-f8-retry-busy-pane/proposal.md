## Why

Starting m17-review-stages from the Board failed with `claude did not become ready in tab "m17-review-stages", the prompt was not sent: … {"error":{"code":"agent_pane_busy","message":"agent target pane w17:p1 is not an available shell"}}`. herdr's log shows that the ready probe's marker matched, and `herdr agent start` was refused 8 ms later. The marker proves the echo ran, but the shell was still drawing its prompt (starship runs `go version` in a fresh worktree). herdr only accepts `agent start` once the pane is back at its interactive prompt. This is a race. Earlier Starts won it by chance.

The message is wrong as well: Claude was never started, so "did not become ready" sends the user looking in the wrong place.

## What Changes

- **Retry a busy pane.** When `herdr agent start` fails with the error code `agent_pane_busy`, kanban tries it again every 250 ms for up to 5 seconds. Any other error fails at once, as today.
- **Applies to every agent start in a pane:** Start from the Board and with `kanban start`, Verify and Archive in a new tab, a wave's coordinator and members, and Resume.
- **Clear message when it gives up:** `herdr kept refusing the pane as busy in tab "<change>", <kind> was not started`, plus herdr's last error and the pane's last lines. A launch adds `and the prompt was not sent`.

Non-goals: no change to the ready probe; no fixed sleep after the probe; no retry for other herdr errors.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-start`: the requirement "An agent is started only at the shell prompt" gains the retry of a busy pane and the message when it gives up.

## Impact

- **Code:** `internal/start` (one helper for `herdr agent start` with the retry, used by `LaunchUnfocused` in `start.go` and `Resume` in `watch.go`; it reuses the package's `sleep` and `now`).
- **Docs:** README (troubleshooting), CHANGELOG.
- No new dependencies.
