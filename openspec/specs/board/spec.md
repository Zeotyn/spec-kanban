# board Specification

## Purpose

Defines the Board: how a Project's Changes are laid out in Phase columns, what each Card shows, how the user moves around with vim-style keys, and how loading, small terminals and errors look.
## Requirements
### Requirement: Phase columns with a summary header
The Board SHALL show five columns in the order Draft, Ready, In Progress, Review, Archived, each titled with its Phase name and Card count, except the Phases the config hides. A hidden Phase's column SHALL not be drawn, and navigation SHALL treat it as a column without Cards; `1`–`5` keep their Phase numbers. A header SHALL show the Project name and the overall Progress of all open Changes as completed/total tasks with a percentage, including Changes in hidden Phases. An empty column SHALL say so.

#### Scenario: Board of a Project
- **WHEN** the Board opens for Project `magentic` with 9 open Changes holding 120 of 287 tasks completed
- **THEN** the header shows `magentic` and `120/287 42%`, and the five columns show their Phase names with Card counts that add up to all Changes

#### Scenario: Empty Phase
- **WHEN** no Change is in Review
- **THEN** the Review column shows its title with count 0 and a short "nothing here" note

#### Scenario: Archived hidden
- **WHEN** the config hides Archived and the Project has archived Changes
- **THEN** the Board shows the four columns Draft, Ready, In Progress and Review using the full width, and `5` does nothing

#### Scenario: Hidden Phase with open Changes
- **WHEN** the config hides Draft, and Draft Changes have tasks
- **THEN** no Draft column is shown, `h` from Ready does not move focus, and the header's Progress still counts the Draft Changes' tasks

### Requirement: Card content
Each Card SHALL show the Change name, shortened in the middle with `…` when it does not fit. A Change whose name starts with `m<N>-` SHALL show a milestone badge `M<N>`. Open Cards SHALL show a Progress bar with completed/total tasks, or "no tasks", and the age of the last modification (`5m`, `3h`, `2d`, `4w`). Open Cards with a creation date SHALL show it before the age as `MM-DD · <age>`, or `YYYY-MM-DD · <age>` when it is not in the current year. Draft and Ready Cards SHALL show the planning artifacts as `P S D T`, marking each as done, skipped, or missing. Archived Cards SHALL show their archive date instead of Progress and age.

#### Scenario: Card in progress
- **WHEN** Change `m1-board-view` has 5 of 11 tasks completed, was created on 17 November of the current year and was modified 3 hours ago
- **THEN** its Card shows `m1-board-view`, the badge `M1`, a Progress bar with `5/11`, and `11-17 · 3h`

#### Scenario: Created in another year
- **WHEN** an open Change was created on 2025-11-17 and modified 4 weeks ago, and the current year is 2026
- **THEN** its Card shows `2025-11-17 · 4w`

#### Scenario: No creation date
- **WHEN** an open Change has no creation date and was modified 2 days ago
- **THEN** its Card shows `2d` only

#### Scenario: Draft Card
- **WHEN** Change `add-dark-mode` has only a proposal and no tasks
- **THEN** its Card shows "no tasks" and `P` as done while `S D T` are marked missing, and no milestone badge

#### Scenario: Long name in a narrow column
- **WHEN** a Change name is longer than the column is wide
- **THEN** the name is shortened in the middle with `…`, keeping its start and end

### Requirement: Vim-style navigation
Exactly one Card SHALL be selected when the focused column has Cards. Only columns with Cards SHALL receive focus. The keys SHALL act as follows: `h`/`l` focus the previous/next column that has Cards, `j`/`k` select the next/previous Card, `gg`/`G` select the first/last Card, `ctrl-d`/`ctrl-u` move the selection half a column height down/up, `1`–`5` focus that column if it has Cards and do nothing otherwise. When the focused column has no Cards after a load, focus SHALL move to the first column with Cards to its right, otherwise to the first one to its left, otherwise to Draft. Each column SHALL remember its own selected Card when focus leaves and returns. Moves past the first or last column or Card SHALL stop there.

#### Scenario: Move between columns
- **WHEN** Ready and In Progress both have Cards, the third Card of Ready is selected, and the user presses `l` and then `h`
- **THEN** In Progress is focused with its previously selected Card, and then Ready is focused again with its third Card selected

#### Scenario: Jump to the end
- **WHEN** a column has 12 Cards and the user presses `G` and then `gg`
- **THEN** the twelfth and then the first Card is selected

#### Scenario: Jump to a column
- **WHEN** Archived has Cards and the user presses `5`
- **THEN** the Archived column is focused

#### Scenario: Empty columns are skipped
- **WHEN** Draft is focused, Ready is empty and In Progress has Cards, and the user presses `l`
- **THEN** In Progress is focused

#### Scenario: Jump to an empty column
- **WHEN** Review is empty and the user presses `4`
- **THEN** focus stays where it was

#### Scenario: Focused column empties on reload
- **WHEN** the only Card in Review is archived and the user presses `r` while Review is focused
- **THEN** focus moves to Archived

#### Scenario: Nothing to show
- **WHEN** the Project has no Changes at all
- **THEN** Draft is focused, every column says it is empty, and no Card is selected

### Requirement: The selected Card stays visible
When a column has more Cards than fit its height, the column SHALL scroll so the selected Card is fully visible, and SHALL show that more Cards exist above or below.

#### Scenario: Scrolling down
- **WHEN** a column has room for 6 Cards, holds 10, and the user presses `j` until the eighth Card is selected
- **THEN** the eighth Card is visible and the column indicates Cards above it

