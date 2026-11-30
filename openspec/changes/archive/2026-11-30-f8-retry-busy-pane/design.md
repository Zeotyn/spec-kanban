## Context

`LaunchUnfocused` (start.go) and `Resume` (watch.go) both run `ready(change, pane, run)` and then `herdr agent start <name> --kind <kind> --pane <pane> --timeout 60000`. Resume adds `-- <resume args>`. Both wrap any `agent start` error as `<kind> did not become ready in tab …` plus `tail(pane, run)`. `herdr.Run` folds herdr's stderr into the error, so the error text holds herdr's JSON, for example `{"error":{"code":"agent_pane_busy",…}}`. The package already has `sleep` and `now` as variables (escalate.go), and tests swap them for a fake clock.

See proposal.md for why.

## Goals / Non-Goals

**Goals:**
- Win the race between the probe's marker and the shell's prompt in both call sites, with one helper.
- Name the real cause when herdr keeps the pane busy.

**Non-Goals:**
- No change to `ready`, and no wait after the probe when herdr accepts at once.

## Decisions

### D1: `startAgent(run, change, kind, pane, extra...)` retries `agent_pane_busy`
It runs `herdr agent start <name> --kind <kind> --pane <pane> --timeout 60000`, plus `extra` (Resume's `--` and its args). On an error that holds `"code":"agent_pane_busy"`, it calls `sleep(250 * time.Millisecond)` and tries again, until `now()` passes 5 s after the first try. Any other error, and success, return at once. It returns the last error and whether the pane was still busy, so the caller can pick the message (D2). Both `LaunchUnfocused` and `Resume` call it.

A busy refusal comes back at once, so 250 ms keeps the added delay small, and 5 s covers a slow prompt (starship, `go version`) by far.

Alternatives:
- A fixed sleep after the probe. That lost because it slows every Start and still loses on a slower prompt.
- A better probe that waits for the prompt itself. That lost because herdr's own check is the one that counts, and only herdr knows it.
- Parse herdr's JSON. That lost because the error is `herdr …: exit status 1: <stderr>`, so a plain substring match is simpler and as exact.

### D2: A separate message for a pane that stays busy
When `startAgent` gives up on a busy pane, the callers return:
- launch: `herdr kept refusing the pane as busy in tab "<change>", <kind> was not started and the prompt was not sent: <err><tail>`
- Resume: `herdr kept refusing the pane as busy in tab "<change>", <kind> was not started: <err><tail>`

Other errors keep today's `did not become ready` messages. Callers report the error as they report every launch error, so the notification and the failure log need no change.

## Risks / Trade-offs

- [herdr changes the error code] → The retry stops matching and the behaviour is the same as today: the start fails at once with herdr's error.
- [A shell that stays busy, like a long rc job after the prompt] → After 5 s the start fails with the new message and the pane's last lines, which show what the shell is doing.
- [A refused `agent start` might have typed something into the pane] → herdr checks the pane before it types the agent command (the refusal says the pane `is not an available shell`), so a retry should not start the agent twice. The smoke test checks this with a slow prompt.
