## ADDED Requirements

### Requirement: Failure box
When a Start, resume, Verify, Archive or wave start that the Board runs fails before the Board closes, the Board SHALL show a framed box centered over the Board. The box SHALL be titled `<step> failed` (`start`, `resume`, `verify`, `archive` or `wave`), SHALL show the full error wrapped to the box's width, and SHALL end with `any key closes`. It SHALL use the same frame and placement as the wave box. While the box is open, the next key or click SHALL only close it, and `ctrl+c` SHALL close the Board. The Board SHALL record the failure in the failure log (see the failure-log spec) when it shows the box. The notices the Board gives before it runs anything SHALL stay in the footer, for example a Draft or Archived Card, `<name> is not in Review`, `<Source> has no verify`, a busy agent, `only Ready cards join a wave` or `waves need worktree on`.

#### Scenario: Worktree cannot be created
- **WHEN** the user presses `s` on Ready Card `m1-board-view` and git cannot create its worktree because the path exists
- **THEN** the Board stays open and shows a box `start failed` with git's error and `any key closes`, and the failure log gains a record with step `start`

#### Scenario: Close the box
- **WHEN** the failure box is open and the user presses `j`
- **THEN** the box closes, the selection does not move, and the key footer returns

#### Scenario: Busy agent stays in the footer
- **WHEN** Review Card `m1-board-view` has an agent whose status is `working` and the user presses `v`
- **THEN** no box opens and the footer says `m1-board-view is working: wait until it is idle`

## MODIFIED Requirements

### Requirement: Start a Change from the Board
`s` on the selected Card SHALL Start its Change when the Card is in Ready or In Progress. On a Review Card, `s` SHALL focus the Change's agent when it is running, otherwise resume the Change's recorded session when it is reopenable (see "Resume a recorded session"); with a recorded session of a kind that cannot be reopened it SHALL not Start and SHALL show the notice `resume not supported for <kind>`; without a recorded session it SHALL not Start and SHALL show a notice saying all tasks are done. While Start or resume runs, the footer SHALL say which Change is starting and the Board SHALL ignore every key except `ctrl+c`. Once a running agent's tab is focused, or the agent tab exists and the agent's launch is handed to the background, the Board SHALL close without waiting for the agent to become ready; the background launch SHALL focus the agent tab only after the Board handed it over, so the user ends up in the agent tab. When Start or resume fails before the Board closes, the Board SHALL stay open and show the error in the failure box (see "Failure box"); when it fails after the Board closed, herdr SHALL show the error as a notification. On a Draft or Archived Card, `s` SHALL not Start and SHALL show a notice saying why. In a column without Cards, `s` SHALL do nothing. The detail view SHALL not react to `s` outside an open Card menu (see "Card menu").

#### Scenario: Start a Ready Card
- **WHEN** Card `m1-board-view` is selected in Ready and the user presses `s`
- **THEN** the footer says `m1-board-view` is starting, a worktree workspace labelled `m1-board-view` is opened and the Board closes before Claude is ready; its tab is then focused, Claude starts in it and receives `/opsx:apply m1-board-view` followed by the escalation sentence (see "Start opens an agent session for a Change")

#### Scenario: Start a Change whose agent is running
- **WHEN** Card `m1-board-view` in In Progress has a Running agent and the user presses `s`
- **THEN** no new tab is created, the existing agent's tab is focused, and the Board closes

#### Scenario: Start fails before the Board closes
- **WHEN** the user presses `s` on a Ready Card and herdr cannot create the tab
- **THEN** the Board stays open and the failure box `start failed` shows the error

#### Scenario: Start fails after the Board closed
- **WHEN** the user presses `s` on a Ready Card and Claude does not become ready
- **THEN** herdr shows a notification `spec-kanban: start failed` naming the tab and saying the prompt was not sent

#### Scenario: Draft Card
- **WHEN** a Draft Card is selected and the user presses `s`
- **THEN** nothing is started and the footer says the Change must be planned first