### Requirement: Single column on narrow terminals
When the Board is too narrow for five readable columns, it SHALL show only the focused column, with an indicator of its position and name (for example `◀ 2/5 Ready ▶`); `h`/`l` and `1`–`5` SHALL switch the shown column.

#### Scenario: Narrow popup
- **WHEN** the Board is 60 cells wide
- **THEN** only the focused column is shown with its position indicator, and `l` shows the next column

### Requirement: Loading and reload
When a valid cached snapshot of the Project's Changes exists, the Board SHALL show it as soon as it opens, mark the header as refreshing, and replace it with the freshly read Changes when they arrive. Without a valid snapshot, the Board SHALL show a loading notice until the Project's Changes are read, then the columns. `r` SHALL read them again and keep the selected Card selected by Change name, as long as it still exists in the same column; this also applies when the fresh Changes replace a cached snapshot.

#### Scenario: Reload after a task was completed
- **WHEN** Card `m1-board-view` is selected in In Progress, one of its tasks gets completed, and the user presses `r`
- **THEN** the Board shows the new Progress and `m1-board-view` is still selected

#### Scenario: Open with a cached snapshot
- **WHEN** the Board was opened for Project `magentic` before and is opened again
- **THEN** the columns from the last load show immediately with "refreshing…" in the header, and the header loses that marker once the fresh Changes are shown

#### Scenario: Selection survives the swap
- **WHEN** the cached Board is showing, the user selects `m1-board-view`, and then the fresh Changes arrive with `m1-board-view` in the same column
- **THEN** `m1-board-view` is still selected

#### Scenario: First open of a Project
- **WHEN** the Board opens for a Project without a valid cache
- **THEN** it shows the loading notice until the Changes are read

### Requirement: Errors replace the columns
When the Changes cannot be read, the Board SHALL show the error message in place of the columns with a hint that `r` retries; closing SHALL keep working.

#### Scenario: openspec missing
- **WHEN** the openspec CLI is not installed and the Board opens
- **THEN** the Board shows that the openspec CLI was not found and that `r` retries, and `q` closes it

### Requirement: Open a Card's details
`Enter` on the selected Card SHALL open the detail view of its Change. In a column without Cards, `Enter` SHALL do nothing.

#### Scenario: Enter on a Card
- **WHEN** Card `m1-board-view` is selected and the user presses `Enter`
- **THEN** the detail view of `m1-board-view` is shown

#### Scenario: Enter without a Card
- **WHEN** the Board has no Changes and the user presses `Enter`
- **THEN** the Board stays as it is

### Requirement: Edit tasks from the Board
`e` on the selected Card SHALL open the Change's `tasks.md` in the user's editor (`$EDITOR`, `vi` when unset), suspend the Board while the editor runs, and reload the Changes afterwards, keeping the selection by name. Without `tasks.md`, or for an archived Change, `e` SHALL show a short notice instead.

#### Scenario: Tick a task from the Board
- **WHEN** Card `m1-board-view` (5/11) is selected, the user presses `e`, ticks one task and quits the editor
- **THEN** the Board shows `m1-board-view` with `6/11` and it is still selected

#### Scenario: No tasks yet
- **WHEN** a Draft Card without `tasks.md` is selected and the user presses `e`
- **THEN** no editor opens and the Board says the Change has no tasks to edit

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

### Requirement: Running agent badge
An open Card SHALL show a Running agent badge when herdr reports an agent named after the Change whose working directory lies in the Project or in another checkout of the Project's git repository. The badge SHALL use a terminal colour, not change the Card's Phase or column, and not appear on Archived Cards. A Card that shows the attention marker SHALL show it in the badge's place instead of the badge (see "Attention marker on the Card"). Looking up Running agents SHALL not delay showing the Board: the Cards SHALL appear without badges and gain them when herdr answers. `r` SHALL look them up again. When herdr cannot be asked, the Board SHALL show no badges and no error.

#### Scenario: Agent working on a Change
- **WHEN** herdr reports an agent named `m1-board-view` working in the Project and the Board opens
- **THEN** Card `m1-board-view` shows the Running agent badge and stays in its Phase column

#### Scenario: Agent working in a worktree
- **WHEN** herdr reports an agent named `m1-board-view` working in a linked worktree of the Project's repository
- **THEN** Card `m1-board-view` shows the Running agent badge

#### Scenario: Same name in another Project
- **WHEN** herdr reports an agent named `m1-board-view` whose working directory is another Project
- **THEN** Card `m1-board-view` shows no badge

#### Scenario: Cached Board opens at once
- **WHEN** the Board opens with a cached snapshot and herdr answers later
- **THEN** the cached Cards show immediately and the badges appear once herdr has answered

#### Scenario: herdr unavailable
- **WHEN** the agent lookup fails
- **THEN** the Board shows its Cards without badges and no error

