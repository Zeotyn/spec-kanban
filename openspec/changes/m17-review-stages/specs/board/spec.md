## ADDED Requirements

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