#### Scenario: Review Card
- **WHEN** Review Card `m1-board-view` without a Running agent is selected, its `claude` session was recorded, its worktree is not open in herdr, and the user presses `s`
- **THEN** the footer says `m1-board-view` is starting, the Board closes, and the Change's worktree opens as a workspace whose focused tab resumes that session without a prompt

#### Scenario: Review Card without a recorded session
- **WHEN** a Review Card without a Running agent and without a recorded session is selected and the user presses `s`
- **THEN** nothing is started and the footer says all its tasks are done

#### Scenario: Review Card of an agent kind without resume
- **WHEN** Review Card `m1-board-view` without a Running agent has a recorded `pi` session and the user presses `s`
- **THEN** nothing is started and the footer says `resume not supported for pi`

#### Scenario: Review Card with a Running agent
- **WHEN** Review Card `m1-board-view` has a Running agent and the user presses `s`
- **THEN** no new tab is created, the existing agent's tab is focused, and the Board closes

#### Scenario: Archived Card
- **WHEN** an Archived Card is selected and the user presses `s`
- **THEN** nothing is started and the footer says archived Changes cannot be started

#### Scenario: Keys while starting
- **WHEN** a Start is running and the user presses `q`, `j` or `s`
- **THEN** the Board does not change and the Start continues

### Requirement: Verify and archive from the Board
`v` on the selected Card SHALL Verify its Change and `a` SHALL Archive it (see "Verify and Archive run the Source's command"), when the Card is in Review, its Source names that command, and no agent of the Change is busy. Otherwise the key SHALL start nothing and show a notice:
- on a Card outside Review: `<name> is not in Review`;
- when the Source names no such command: `<Source> has no verify` or `<Source> has no archive`;
- when the Change's agent is busy: `<name> is <status>: wait until it is idle`, where `<status>` is herdr's agent status, for example `working`.

While the command is handed over, the footer SHALL say which Change it is verifying or archiving and the Board SHALL ignore keys and mouse events as it does while starting; once handed over, the Board SHALL close. A failure before the Board closes SHALL show in the failure box (see "Failure box"), except the notices above, which stay in the footer; a failure after it SHALL show as a herdr notification, as for Start. In a column without Cards, `v` and `a` SHALL do nothing. The detail view SHALL not react to `v` and `a` outside an open Card menu. The key help SHALL list `v` and `a` under Board; the footer SHALL stay unchanged.

#### Scenario: Verify a Review Card
- **WHEN** Review Card `m1-board-view` has no agent and the user presses `v`
- **THEN** the footer says `m1-board-view` is verifying, the Board closes, and a new agent in the Change's checkout receives `/opsx:verify m1-board-view`

#### Scenario: Archive through an idle agent
- **WHEN** Review Card `m1-board-view` has an idle agent and the user presses `a`
- **THEN** no tab is created, that agent receives `/opsx:archive m1-board-view`, its tab is focused and the Board closes

#### Scenario: Busy agent
- **WHEN** Review Card `m1-board-view` has an agent whose status is `working` and the user presses `v`
- **THEN** nothing is sent and the footer says `m1-board-view is working: wait until it is idle`

#### Scenario: Outside Review
- **WHEN** an In Progress Card `m1-board-view` is selected and the user presses `a`
- **THEN** nothing is sent and the footer says `m1-board-view is not in Review`

#### Scenario: Spec Kit Feature
- **WHEN** Review Card `003-search` of a Spec Kit Project is selected and the user presses `v`
- **THEN** nothing is sent and the footer says `Spec Kit has no verify`