### Requirement: Filter Cards by name
`/` SHALL open a filter prompt in place of the footer. Every typed character SHALL update the filter at once; `Backspace` SHALL delete the last character and close the prompt when it is empty; `Enter` SHALL close the prompt and keep the filter; `Esc` SHALL close the prompt and clear the filter; `ctrl+c` SHALL close the Board. While the prompt is open, all other keys SHALL be typed into the filter. A Change SHALL match when its name contains the filter, ignoring case; a filter of the form `m<N>` (in either case) SHALL instead match exactly the Changes with milestone badge `M<N>`. While a filter is active, every column SHALL show only matching Cards, its count SHALL be the number of matching Cards, the header SHALL show the filter, and the header's overall Progress SHALL stay that of all open Changes. Navigation SHALL treat columns without matching Cards as empty, and the selection SHALL be kept by Change name when the filter changes, as after a reload. The filter SHALL stay active across reloads and while the detail view is open. With no prompt open, `Esc` SHALL clear an active filter; with no filter active it SHALL clear the marks when Cards are marked (see "Mark Cards for a wave"); otherwise it SHALL close the Board.

#### Scenario: Filter by part of a name
- **WHEN** the Project has Changes `m1-board-view`, `m2-change-detail` and `f1-instant-board-open`, and the user types `/board`
- **THEN** only `m1-board-view` and `f1-instant-board-open` are shown, each column's count counts only them, and the header shows the filter `board`

#### Scenario: Case is ignored
- **WHEN** the user types `/BOARD`
- **THEN** the same Cards as for `board` are shown

#### Scenario: Milestone filter
- **WHEN** the Project has Changes `m1-board-view`, `m10-cleanup` and `fix-m1-typo`, and the user types `/m1`
- **THEN** only `m1-board-view` is shown

#### Scenario: Keep the filter
- **WHEN** the user types `/m4`, presses `Enter` and then `j`
- **THEN** the prompt is closed, the filter `m4` stays, and `j` selects the next matching Card

#### Scenario: Clear the filter
- **WHEN** a filter is active and the user presses `Esc`
- **THEN** all Cards are shown again, the header no longer shows a filter, and the Board stays open

#### Scenario: Esc without a filter
- **WHEN** no filter is active and the user presses `Esc`
- **THEN** the Board closes

#### Scenario: Focused column has no match
- **WHEN** Draft is focused and the user types a filter that matches only Cards in In Progress
- **THEN** focus moves to In Progress with one of its matching Cards selected

#### Scenario: Nothing matches
- **WHEN** the filter matches no Change
- **THEN** every column says it is empty, no Card is selected, and the header shows the filter

#### Scenario: Filter survives a reload
- **WHEN** the filter `m4` is active and the user presses `r`
- **THEN** the reloaded Board still shows only Changes matching `m4`

#### Scenario: Esc clears the filter, then the marks, then closes
- **WHEN** the filter `m4` is active, Cards `m4-a` and `m4-b` are marked, and the user presses `Esc` three times
- **THEN** the first `Esc` clears the filter and keeps the marks, the second clears the marks, and the third closes the Board

### Requirement: Jump between matches
While a filter is active, `n` SHALL select the next matching Card in reading order (down the focused column, then from the top of the next column with matching Cards) and `N` the previous one; past the last match `n` SHALL wrap to the first, and before the first `N` SHALL wrap to the last. Without an active filter, `n` and `N` SHALL do nothing.

#### Scenario: Next match in the next column
- **WHEN** the filter matches the last Card in Ready and two Cards in Review, the Ready Card is selected, and the user presses `n`
- **THEN** Review is focused with its first matching Card selected

#### Scenario: Wrap around
- **WHEN** the last matching Card on the Board is selected and the user presses `n`
- **THEN** the first matching Card of the leftmost column with matches is selected

#### Scenario: Previous match
- **WHEN** the first matching Card of In Progress is selected, Ready has matches, and the user presses `N`
- **THEN** Ready is focused with its last matching Card selected

#### Scenario: No filter
- **WHEN** no filter is active and the user presses `n`
- **THEN** the Board stays as it is

### Requirement: Key help
`?` on the Board or in the detail view SHALL show the key help in place of the view: every key with what it does, grouped under Board, Filter prompt and Details. The help SHALL start with a line naming the plugin and its version as `spec-kanban <version>`, where the version is the one `kanban --version` prints, and saying that any key closes the help. Group titles SHALL be bold in the accent colour (ANSI blue, `4`), keys in the default style and their descriptions faint. When the popup is large enough for the whole help with a border around it, the help SHALL be framed by a rounded border in the dim colour (ANSI bright black, `8`); otherwise it SHALL be shown without the border, cut to the popup as before. The next key SHALL close the help and return to the view it was opened from, without any other effect; `ctrl+c` SHALL close the Board. In the filter prompt `?` SHALL be typed into the filter, and while Start runs it SHALL be ignored like every other key. The footers of the Board and the detail view SHALL mention `?`.

#### Scenario: Help on the Board
- **WHEN** the Board is open and the user presses `?`
- **THEN** the key help is shown with the groups Board, Filter prompt and Details

#### Scenario: Version in the help
- **WHEN** `kanban --version` prints `0.3.0` and the user presses `?` on the Board
- **THEN** the help starts with `spec-kanban 0.3.0` and says that any key closes it

#### Scenario: Styled and framed help
- **WHEN** the user presses `?` in a 120 by 40 popup in a colour terminal
- **THEN** the help is framed by a dim rounded border, `Board`, `Filter prompt` and `Details` are bold and blue, keys such as `gg/G` are in the default style and descriptions such as `first/last card` faint

#### Scenario: Help in a low popup
- **WHEN** the popup is too low for the framed help and the user presses `?`
- **THEN** the help is shown without the border, cut to the popup height

#### Scenario: Closing the help does nothing else
- **WHEN** the key help is shown over the Board and the user presses `q`
- **THEN** the help closes, the Board stays open, and the selection is unchanged

