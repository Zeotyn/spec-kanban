# review-stages Specification

## Purpose
TBD - created by archiving change m17-review-stages. Update Purpose after archive.
## Requirements
### Requirement: Stage record
The plugin SHALL keep at most one stage per Project and Change in its state directory, with its name and round. The names SHALL be `implement`, `review`, `fix` and `handoff`, in this order. The round SHALL be 1 for the first `review` and grow by 1 with each `review` recorded after a `fix` or, for a resumed agent, after `handoff`; `fix` SHALL keep the round of the review before it, and `implement` SHALL have no round. Losing the state directory SHALL only lose the stages.

#### Scenario: Review loop
- **WHEN** the agent of `m17-review-stages` reports `implement`, `review`, `fix` and `review` in this order
- **THEN** the recorded stage is `review` with round 2

#### Scenario: Fix keeps the round
- **WHEN** the recorded stage is `review` with round 2 and the agent reports `fix`
- **THEN** the recorded stage is `fix` with round 2

#### Scenario: Review twice in a row
- **WHEN** the recorded stage is `review` with round 1 and the agent reports `review` again
- **THEN** the recorded stage stays `review` with round 1

### Requirement: Report a stage
`kanban stage <change> <stage>` SHALL record `implement`, `review` or `fix` for an open Change of the Project at or above the working directory, as `escalate` resolves it: in the Project whose Main pane record holds the Change among the checkouts of its git repository, else in the checkout itself. It SHALL print nothing on success, send no prompt and leave the attention marker alone. A missing argument, another stage name (including `handoff`) or a Change that is not open SHALL fail with a message on stderr and record nothing.

#### Scenario: Agent in a worktree
- **WHEN** the agent of `m17-review-stages` started from the Board of `<project>` runs `kanban stage m17-review-stages review` in its worktree
- **THEN** the stage `review` with round 1 is recorded for `<project>` and `m17-review-stages`

#### Scenario: Unknown stage
- **WHEN** an agent runs `kanban stage m17-review-stages test`
- **THEN** the command fails naming the stages `implement`, `review` and `fix`, and the recorded stage is unchanged

#### Scenario: Handoff is not reported
- **WHEN** an agent runs `kanban stage m17-review-stages handoff`
- **THEN** the command fails and the recorded stage is unchanged

### Requirement: The prompt asks for stages
The prompt of a Start from the Board and of a wave member SHALL contain, before the Escalation sentence, one sentence telling the agent to run `<plugin binary> stage <change> implement` when it starts implementing, `… review` before each review round and `… fix` before fixing what a review found. `kanban start` outside the Board SHALL not add it.

#### Scenario: Start from the Board
- **WHEN** the user presses `s` on Ready Card `m17-review-stages`
- **THEN** the agent's prompt holds the stage sentence naming `m17-review-stages`, followed by the Escalation sentence

### Requirement: Handoff and Start set the stage
A Handoff of a finished Change SHALL record `handoff`, keeping the round. A Start from the Board, `S` included, and a wave member's start SHALL remove the Change's stage; a resume SHALL keep it.

#### Scenario: Handoff after two rounds
- **WHEN** the recorded stage of `m17-review-stages` is `review` with round 2 and the Handoff follows
- **THEN** the recorded stage is `handoff` with round 2

#### Scenario: Start again
- **WHEN** a Change with the recorded stage `fix` is started from the Board
- **THEN** it has no stage until its agent reports one

### Requirement: When a stage holds
Readers SHALL show a recorded stage only while the Change is open in the Project. `implement`, `review` and `fix` SHALL count as current while herdr reports the Change's agent in the Project or one of its checkouts, and as stopped otherwise. `handoff` SHALL hold without an agent. When herdr cannot be asked for its agents, a recorded stage SHALL be shown as current.

#### Scenario: Agent tab closed
- **WHEN** the recorded stage of `m17-review-stages` is `review` with round 2 and the user closes its agent's tab
- **THEN** `m17-review-stages` is stopped in `review` round 2

#### Scenario: Archived
- **WHEN** a Change with the stage `handoff` is archived in the Project
- **THEN** no stage is shown for it

