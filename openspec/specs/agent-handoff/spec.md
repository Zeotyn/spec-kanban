# agent-handoff Specification

## Purpose
Defines what happens after a Change started from the Board settles: the Handoff of a finished Change to the Main agent with its pane closed (including merging and removing its worktree, done by the Main agent), how an unfinished Change reaches the Main agent or the user, by its own Escalation or by a Stall, and how its recorded session can be reopened and watched again.
## Requirements
### Requirement: A Start from the Board is watched until its agent goes away
After a Start from the Board has sent its prompt, or a resume from the Board has started the recorded session, the plugin SHALL watch the Change's agent in the background and evaluate it each time it settles (idle, done or blocked) after working. A resumed agent SHALL be evaluated only after it has worked once, so that reopening a session leads to no Handoff and no Stall by itself. Watching SHALL end with a Handoff, or silently when the agent no longer exists (the agent exited, the tab or pane was closed, herdr stopped). A Start through `kanban start`, a Start or resume that only focused a running agent, and Verify and Archive SHALL not be watched.

#### Scenario: Agent works through several turns
- **WHEN** the agent of `m1-board-view` settles with tasks left, the user answers it within 10 minutes, and it later settles with all tasks completed
- **THEN** the first settle shows no notification and prompts no Main agent, and the second one leads to a Handoff

#### Scenario: User closes the tab
- **WHEN** the user closes the agent tab of a watched Change before it is finished
- **THEN** watching ends without a notification and nothing else is closed or prompted

#### Scenario: Start from a shell
- **WHEN** the user runs `kanban start m1-board-view` and the agent later finishes all tasks
- **THEN** the tab stays open and no Main agent is prompted

#### Scenario: Resumed session finishes the Change
- **WHEN** the user resumes In Progress Change `m1-board-view` from the Board, tells its agent to go on, and it settles with all tasks completed
- **THEN** a Handoff follows as after a Start

#### Scenario: Resumed session of a finished Change
- **WHEN** the user resumes Review Change `m1-board-view` from the Board and does not type anything for 15 minutes
- **THEN** the tab stays open, no Handoff happens and no Main agent is prompted

### Requirement: A Change is finished when all its tasks are done or it is archived
The plugin SHALL read the Change's Progress where the Board reads it, from the Change's checkout when it is worked on in a linked worktree. The Change SHALL count as finished when it is open with at least one task and all of them completed, or when it is archived, either in the Project or inside the Change's linked worktree. A Change that is neither open nor archived SHALL not count as finished.

#### Scenario: Progress from the worktree
- **WHEN** the agent of `m1-board-view` completed all 7 tasks in its worktree and the Project's copy of `m1-board-view` still shows 0/7
- **THEN** the Change counts as finished

#### Scenario: Archived inside the worktree
- **WHEN** the agent of `m1-board-view` archived the Change in its worktree, which is not merged yet
- **THEN** the Change counts as finished and archived

#### Scenario: Change gone
- **WHEN** the Change `m1-board-view` is neither open nor archived anywhere when its agent settles
- **THEN** it does not count as finished

### Requirement: Handoff of a finished Change
When the watched agent settles in idle or done and the Change is finished, the plugin SHALL record the agent's session for the Change, close the agent's pane (which closes its tab when it is the only pane), and submit a prompt to the Main agent that names the Change and its Progress and asks to review it. The finishing step SHALL come from the Project's Source: for OpenSpec, archiving the Change with `/opsx:archive <change>`; for Spec Kit, none without a worktree and deleting the worktree's `.specify/feature.json` unless git tracks it with one (see the speckit-source spec); a Source without a step adds nothing to the prompt. Without a linked worktree on a branch named like the Change, the prompt SHALL ask for the finishing step unless the Change is already archived. With such a worktree, the prompt SHALL name its branch and path and ask, after the review, to merge that branch into the base, to take the finishing step unless the Change is already archived, and then to remove the worktree with `git worktree remove <path>`; it SHALL say never to use `--force`, to keep the branch, and to stop when the merge or the removal does not go through cleanly. The base SHALL be the wave's branch for a member of a wave, otherwise the one recorded for the Change when its branch was created (see the agent-start spec), and without a record the base as Start determines it at the Handoff. The plugin itself SHALL never merge, remove a worktree or delete a branch. When the recorded session is reopenable, the prompt SHALL also say how to reopen it (`s` on its Card, or the agent's resume command in the Change's checkout). The Handoff SHALL work the same for every agent kind.