#### Scenario: Help from the detail view
- **WHEN** the detail view of `m1-board-view` is open and the user presses `?` and then `j`
- **THEN** the key help is shown, and after `j` the detail view of `m1-board-view` is shown again at the same scroll position

#### Scenario: Question mark in the filter
- **WHEN** the filter prompt is open and the user types `?`
- **THEN** no help is shown and the filter contains `?`

### Requirement: Terminal palette only
The Board SHALL style text only with the 16 ANSI terminal colours (`0`–`15`), bold and faint, so the terminal's theme decides the actual colours; it SHALL emit no 256-colour or true-colour sequences. Without colour support the same layout SHALL be shown without styling.

#### Scenario: Colour terminal
- **WHEN** the Board is shown in a terminal with 256 colours
- **THEN** every colour in the output is one of the 16 ANSI colours

#### Scenario: No colour support
- **WHEN** the Board is shown in a terminal without colours
- **THEN** it shows the same columns, borders and Cards without any colour or emphasis

### Requirement: Bordered Cards
Each Card SHALL be drawn as a box with a rounded border in the dim colour (ANSI bright black, `8`) around its three content lines, with no blank line between Cards. The selected Card SHALL instead have a thick border in the accent colour (ANSI blue, `4`); no `▌` marker SHALL be shown. When the Board is fewer than 13 rows high, too low for one bordered Card, Cards SHALL be drawn without borders, separated by a blank line, and the selected Card SHALL be marked with `▌` before each of its lines. The single-column mode on narrow terminals SHALL keep the borders.

#### Scenario: Board with bordered Cards
- **WHEN** the Board is 120 by 30 cells and Ready holds two Cards
- **THEN** each Ready Card is a rounded box of five lines directly below the other, and the column shows four Cards before it scrolls

#### Scenario: Selected Card
- **WHEN** Card `m1-board-view` is selected
- **THEN** its box has a thick border in the accent colour and the other Cards keep their dim rounded border

#### Scenario: Low popup
- **WHEN** the Board is 12 rows high
- **THEN** Cards have no borders, are separated by a blank line, and the selected Card is marked with `▌`

#### Scenario: Narrow popup keeps borders
- **WHEN** the Board is 60 cells wide and 30 rows high
- **THEN** the single shown column draws its Cards with borders

### Requirement: Phase colours
Each column's title and the rule below it SHALL be coloured by the column's Phase: Draft and Archived in ANSI bright black (`8`), Ready in blue (`4`), In Progress in yellow (`3`), Review in green (`2`). The position indicator of the single-column mode SHALL use the colour of the shown Phase. The filled part of a Card's Progress bar SHALL use the colour of the Card's Phase and the empty part SHALL be faint. The header's overall Progress SHALL keep the default colour.

#### Scenario: Coloured column titles
- **WHEN** the Board shows all five columns in a colour terminal
- **THEN** the titles and rules of Draft and Archived are bright black, Ready blue, In Progress yellow and Review green

#### Scenario: Progress bar of an In Progress Card
- **WHEN** Card `m1-board-view` in In Progress has 5 of 11 tasks completed
- **THEN** the filled cells of its bar are yellow and the empty cells faint

### Requirement: Typographic emphasis
On every Card the Change name SHALL be bold, the milestone badge SHALL be in the accent colour for milestones (ANSI magenta, `5`), and the line with planning marks, age or archive date SHALL be faint. The Running agent badge SHALL stay green (`2`). In the Board's key footer each key SHALL be shown in the default style and its description faint. Notices, the filter prompt and the starting message in the footer SHALL keep the default style.

#### Scenario: Card text
- **WHEN** Card `m1-board-view` (Ready, planned, modified 40 minutes ago) is shown in a colour terminal
- **THEN** `m1-board-view` is bold, `M1` magenta, and `P S D T  40m` faint

#### Scenario: Footer
- **WHEN** the Board shows its key footer in a colour terminal
- **THEN** keys such as `h/l` and `q` are in the default style and descriptions such as `column` and `close` are faint

### Requirement: Mouse on the Board
The Board SHALL turn on mouse reporting. A left click on a Card SHALL focus its column and select it; a left click on the Card that is already selected SHALL open its details, like `Enter`. A left click elsewhere on the Board SHALL change nothing, except on a footer action (see "Clickable footer"). Turning the mouse wheel down or up over a column SHALL focus that column, when it has Cards, and select the next or previous Card, like `j`/`k`, scrolling the column so the selected Card stays visible. In single-column mode a click on `◀` or `▶` SHALL show the previous or next column that has Cards, like `h`/`l`, and the wheel SHALL act on the shown column. Clicks SHALL act on the press of the button. While the filter prompt is open or a Start runs, the Board SHALL ignore mouse events. Every key SHALL keep working as before.

#### Scenario: Select a Card with a click
- **WHEN** the second Card in Ready is selected and the user clicks the first Card in In Progress
- **THEN** In Progress is focused with its first Card selected, and Ready still remembers its second Card

#### Scenario: Open details with a second click
- **WHEN** Card `m1-board-view` is selected and the user clicks it
- **THEN** the detail view of `m1-board-view` is shown

#### Scenario: Click on empty space
- **WHEN** the user clicks the header line or below the last Card of a column
- **THEN** the focus and the selection stay as they are

#### Scenario: Wheel over a column
- **WHEN** Ready is focused, In Progress has room for 6 Cards and holds 10, its first Card is selected, and the user turns the wheel down 7 steps over In Progress
- **THEN** In Progress is focused, its eighth Card is selected and visible, and the column indicates Cards above it

