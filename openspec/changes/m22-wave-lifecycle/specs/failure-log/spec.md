## MODIFIED Requirements

### Requirement: Failures are recorded
Every failure that makes herdr show a `spec-kanban: <step> failed` notification SHALL also append one record to the failure log. This covers `start` (a Start from the Board and a wave member's start), `run` (Verify and Archive), `resume` and `wave` (a wave start). A record SHALL hold the time, the Project, the Change, the step and the full error text, including the pane's last lines when the error carries them. For a wave the Change SHALL be the wave's Changes, separated by spaces. The log SHALL be one file `failures.log` in the user's cache directory (`spec-kanban` below the operating system's user cache directory), so that a plain shell or an agent pane can read it. It SHALL keep the newest 100 records over all Projects and drop older ones. A failure the Board shows in its failure box SHALL be recorded too, with the same fields. Notices shown only in the Board's footer SHALL not be recorded.

#### Scenario: Verify fails after the Board closed
- **WHEN** Verify on `s001-plugin-bundles-hooks` fails because the shell did not reach its prompt
- **THEN** herdr shows `spec-kanban: run failed`, and the log gains a record with the Project, `s001-plugin-bundles-hooks`, step `run`, the time and the full error with the pane's last lines

#### Scenario: Wave start fails
- **WHEN** a wave of `c1-greet` and `c2-farewell` fails to launch its coordinator
- **THEN** herdr shows `spec-kanban: wave failed`, and the log gains a record with step `wave`, Change `c1-greet c2-farewell` and the error

#### Scenario: Log is full
- **WHEN** the log holds 100 records and another failure is recorded
- **THEN** the log holds the newest 100 records and the oldest one is gone

#### Scenario: Failure before the Board closes
- **WHEN** Start fails while the Board is still open and shows the error in its failure box
- **THEN** the log gains a record with step `start`, the Change and the error

#### Scenario: Footer notice
- **WHEN** the user presses `v` on a Card outside Review and the footer says it is not in Review
- **THEN** no record is written
