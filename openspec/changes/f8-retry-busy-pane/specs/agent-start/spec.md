## MODIFIED Requirements

### Requirement: An agent is started only at the shell prompt
Before the plugin starts an agent in a pane (Start, Resume, Verify and Archive alike, in a new tab or in the Change's reused tab), it SHALL wait until the pane's shell is at its interactive prompt. herdr reports no such state, so the plugin SHALL probe: it types into the pane, as one line, a space followed by a command that prints a marker which does not appear in the typed line itself (`echo kanban-rea""dy-<nonce>` prints `kanban-ready-<nonce>`), and waits until the pane shows that marker. A `<nonce>` SHALL be unique per probe, so that neither the typed echo nor an earlier probe's output in the same pane can satisfy the wait. A probe that is not answered within 2 seconds SHALL be followed by a new probe with a fresh nonce; the plugin SHALL give up after 60 seconds in all, and SHALL then start no agent and report the failure as in "Start reports herdr failures". A pane that cannot take the probe (herdr refuses it, for example because the pane is gone) SHALL end the wait at once with that error. Only after the marker appeared SHALL the agent command be typed. herdr itself only starts an agent in a pane whose shell is back at its interactive prompt, and the marker can appear while the shell is still drawing that prompt. When herdr refuses to start the agent because the pane is busy (error code `agent_pane_busy`), the plugin SHALL try again every 250 milliseconds for up to 5 seconds, without a new probe. Any other error SHALL end the start at once, as before. When herdr still refuses the pane as busy after 5 seconds, the plugin SHALL start no agent and report that herdr kept refusing the pane as busy in the Change's tab, that the agent was not started (and, for a launch, that the prompt was not sent), with herdr's last error and the pane's last lines; it SHALL not say that the agent did not become ready.

#### Scenario: Shell rc asks a question
- **WHEN** the user's `.zshrc` ends in a prompt that reads one key, like oh-my-zsh's `[Y/n]` update question, and the user presses `s` on Card `m1-board-view`
- **THEN** the first probe's space answers that question, the shell runs the rest of the probe at its prompt and prints `kanban-ready-<nonce>`, then Claude is started and receives `/opsx:apply m1-board-view`; `laude` is never typed

#### Scenario: Shell rc reads a whole line
- **WHEN** the user's rc reads a whole line before continuing, and the user presses `s` on Card `m1-board-view`
- **THEN** the first probe is swallowed as that line, a second probe with another nonce is typed after 2 seconds and answered at the prompt, and Claude is started once

#### Scenario: Slow rc without a dialog
- **WHEN** the user's rc takes 3 seconds (nvm, conda) and the user presses `s`
- **THEN** the probes typed meanwhile run as soon as the prompt appears, the wait ends with the first marker the pane shows, and Claude is started

#### Scenario: Shell already at its prompt
- **WHEN** the agent of `m1-board-view` has exited, its shell is at its prompt, and the user starts the Change again
- **THEN** the first probe is answered at once and Claude starts in that tab without a noticeable delay

#### Scenario: Earlier marker in the same tab
- **WHEN** the tab of `m1-board-view` still shows `kanban-ready-a1b2c3` from an earlier Start, and the Change is started again
- **THEN** the new probe uses another nonce and only its own marker ends the wait

#### Scenario: Resume waits too
- **WHEN** the Change `m1-board-view` with the recorded `claude` session `abc` is resumed in a new tab
- **THEN** the probe runs before `claude --resume abc` is typed

#### Scenario: Shell never reaches its prompt
- **WHEN** the shell of the new tab shows a wizard that takes the probes as input and never reaches a prompt, and the user presses `s`
- **THEN** after 60 seconds no agent is started, and the failure says the shell did not reach its prompt in the Change's tab and shows the pane's last lines

#### Scenario: Pane gone during the wait
- **WHEN** the user closes the new tab while the plugin is still probing
- **THEN** the wait ends at once with herdr's error and no further probe is typed

#### Scenario: Prompt still drawing
- **WHEN** the user presses `s` on Card `m17-review-stages`, the probe's marker appears while starship still draws the prompt of the new worktree, and herdr refuses the first `agent start` as `agent_pane_busy`
- **THEN** the plugin tries again after 250 milliseconds, herdr accepts it, Claude starts and receives `/opsx:apply m17-review-stages`, and nothing is reported

#### Scenario: Pane stays busy
- **WHEN** herdr refuses every `agent start` for the tab `m17-review-stages` as `agent_pane_busy` for 5 seconds
- **THEN** no agent is started, and herdr shows `spec-kanban: start failed` saying herdr kept refusing the pane as busy in tab `m17-review-stages` and the prompt was not sent, with herdr's error and the pane's last lines, and the failure log holds it

#### Scenario: Other agent start error
- **WHEN** herdr refuses `agent start` with an error other than `agent_pane_busy`
- **THEN** the plugin does not try again and reports that error as before

#### Scenario: Resume retries too
- **WHEN** the Change `m1-board-view` with the recorded `claude` session `abc` is resumed and herdr refuses the first `agent start` as `agent_pane_busy`
- **THEN** the plugin tries again and `claude --resume abc` starts in that tab