#### Scenario: Wheel over an empty column
- **WHEN** Review has no Cards and the user turns the wheel over it
- **THEN** the focus and the selection stay as they are

#### Scenario: Arrows in single-column mode
- **WHEN** the Board shows only Ready as `◀ 2/5 Ready 3 ▶`, In Progress has Cards, and the user clicks `▶`
- **THEN** the Board shows In Progress

#### Scenario: Mouse while starting
- **WHEN** a Start is running and the user clicks a Card or turns the wheel
- **THEN** the Board does not change and the Start continues

### Requirement: Card menu
A right click on a Card SHALL select it and open the Card menu at the pointer, shifted so it stays fully inside the popup. The Card menu SHALL hold, each entry with its key:
- `▶ Start  s` on a Ready or In Progress Card, `↻ Resume  s` on a Review Card, and `▶ Start  s` in the faint style on a Draft or Archived Card;
- below it `✓ Verify  v` and `⇥ Archive  a` when the Card's Source names that command, in the default style on a Review Card and faint otherwise; a busy agent shows as the key's notice on click, not as a faint entry. A Source without the command shows no entry for it.

A left click on an entry, or its key while the menu is open, SHALL close the menu and do what that key does on the Card, including its notices. A left click outside the entries, `Esc` or any other key SHALL close the menu without any other effect; a right click on another Card SHALL open the menu for that Card instead; a right click outside a Card SHALL close the menu. In the detail view a right click anywhere SHALL open the Card menu for the shown Card. The Card menu SHALL use only the terminal palette, like the rest of the Board.

#### Scenario: Start from the menu
- **WHEN** the user right-clicks Ready Card `m1-board-view` and clicks `▶ Start`
- **THEN** the footer says `m1-board-view` is starting and the Start runs as with `s`

#### Scenario: Resume from the menu
- **WHEN** the user right-clicks Review Card `m1-board-view` whose `claude` session was recorded
- **THEN** the menu shows `↻ Resume  s`, and a click on it resumes the session as with `s`

#### Scenario: Faint entry on a Draft Card
- **WHEN** the user right-clicks a Draft Card and clicks the faint `▶ Start`
- **THEN** the menu closes, nothing is started and the footer says the Change must be planned first

#### Scenario: Verify and Archive entries
- **WHEN** the user right-clicks Review Card `m1-board-view` of an OpenSpec Project, without an agent
- **THEN** the menu shows `↻ Resume  s`, `✓ Verify  v` and `⇥ Archive  a`, and a click on `✓ Verify` verifies the Change as with `v`

#### Scenario: Faint Verify outside Review
- **WHEN** the user right-clicks In Progress Card `m1-board-view` of an OpenSpec Project
- **THEN** `✓ Verify  v` and `⇥ Archive  a` are faint, and a click on one shows the notice of its key

#### Scenario: Spec Kit menu
- **WHEN** the user right-clicks a Review Card of a Spec Kit Project
- **THEN** the menu shows only `↻ Resume  s`

#### Scenario: Close the menu
- **WHEN** the Card menu is open and the user presses `j`
- **THEN** the menu closes and the selection is unchanged

#### Scenario: Menu at the edge
- **WHEN** the user right-clicks a Card in Archived next to the right edge of the popup
- **THEN** the whole menu is drawn inside the popup, to the left of the pointer

#### Scenario: Menu in the details
- **WHEN** the detail view of In Progress Card `m1-board-view` is open and the user right-clicks the document and presses `s`
- **THEN** `m1-board-view` starts as with `s` on the Board

### Requirement: Clickable footer
In the Board footer a left click on the action `⏎ details`, `e edit tasks`, `s start`, `/ filter`, `r reload`, `? help` or `q close` SHALL act like its key, both in the full and in the short footer. Navigation keys in the footer SHALL not react to clicks. While the footer shows a notice, the prompt or the starting Change, clicks on it SHALL do nothing.

#### Scenario: Close with a click
- **WHEN** the user clicks `q close` in the Board footer
- **THEN** the Board closes

#### Scenario: Open the filter with a click
- **WHEN** the user clicks `/ filter` in the Board footer
- **THEN** the filter prompt opens as with `/`

### Requirement: Close the help with a click
While the key help is shown, a click anywhere SHALL close it and return to the view it was opened from, without any other effect, like a key.

#### Scenario: Click on the help
- **WHEN** the key help is shown over the Board and the user clicks where a Card is drawn underneath
- **THEN** the help closes and the selection is unchanged

### Requirement: Attention marker on the Card
An open Card SHALL show `⚑` in ANSI red (`1`) followed by a space before its name while its Change waits for the user (see "Attention marker"). It SHALL take the place of the Running agent badge, so a Card shows at most one of `⚑` and `●`, and the name and milestone badge keep the same width as with the Running agent badge. Archived Cards SHALL show no `⚑`. The Board SHALL look the markers up together with the Running agents: the Cards SHALL appear without `⚑` and gain it when herdr answers, and `r` SHALL look them up again. When herdr cannot be asked, only Handoff markers SHALL be shown, and no error.

#### Scenario: Escalated Change
- **WHEN** the agent of In Progress Change `m1-board-view` escalated and is idle, and the Board opens
- **THEN** Card `m1-board-view` shows a red `⚑` before its name and no `●`, and stays in In Progress