### Requirement: Start a wave from the Board
With 2 or more Cards marked, `s` SHALL not Start the selected Card. Instead the Board SHALL show the wave box, a framed box centered over the Board titled `start wave of <n>?`. The box SHALL list the marked Changes, one per line, then `from <base>` with the base the wave branch starts from (as the agent-start spec determines it), and end with `y start · any other key cancels`. When the base cannot be determined, the `from` line SHALL be left out. `y` SHALL start a wave of the marked Changes (see the waves spec): the box SHALL say `starting wave…` in place of its last line, the Board SHALL ignore keys and mouse events as it does while starting, and the Board SHALL close once the wave's worktree exists and the coordinator's launch is handed to the background. Any other key or a click SHALL close the box, cancel the question and keep the marks. The checks of a wave start (each Change open and in Ready, its plan committed and on the base) and the creation of its worktree SHALL run before the Board closes. With 0 or 1 Cards marked, `s` SHALL behave as without marks, on the selected Card. When `worktree` is off, `s` with 2 or more marks SHALL start nothing and show the notice `waves need worktree on`. In a Spec Kit Project it SHALL start nothing and show the notice `waves need OpenSpec`. A failure before the Board closes SHALL show in the failure box `wave failed` (see "Failure box") and keep the marks; a failure after it SHALL show as a herdr notification `spec-kanban: wave failed`.

#### Scenario: Start a wave
- **WHEN** Cards `f5-bar`, `m12-escalation` and `c4-foo` are marked and the user presses `s`, then `y`
- **THEN** a box over the Board lists `f5-bar`, `m12-escalation` and `c4-foo`, `from main` and `y start · any other key cancels`, then says `starting wave…`, a wave of the three Changes is started and the Board closes

#### Scenario: Cancel the question
- **WHEN** the wave box asks `start wave of 3?` and the user presses `n`
- **THEN** the box closes, no wave is started, the three Cards stay marked and the key footer returns

#### Scenario: One mark
- **WHEN** only Card `f5-bar` is marked and Card `c4-foo` is selected, and the user presses `s`
- **THEN** `c4-foo` is started as without marks and no wave is started

#### Scenario: Worktrees off
- **WHEN** `config.json` is `{"worktree": false}`, two Cards are marked and the user presses `s`
- **THEN** nothing is started and the footer says `waves need worktree on`

#### Scenario: A member left Ready
- **WHEN** Cards `f5-bar` and `c4-foo` are marked, another Board started `c4-foo`, and the user presses `s`, then `y`
- **THEN** no wave and no worktree is created, the Board stays open, the failure box `wave failed` says `c4-foo is not in Ready`, and both Cards stay marked

### Requirement: Unseen failure on opening
When the Board opens and the failure log holds a failure of the Board's Project that is newer than the Board's previous opening for that Project, the footer SHALL show the newest such failure once as a notice, in place of the key footer until the next key: `<step> failed <change> <age> ago: <first line of the error>`, cut to the footer's width like every notice. The age SHALL be rounded down to seconds, minutes, hours or days (`40s`, `4m`, `2h`, `3d`). Opening the Board SHALL record the opening time for the Project in the user's cache directory. A failure shown once, in this notice or in the failure box, or older than the previous opening, SHALL not be shown again. When the Board opens with a config warning, the config warning SHALL be shown instead and the opening SHALL not be recorded, so the failure shows at the next opening. The first opening of a Project with no recorded opening SHALL show the newest failure of the last 24 hours. When the log or the opening record cannot be read or written, the Board SHALL open without the notice and without an error.

#### Scenario: Verify failed while the Board was closed
- **WHEN** Verify on `s001-plugin-bundles-hooks` failed 4 minutes ago with `shell did not reach its prompt in tab s001-plugin-bundles-hooks`, and the user opens the Board of that Project
- **THEN** the footer shows `run failed s001-plugin-bundles-hooks 4m ago: shell did not reach its prompt in tab s001-plugin-bundles-hooks` until the next key

#### Scenario: Shown only once
- **WHEN** the user closes the Board after that notice and opens it again without a new failure
- **THEN** the footer shows the key footer

#### Scenario: Config warning first
- **WHEN** the Board opens with an invalid `config.json` and an unseen failure
- **THEN** the footer shows the config warning, and the next opening with a valid config shows the failure

#### Scenario: Another Project's failure
- **WHEN** the only unseen failure belongs to another Project
- **THEN** the footer shows the key footer

#### Scenario: Failure already shown in the box
- **WHEN** a wave start failed in the open Board, the user closed the failure box and then the Board, and opens the Board again
- **THEN** the footer shows the key footer