#### Scenario: Clean finish without a worktree
- **WHEN** `worktree` is off, the Claude agent of `m1-board-view` settles idle, all 7 tasks are completed, and the Board was opened from a pane running an agent
- **THEN** the agent's tab closes and the agent in that pane receives a prompt starting with `m1-board-view is finished (7/7 tasks). Please review it and archive it with /opsx:archive m1-board-view.` that names `claude --resume <session>`

#### Scenario: Clean finish in a worktree
- **WHEN** the agent of `m1-board-view` works in the worktree `~/.herdr/worktrees/spec-kanban/m1-board-view` on branch `m1-board-view`, the base is `main`, and it settles idle with all 7 tasks completed
- **THEN** the agent's pane closes and the Main agent's prompt asks to review the Change, merge branch `m1-board-view` into `main`, archive it with `/opsx:archive m1-board-view`, then run `git worktree remove ~/.herdr/worktrees/spec-kanban/m1-board-view`, never with `--force` and keeping the branch; the worktree and the branch still exist

#### Scenario: Branch switched after Start
- **WHEN** Start created branch `m1-board-view` from `develop`, the user then switched the Project's checkout to `main`, and the agent finishes the Change
- **THEN** the Main agent's prompt asks to merge branch `m1-board-view` into `develop`

#### Scenario: Agent archived the Change in its worktree
- **WHEN** the agent of `m1-board-view` archives the Change inside its worktree and settles idle
- **THEN** the agent's pane closes and the Main agent's prompt starts with `m1-board-view is finished and archived` and asks to merge branch `m1-board-view` and remove the worktree, without asking to archive it

#### Scenario: Agent archived the Change without a worktree
- **WHEN** `worktree` is off and the agent of `m1-board-view` archives the Change and settles idle
- **THEN** the agent's tab closes and the Main agent receives a prompt starting with `m1-board-view is finished and archived. Please review it.`

#### Scenario: Clean finish of another reopenable kind
- **WHEN** the `codex` agent of `m1-board-view` finishes it cleanly with session `abc`
- **THEN** the Main agent's prompt names `codex resume abc`

#### Scenario: Clean finish of a kind without resume
- **WHEN** the configured agent kind is one without a known resume argument (for example `pi`) and its agent finishes `m1-board-view` cleanly
- **THEN** the pane closes and the Main agent receives the same prompt without a way to reopen the session

#### Scenario: Other panes in the agent tab
- **WHEN** the user split the agent tab and a Handoff happens
- **THEN** only the agent's pane closes and the user's other pane stays

#### Scenario: Source without a finishing step
- **WHEN** `worktree` is off and the agent of Spec Kit Feature `001-user-login-email` settles idle with all 9 tasks completed
- **THEN** the Main agent's prompt starts with `001-user-login-email is finished (9/9 tasks). Please review it.` and asks for no archive

### Requirement: An unfinished settle leaves the tab open
When the watched agent settles blocked, or with the Change not finished, the plugin SHALL leave its tab open, show no notification, prompt no Main agent at that moment (see "Stall" for later), and keep watching.

#### Scenario: Agent stops with tasks left
- **WHEN** the agent of `m1-board-view` settles idle with 3 of 7 tasks completed
- **THEN** the tab stays open, no notification is shown and no Main agent is prompted at once

#### Scenario: Agent asks for approval
- **WHEN** the agent of `m1-board-view` settles blocked, even with all tasks completed
- **THEN** the tab stays open, no notification is shown, no Main agent is prompted, and herdr's own sidebar shows the agent as blocked