#### Scenario: Agent works again
- **WHEN** Card `m1-board-view` shows `⚑`, its agent starts working, and the user presses `r`
- **THEN** the Card shows the green `●` instead of `⚑`

#### Scenario: Handoff without a Main agent
- **WHEN** `m1-board-view` was handed off without a Main agent, its pane is closed, and the Board opens
- **THEN** Review Card `m1-board-view` shows `⚑`

#### Scenario: Long name
- **WHEN** Card `m1-board-view` shows `⚑` in a narrow column
- **THEN** its name is shortened exactly as it would be next to `●`

#### Scenario: herdr unavailable
- **WHEN** the agent lookup fails and `m1-board-view` has an Escalation marker
- **THEN** Card `m1-board-view` shows no `⚑` and the Board shows no error

### Requirement: Mark Cards for a wave
`space` on the selected Card SHALL mark it for a wave, or unmark it when it is marked. Only Ready Cards SHALL be markable. On any other Card, `space` SHALL mark nothing and show the notice `only Ready cards join a wave`. Marking a Card while `wave.size` Cards are marked SHALL mark nothing and show the notice `a wave holds at most <size> changes`. A marked Card SHALL show `✓` before its name, in the place where a Running agent badge would be. Marks SHALL be kept by Change name across filtering and reloads. A marked Card that leaves Ready on a reload SHALL lose its mark. Marks SHALL be dropped when the Board closes. While Cards are marked, the footer SHALL show `<n> marked · s wave · esc clear` in place of the key footer. `space` in a column without Cards and in the detail view SHALL do nothing. The key help SHALL list `space` under Board.

#### Scenario: Mark two Cards
- **WHEN** Ready Cards `f5-bar` and `c4-foo` are selected one after the other and the user presses `space` on each
- **THEN** both Cards show `✓` before their names and the footer says `2 marked · s wave · esc clear`

#### Scenario: Unmark a Card
- **WHEN** Card `f5-bar` is marked and the user presses `space` on it
- **THEN** `f5-bar` no longer shows `✓`

#### Scenario: Card outside Ready
- **WHEN** the selected Card is in In Progress and the user presses `space`
- **THEN** nothing is marked and the footer says `only Ready cards join a wave`

#### Scenario: Marks survive the filter
- **WHEN** the user filters `/m12`, marks `m12-escalation`, filters `/c4`, marks `c4-foo` and clears the filter
- **THEN** both `m12-escalation` and `c4-foo` are marked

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

### Requirement: Wave badge
An open Card whose Change is a member of an active wave (see the waves spec) SHALL show the badge `≋<N>`, where N is the wave's number, before the milestone badge or, without one, at the end of the name line. The badge SHALL be in the dim colour (ANSI bright black, `8`) and SHALL not change the Card's Phase or column. A Change that was dropped from its wave, or whose wave is finished, SHALL show no wave badge.

#### Scenario: Member of wave 2
- **WHEN** Change `m12-escalation` is a member of active wave 2
- **THEN** its Card shows `≋2` before the badge `M12`

#### Scenario: Dropped member
- **WHEN** `c4-foo` was dropped from wave 2
- **THEN** its Card shows no wave badge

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

### Requirement: Draft reason in the footer
While the selected Card is a Draft Card and the footer shows the key footer, the footer SHALL start with the reason the Change is in Draft, followed by ` · ` and the key footer:
- `draft: <artifacts> missing` when planning artifacts are neither done nor skipped, naming them in the order proposal, specs, design, tasks and separated by `, `;
- `draft: no tasks` when every planning artifact is done or skipped and the Change has no task;
- `draft: planning unknown` when the Source reported no planning state.

The key footer SHALL use its short form when the full form does not fit next to the reason, and the whole footer SHALL be cut to the Board's width. Clicks on the footer actions SHALL keep acting like their keys. When Cards are marked, the filter prompt is open, the wave question is asked, a notice is shown or a Change is starting, the footer SHALL show that as before, without the reason. On any other Card, in a column without Cards, and in the detail view the footer SHALL be unchanged.

#### Scenario: Design missing
- **WHEN** the selected Card is `m14-spike-agent-messaging` in Draft, with proposal and tasks done, specs skipped and design missing
- **THEN** the footer starts with `draft: design missing · ` followed by the key footer

#### Scenario: Several artifacts missing
- **WHEN** the selected Draft Card has only a proposal
- **THEN** the footer starts with `draft: specs, design, tasks missing`

#### Scenario: Planned but no task
- **WHEN** the selected Draft Card has every planning artifact done and a `tasks.md` without a checkbox
- **THEN** the footer starts with `draft: no tasks`

#### Scenario: Ready Card selected
- **WHEN** the user moves the selection from a Draft Card to a Ready Card
- **THEN** the footer shows the key footer without a reason

#### Scenario: Marks win
- **WHEN** two Ready Cards are marked and the selection moves to a Draft Card
- **THEN** the footer says `2 marked · s wave · esc clear` without a reason

#### Scenario: Click after the reason
- **WHEN** the footer shows `draft: design missing · ` before the key footer and the user clicks `q close`
- **THEN** the Board closes

