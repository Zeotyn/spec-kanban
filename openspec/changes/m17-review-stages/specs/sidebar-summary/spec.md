## ADDED Requirements

### Requirement: Stage of the Most recently modified Change
The token `kanban_stage` SHALL show the stage of the Change that `kanban_change` shows, in the Card's short form (see "Stage line on the Card"): `✓●○○ review 2`, `■ stopped in review 2` or `✓ ready to merge`. The plugin SHALL look the stage up in the workspace's Project and in the other checkouts of its git repository, so that a worktree workspace shows the stage the Board's Project recorded. When that Change has no stage that holds, the token SHALL be cleared. It SHALL be refreshed with the other tokens.

#### Scenario: Worktree workspace in review
- **WHEN** a workspace works in the worktree of `m17-review-stages` and the Board's Project recorded `review` with round 2 for it while its agent runs
- **THEN** `kanban_stage` of that workspace is `✓●○○ review 2`

#### Scenario: No stage
- **WHEN** the Most recently modified Change has no recorded stage
- **THEN** `kanban_stage` is cleared

## MODIFIED Requirements

### Requirement: Sidebar config snippet
The repository SHALL provide a herdr config snippet with Space rows that show `$kanban_change`, `$kanban_stage` and `$kanban` on their own lines, make `$kanban_change` bold when the Change's Progress bar is full, and widen the sidebar so the 28-character values fit. The README SHALL explain copying the snippet and replacing herdr-openspec's `$openspec` rows.

#### Scenario: Snippet applied
- **WHEN** the user copies the snippet into `~/.config/herdr/config.toml` and reloads the config
- **THEN** each workspace inside a Project shows the summary lines under its name, the stage line only while its Change has a stage, and the first one turns bold once all tasks of the Change are completed