### Requirement: Session recorded per Change
For every Change started from the Board, the plugin SHALL record the agent kind and the session herdr reports for its agent, once the agent is ready and again at every settle, so the newest session is kept. The record SHALL be kept per Project and Change in the plugin's state directory and survive closing the tab, removing the Change's worktree and restarting herdr. Losing the record SHALL only make the session not resumable from the Board.

#### Scenario: Tab closed by the user
- **WHEN** `m1-board-view` was started from the Board and the user closes its tab before it is finished
- **THEN** the session of `m1-board-view` is still recorded

#### Scenario: Equally named Change in two Projects
- **WHEN** Changes named `m1-board-view` in Projects `alpha` and `beta` were both started from the Board
- **THEN** each Project keeps its own recorded session

### Requirement: Resume a recorded session
Whether a recorded session is reopenable SHALL be decided by the agent kind herdr reported with the session: a session id is reopenable for `claude` (`--resume <id>`), `copilot` (`--resume=<id>`), `codex` (`resume <id>`), `opencode` (`--session <id>`), `cursor` (`--resume <id>`) and `gemini` (`--resume <id>`), the arguments following the agent's executable; every other kind, and a session reported as a path, SHALL be not reopenable. Resuming a Change SHALL choose its tab the way Start does (a running agent is only focused; the exited agent's tab, the Change's worktree reopened or recreated from its branch, or a new tab labelled with the Change), focus it, and start the recorded agent kind in it as the Change's agent with its resume argument, without submitting a prompt. A resume from the Board SHALL then be watched (see "A Start from the Board is watched until its agent goes away"). A failure after the Board closed SHALL be shown as a herdr notification `spec-kanban: resume failed`.

#### Scenario: Resume a finished Change
- **WHEN** the Change `m1-board-view` has the recorded `claude` session `abc`, no agent, and no open workspace for its worktree, and is resumed
- **THEN** its worktree opens as a workspace labelled `m1-board-view` and is focused, Claude runs in it on session `abc`, no prompt is sent, and the tab is not closed before the agent has worked

#### Scenario: Resume after the worktree was removed
- **WHEN** the Main agent removed the worktree of `m1-board-view` but its branch and recorded session remain, and the Change is resumed
- **THEN** herdr recreates the worktree from branch `m1-board-view` and the session is resumed in it

#### Scenario: Resume a Copilot session
- **WHEN** the Change `m1-board-view` has the recorded `copilot` session `abc` and is resumed
- **THEN** Copilot is started in the Change's tab with `--resume=abc`

#### Scenario: Recorded session no longer exists
- **WHEN** the recorded session of `m1-board-view` was deleted from Claude's history and the Change is resumed
- **THEN** the tab stays open with Claude's own error, or herdr shows `spec-kanban: resume failed` when Claude does not become ready

### Requirement: Main pane recorded per Change
A Start or a resume from the Board SHALL record the pane the Board was opened from as the Change's Main pane, per Project and Change in the user's cache directory (not the plugin's state directory, which the Change's agent cannot find), replacing the previous record. When that pane is unknown, the record SHALL say so, and Escalation SHALL fall back to a notification. Escalation SHALL read the Main agent from this record. Losing the record SHALL only make Escalation fall back to a notification.

#### Scenario: Board opened from a Claude pane
- **WHEN** the Board was opened from pane `p1` and the user presses `s` on Card `m1-board-view`
- **THEN** `p1` is recorded as the Main pane of `m1-board-view` in that Project

#### Scenario: Equally named Change in two Projects
- **WHEN** Changes named `m1-board-view` in Projects `alpha` and `beta` were started from Boards opened in panes `p1` and `p2`
- **THEN** `alpha` records `p1` and `beta` records `p2`