### Requirement: Sort the Cards by name or date
`o` on the Board SHALL switch the order of the Cards in Draft, Ready, In Progress and Review through `default`, `name` and `date`, then back to `default`. `default` SHALL be the order the change-phases spec defines. `name` SHALL order Cards by name in natural order, where runs of digits compare as numbers. `date` SHALL order Cards by creation date, newest first, with Cards without a creation date last. Ties SHALL be ordered by name. Archived SHALL keep its archive-date order in every sort. While the sort is not `default`, the footer SHALL show `sort: name` or `sort: date` before the keys. The selection SHALL stay on the same Card when it is still shown, and the sort SHALL apply together with the filter. The sort SHALL be `default` each time the Board opens. In the filter prompt `o` SHALL be typed into the filter. The key help SHALL list `o`.

#### Scenario: Sort by name
- **WHEN** Ready holds `m9-mouse`, `f2-fix` and `c10-docs` and the user presses `o`
- **THEN** Ready shows `c10-docs`, `f2-fix`, `m9-mouse`, and the footer shows `sort: name`

#### Scenario: Sort by date
- **WHEN** In Progress holds `a-one` created 2026-11-10, `b-two` created 2026-11-17 and `c-three` without a creation date, and the user presses `o` twice
- **THEN** In Progress shows `b-two`, `a-one`, `c-three`, and the footer shows `sort: date`

#### Scenario: Back to default
- **WHEN** the sort is `date` and the user presses `o`
- **THEN** the columns show the default order and the footer shows no sort

#### Scenario: Selection follows its Card
- **WHEN** `m9-mouse` is selected in Ready and the user presses `o`
- **THEN** `m9-mouse` is still selected at its new position

#### Scenario: New opening
- **WHEN** the user closes the Board with the sort `name` and opens it again
- **THEN** the sort is `default`

### Requirement: Start with adjusted instructions
`S` on a Card that `s` would start (Ready or In Progress, without a running agent) SHALL replace the footer with an input line `start> ` pre-filled with the configured `instructions`, or with the whole configured `prompt` (its `{change}` replaced by the Change name) when one is set. The user SHALL be able to edit the line as in the filter prompt. `enter` SHALL start the Change as `s` does, with the edited text in place of the configured one: after the Source's command, separated by one space, when no `prompt` is set, or as the whole text when a `prompt` is set; a blank line SHALL mean the Source's command alone. The Escalation sentence SHALL be appended as for `s`. Nothing SHALL be saved, and the next `s` SHALL send the configured text again. `esc` SHALL close the line without starting. On a Card with a running agent, `S` SHALL focus it as `s` does. On a Card `s` cannot start, and while 2 or more Cards are marked for a wave, `S` SHALL show a short notice (`S starts one change: clear the marks first` with marks) and open no line. The Card menu SHALL offer "start with…" on the Cards where `S` works, doing the same. The key help SHALL list `S`.

#### Scenario: Different instructions for one start
- **WHEN** the config sets `instructions` to `with TDD`, the user presses `S` on Ready Card `m16-adjust-start-and-config`, changes the line to `with TDD, no new dependencies` and presses `enter`
- **THEN** the agent gets `/opsx:apply m16-adjust-start-and-config with TDD, no new dependencies` followed by the Escalation sentence, and `config.json` is unchanged

#### Scenario: Next start uses the config again
- **WHEN** the user started a Change with `S` and adjusted instructions, and later presses `s` on another Ready Card
- **THEN** that agent gets the configured `instructions`

#### Scenario: Empty line
- **WHEN** no `prompt` is set, the user presses `S`, clears the line and presses `enter`
- **THEN** the agent gets `/opsx:apply <change>` and the Escalation sentence

#### Scenario: Blank line with a prompt
- **WHEN** the config sets `prompt`, the user presses `S`, replaces the line with spaces and presses `enter`
- **THEN** the agent gets `/opsx:apply <change>` and the Escalation sentence

#### Scenario: Prompt configured
- **WHEN** the config sets `prompt` to `/opsx:apply {change} quickly` and the user presses `S` on `m1-board-view`
- **THEN** the line holds `/opsx:apply m1-board-view quickly`, and `enter` sends the edited line as the whole prompt

#### Scenario: Cancel
- **WHEN** the line is open and the user presses `esc`
- **THEN** the line closes, nothing starts and the Board is as before

#### Scenario: Marks for a wave
- **WHEN** 2 Ready Cards are marked and the user presses `S`
- **THEN** no line opens and the footer says `S starts one change: clear the marks first`

### Requirement: Edit the config from the Board
`c` on the Board SHALL open the settings form (see "Settings form") over the Board. When the form closes with changes, the Board SHALL read the config again: hidden Phases, the wave size and every later Start, Verify and Archive SHALL use the new settings (except `source` and the `base` Spec Kit reads merged Features against, which apply when the Board opens next), all marks SHALL be cleared when they exceed a lowered wave size, and a config that is broken SHALL show the config warning in the footer until the next key and mean the fallback settings, as at opening. When the config directory cannot be determined, `c` SHALL show a short notice and open no form. The selection and the filter SHALL stay. The key help SHALL list `c`.

#### Scenario: Change instructions for good
- **WHEN** the user presses `c`, selects the instructions row, presses `⏎`, writes `with TDD` in the editor, quits it and presses `esc`
- **THEN** the Board is shown again, and the next `s` sends `/opsx:apply <change> with TDD`

#### Scenario: Hide a Phase
- **WHEN** the user presses `c`, marks Archived in the hide row and presses `esc`
- **THEN** the Board no longer shows the Archived column

#### Scenario: No config yet
- **WHEN** no `config.json` exists and the user presses `c`
- **THEN** the form opens with every setting at its default and marked as default, and no file is created until a change is saved

