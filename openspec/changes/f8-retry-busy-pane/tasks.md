## 1. Retry

- [x] 1.1 Add `startAgent(run, change, kind, pane, extra...)` in `internal/start` (design D1): run `herdr agent start … --timeout 60000` plus `extra`; on an error holding `"code":"agent_pane_busy"`, `sleep(250 ms)` and try again until 5 s after the first try by `now()`; return other errors and success at once, and report whether the pane was still busy; table tests with a fake runner and the fake clock of escalate_test.go (accepted at once, busy once then accepted, busy for 5 s, other error not retried), checking the number of `agent start` calls and that no test sleeps
- [x] 1.2 Call it in `LaunchUnfocused` and `Resume` (design D2): a pane still busy gives `herdr kept refusing the pane as busy in tab "<change>", <kind> was not started` (launch: `and the prompt was not sent`) with herdr's error and `tail`; other errors keep today's messages; adjust the launch and resume tests and add one for each message

## 2. Docs

- [x] 2.1 README troubleshooting: Start retries a pane herdr refuses as busy for up to 5 s, else `start failed` with `herdr kept refusing the pane as busy`
- [x] 2.2 CHANGELOG `## Unreleased`: Start no longer fails when the shell is still drawing its prompt, and the message for a pane that stays busy

## 3. Verification

- [x] 3.1 `go test -race ./...`, `go vet ./...`, `gofmt -l .` pass
- [x] 3.2 `openspec validate f8-retry-busy-pane --strict` passes

## Smoke test (user, in herdr)

These have no checkboxes: they do not count as tasks, and only the user runs them.

- With starship (or another slow prompt), start a Change whose worktree is new from the Board: Claude starts once and gets its prompt, and no `agent_pane_busy` failure shows up
- Resume a Change on a Review Card the same way: the session reopens once