### Requirement: Escalation
`kanban escalate <change> <reason>` SHALL hand a Change that cannot go on without a human to the Main agent at once. All arguments after the Change name SHALL form the reason, joined by single spaces. It SHALL run in the Project or in a checkout of the Project's git repository; it SHALL find the Project there, and SHALL fail with a non-zero status and a message, sending nothing, when there is none, when the reason is empty, or when the Change is not an open Change of the Project. Otherwise it SHALL submit this prompt to the Main agent recorded for the Change (see "Main pane recorded per Change"), with Progress read as the Board reads it:

`<change> needs a human (<done>/<total> tasks): <reason>. Its agent <agent> waits in tab <change><where>. 1. Read its open tasks in <tasks file>. 2. If you may do the step yourself, do it and tick its task; otherwise tell the user exactly what to do and wait for them. 3. Then tell its agent to continue: herdr agent prompt <agent> "<what changed>". Do not close its tab; when all tasks are done, the normal Handoff follows.`

`<agent>` SHALL be herdr's agent name of the Change. `<where>` SHALL be `, worktree <path> on branch <change>` when the Change's checkout is a linked worktree, and empty otherwise. `<tasks file>` SHALL be the absolute path of the Change's tasks file in the checkout the agent works in. Whether or not the Main agent takes the prompt (see "Main agent falls back to the attention marker"), Escalation SHALL set the Change's attention marker for an Escalation, so that the next settle of a watched agent leads to no Stall, and SHALL print whether the Main agent received it or only the marker shows it. It SHALL never close, focus or prompt the Change's own agent.

#### Scenario: Worker cannot publish
- **WHEN** the agent of `m1-board-view` works in worktree `~/.herdr/worktrees/spec-kanban/m1-board-view`, has completed 3 of 7 tasks, and runs `kanban escalate m1-board-view needs npm publish and a git tag` while the recorded Main agent is idle
- **THEN** the Main agent receives a prompt starting with `m1-board-view needs a human (3/7 tasks): needs npm publish and a git tag. Its agent m1-board-view waits in tab m1-board-view, worktree ~/.herdr/worktrees/spec-kanban/m1-board-view on branch m1-board-view.`, the worker's tab stays open, the attention marker of `m1-board-view` is set, and the command prints that the Main agent received it

#### Scenario: Without a worktree
- **WHEN** `worktree` is off and the agent of `m1-board-view` escalates with 3 of 7 tasks completed
- **THEN** the prompt says `Its agent m1-board-view waits in tab m1-board-view.` and names `<project>/openspec/changes/m1-board-view/tasks.md`

#### Scenario: No Main agent
- **WHEN** the Board that started `m1-board-view` was opened from a shell pane and its agent escalates
- **THEN** nothing is typed into any pane, no notification is shown, the attention marker of `m1-board-view` is set, and the command prints that only the marker shows it

#### Scenario: Unknown Change
- **WHEN** `kanban escalate m1-bord-view needs a tag` runs and no such open Change exists
- **THEN** nothing is sent, and the command exits non-zero naming `m1-bord-view`

#### Scenario: No reason
- **WHEN** `kanban escalate m1-board-view` runs without a reason
- **THEN** nothing is sent and the command exits non-zero with its usage

#### Scenario: Escalation is followed by no Stall
- **WHEN** the watched agent of `m1-board-view` escalates, ends its turn, and stays idle for more than 10 minutes
- **THEN** the Main agent receives only the Escalation prompt, no Stall prompt

### Requirement: Stall
When the watched agent settles idle or done, the Change is not finished, the agent did not escalate since it last started working, and it does not start working again within 10 minutes, the plugin SHALL submit this prompt to the Main agent once for that settle:

`<change> stopped at <done>/<total> tasks 10 minutes ago without asking for help. Read its output with: herdr agent read <agent> --lines 40. If it waits for something that finishes by itself, do nothing. If it needs a human, tell the user what it needs. To let it continue, run: herdr agent prompt <agent> "<what to do>". Do not close its tab.`