#### Scenario: Broken config
- **WHEN** the user presses `E` in the form, leaves invalid JSON in the editor and quits it
- **THEN** the form shows the config warning naming the file and the problem and the default values for that level, and after `esc` the Board's footer shows the warning

#### Scenario: Lowered wave size
- **WHEN** 3 Ready Cards are marked, the user presses `c`, lowers the wave size to 2 and presses `esc`
- **THEN** no Card is marked anymore

### Requirement: Stage line on the Card
An open Card whose Change has a stage that holds (see the review-stages spec) SHALL show one more line with the four stages `implement`, `review`, `fix` and `handoff` in order: the stages before the current one marked done (`✓`), the current one marked `●` with its round after the name when it has one, and the stages after it unmarked. When that line does not fit the Card, it SHALL show the short form instead: one symbol per stage (`✓` done, `●` current, `○` to come) followed by the current stage's name and round. A stopped stage SHALL be shown as `■ stopped in <stage> <round>`. At `handoff` the line SHALL read `✓ ready to merge`. Cards without a stage SHALL look as before, and the stage SHALL not change the Card's Phase or column. The key help SHALL explain the symbols.

#### Scenario: Second review round
- **WHEN** Change `m17-review-stages` in In Progress has the current stage `review` with round 2 and its Card is wide enough
- **THEN** the Card shows `implement ✓ › review 2 ● › fix › handoff`

#### Scenario: Narrow Card
- **WHEN** the same Card is too narrow for that line
- **THEN** it shows `✓●○○ review 2`

#### Scenario: All tasks checked while fixing
- **WHEN** all tasks of `m17-review-stages` are checked and its agent reported `fix` in round 1
- **THEN** the Card stays in Review and shows `fix 1` as the current stage, so it is not yet ready to merge

#### Scenario: Handed off
- **WHEN** the stage of `m17-review-stages` is `handoff`
- **THEN** its Card shows `✓ ready to merge`

#### Scenario: Agent went away
- **WHEN** the agent of `m17-review-stages` is gone and its recorded stage is `fix` with round 1
- **THEN** its Card shows `■ stopped in fix 1`

### Requirement: Settings form
The settings form SHALL list one row per setting, `agent`, `worktree`, `base`, `commit`, `source`, `hide`, `wave.size`, `instructions` and `prompt`, each with a short label, its value, and where the value comes from: `project`, `global` or `default`. It SHALL show the level being edited, Global or Project, and `tab` SHALL switch between them; the Project level SHALL name the Project. `j`/`k` (and the arrow keys) SHALL select a row. Below the rows the form SHALL show a help text for the selected row, saying what the setting does and which values it takes, and a key line. The controls SHALL be:
- on/off (`worktree`, `commit`): `space` toggles;
- choice (`agent`: automatic and herdr's agent kinds; `source`: automatic, `openspec`, `speckit`; `base`: current branch and the Project's local branches): `←`/`→` (and `h`/`l`) step through the choices;
- Phases (`hide`): `←`/`→` move between the five Phases and `space` toggles one; the last shown Phase SHALL not be hidden, and the form SHALL say so;
- number (`wave.size`): `←`/`→` lower or raise it, never below 2;
- text (`instructions`, `prompt`): `⏎` SHALL suspend the form and open the field's value alone in the user's editor (`$EDITOR`, `vi` when unset) in a temporary file; when the editor exits, the text without trailing line breaks SHALL become the value, and an empty text SHALL unset it. A `prompt` without `{change}` SHALL be refused with a notice and the old value kept.
When `prompt` is set in the effective settings, the `instructions` row SHALL be dimmed and say `ignored because prompt is set`. On the Project level, `⌫` SHALL remove the Project's value of the selected row, so the row shows the inherited value again. `esc` SHALL close the form and save each level that was changed (see the kanban-config spec); `u` SHALL discard all changes of both levels and keep the form open; `E` SHALL open the current level's file in the user's editor as is, read it again when the editor exits, and discard unsaved changes of that level first. A file that is broken SHALL open with a warning naming it and the problem, and with that level empty. The key help of the Board SHALL list `c` as opening the settings.

#### Scenario: See all settings
- **WHEN** the global `config.json` is `{"commit": true}`, there is no Project config, and the user presses `c`
- **THEN** the form lists all nine settings, `commit` shows on with `global`, `worktree` shows on with `default`, and the help text describes the selected row

#### Scenario: Override for this Project
- **WHEN** the user presses `c`, `tab` to the Project level, selects `base`, steps to `develop` and presses `esc`
- **THEN** the Project config holds `"base": "develop"`, the global `config.json` is unchanged, and the next Start in this Project uses `develop`

#### Scenario: Inherit again
- **WHEN** the Project config sets `base` to `develop`, the user selects `base` on the Project level, presses `⌫` and `esc`
- **THEN** the Project config no longer has `base`, and the row shows the global or default value

#### Scenario: Prompt without the Change
- **WHEN** the user edits `prompt` to `go on` and quits the editor
- **THEN** the form says the prompt needs `{change}` and keeps the old value

#### Scenario: Instructions ignored
- **WHEN** `prompt` is set
- **THEN** the `instructions` row is dimmed and says `ignored because prompt is set`

#### Scenario: Discard
- **WHEN** the user toggles `commit`, presses `u`, then `esc`
- **THEN** no file is written and the Board does not reload

#### Scenario: Last shown Phase
- **WHEN** four Phases are hidden and the user tries to hide the fifth
- **THEN** it stays shown and the form says at least one Phase must stay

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