`<agent>` SHALL be herdr's agent name of the Change. When the Progress cannot be read, `at <done>/<total> tasks` SHALL be left out. The 10 minutes SHALL be fixed. When the agent works again within them, nothing SHALL be sent. With the prompt, whether or not the Main agent takes it (see "Main agent falls back to the attention marker"), the plugin SHALL set the Change's attention marker for a Stall. A blocked settle SHALL lead to no Stall.

#### Scenario: Worker stops silently
- **WHEN** the watched agent of `m1-board-view` settles idle at 3 of 7 tasks without escalating and stays idle for 10 minutes
- **THEN** the Main agent receives `m1-board-view stopped at 3/7 tasks 10 minutes ago without asking for help.` followed by the rest of the Stall prompt, once, and the attention marker of `m1-board-view` is set

#### Scenario: Worker goes on by itself
- **WHEN** the watched agent of `m1-board-view` settles idle at 3 of 7 tasks and starts working again after 2 minutes
- **THEN** no prompt and no notification is sent

#### Scenario: User answers in time
- **WHEN** the watched agent of `m1-board-view` settles idle at 3 of 7 tasks and the user answers it in its tab after 5 minutes
- **THEN** no Stall prompt is sent for that settle

#### Scenario: Second silent stop
- **WHEN** after a Stall prompt the agent of `m1-board-view` is told to continue, works, and settles again unfinished for 10 minutes
- **THEN** the Main agent receives a second Stall prompt

### Requirement: Main agent falls back to the attention marker
For a Handoff and a Stall, the Main agent SHALL be the agent, of any kind herdr detects, in the pane the Board was opened from; for an Escalation, the agent in the Main pane recorded for the Change. When there is no such pane, it no longer exists, it is the Change's own agent pane, herdr detects no agent in it, or herdr rejects the prompt (for example because it is blocked), the plugin SHALL type nothing and show no notification. Instead, a Handoff SHALL set the Change's attention marker for a Handoff; an Escalation and a Stall set their marker anyway. The Handoff itself (session recorded, pane closed) SHALL still happen. A Handoff the Main agent took SHALL clear the Change's attention marker.

#### Scenario: Board opened from a shell pane
- **WHEN** the Board was opened from a pane running only a shell (no agent) and a started Change finishes cleanly
- **THEN** the agent's pane closes, no notification is shown, and the attention marker of `m1-board-view` is set

#### Scenario: Main agent blocked
- **WHEN** a Change finishes cleanly while the Main agent waits at an approval dialog
- **THEN** no text is typed into the Main agent, no notification is shown, and the attention marker is set

#### Scenario: Stall without a Main agent
- **WHEN** the Board that started `m1-board-view` was opened from a shell pane and its agent stalls for 10 minutes
- **THEN** no notification is shown and the attention marker of `m1-board-view` is set

#### Scenario: Handoff clears an older marker
- **WHEN** `m1-board-view` escalated earlier, its agent then finished all tasks, and the Main agent takes the Handoff prompt
- **THEN** the attention marker of `m1-board-view` is cleared

### Requirement: Attention marker
The plugin SHALL keep an attention marker per Project and Change in its state directory while the Change waits for the user, with its reason: Escalation, Stall or Handoff. Escalation and Stall SHALL set it, and a Handoff that no Main agent took SHALL set it (see "Main agent falls back to the attention marker"). The watcher SHALL clear it when the Change's agent starts working again after a settle; a Handoff the Main agent took, a Start and a resume from the Board SHALL clear it too. Readers SHALL show a marker only while it still holds, so that a marker left by a watcher that went away does not stay:
- an Escalation or Stall marker while herdr reports the Change's agent in the Project or one of its checkouts and its status is not `working`;
- a Handoff marker while the Change is open in the Project.

When herdr cannot be asked for its agents, Escalation and Stall markers SHALL not be shown. Losing the state directory SHALL only lose the markers.

#### Scenario: Worker escalates
- **WHEN** the agent of `m1-board-view` escalates and then ends its turn
- **THEN** `m1-board-view` waits for the user

#### Scenario: Worker continues
- **WHEN** the Main agent tells the escalated agent of `m1-board-view` to continue and it starts working
- **THEN** the marker of `m1-board-view` is cleared and it no longer waits

#### Scenario: Watcher gone
- **WHEN** `m1-board-view` has an Escalation marker, its watcher has ended, and the user then makes its agent work in its tab
- **THEN** `m1-board-view` does not wait while its agent works, although the marker file is still there

#### Scenario: Agent tab closed
- **WHEN** `m1-board-view` has a Stall marker and the user closes its agent's tab
- **THEN** `m1-board-view` no longer waits

#### Scenario: Handoff without a Main agent
- **WHEN** `m1-board-view` was handed off with no Main agent and is still open
- **THEN** `m1-board-view` waits until it is archived in the Project, started or resumed again

#### Scenario: New Start
- **WHEN** a Change with a marker is started or resumed from the Board
- **THEN** its marker is cleared

### Requirement: A prompt to the Main agent waits for an empty input line
Before kanban submits a prompt to a Main agent (Handoff, Stall, Escalation, and the wave prompts of the waves spec), it SHALL check whether the user has typed into that agent's input line:
- For a `claude` agent it SHALL read the pane's visible screen and find the input box: the lines between the last two lines made only of `─`, the first of them starting with `❯`. The box SHALL count as empty when, after `❯`, it holds only spaces or the dimmed placeholder Claude Code shows in an empty box.
- When the box is empty, kanban SHALL submit the prompt at once, whether the pane is focused or not.
- When the box holds text, kanban SHALL check again every 2 seconds and submit the prompt once the box is empty.
- When the box cannot be found, the screen cannot be read, or the agent is of another kind, kanban SHALL instead wait while herdr reports the pane as focused, with the same 2-second checks, and submit once it is not focused.
- When it has waited for 10 minutes, kanban SHALL not type into the pane. The prompt SHALL count as not taken, so the fallback for a missing Main agent applies.

The checks SHALL never send keys to the pane. A prompt into the Change's own pane (Start, Verify, Archive) SHALL not wait.

#### Scenario: User sits in the Main pane without typing
- **WHEN** a Change finishes while the Main pane is focused, its Claude agent is working, and its input box is empty
- **THEN** the Handoff prompt is submitted at once

#### Scenario: User is typing
- **WHEN** a Change finishes while the Main pane's input box holds `/opsx:propose wenn`
- **THEN** nothing is typed into the pane; once the user submits or clears the input and the box is empty, the Handoff prompt is submitted within about 2 seconds

#### Scenario: Input left for 10 minutes
- **WHEN** the Main pane's input box holds text for 10 minutes after a Change finished
- **THEN** nothing is typed into the pane, the Change's attention marker is set as for a Handoff no Main agent took, and the input stays as the user left it

#### Scenario: Other agent kind
- **WHEN** the Main agent is a `codex` agent and its pane is focused when a Stall is due
- **THEN** the Stall prompt is submitted once the pane is no longer focused, or the attention marker is set after 10 minutes

### Requirement: Subcommands queue a waiting prompt
`kanban escalate`, `kanban wave escalate` and `kanban wave finish` SHALL not wait for an empty input line themselves. When their prompt to the Main agent cannot be submitted at once, they SHALL hand its delivery to a detached process, which waits and falls back as above, and SHALL print `Queued for the Main agent. End your turn.` in place of what they print when the Main agent received it. Everything else they record (the attention marker, a finished wave) SHALL be recorded before they return, as without waiting.

#### Scenario: Escalation while the user types
- **WHEN** the agent of `m1-board-view` runs `kanban escalate m1-board-view needs a tag` while the Main pane's input box holds text
- **THEN** the command returns at once, prints `Queued for the Main agent. End your turn.`, the attention marker of `m1-board-view` is set, and the Main agent receives the Escalation prompt once its input box is empty

