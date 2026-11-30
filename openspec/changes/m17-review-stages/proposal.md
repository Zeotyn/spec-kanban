## Why

Agents implement a Change in a loop: implement, review, fix, review again, until a review finds nothing and the Handoff follows. The Board does not show where a Change is in that loop. The Phase comes from `tasks.md` only, so a Change whose tasks are all checked sits in Review while its agent is still fixing review findings, and a Card in progress says nothing about whether its agent is coding or reviewing. With several agents at once the user cannot tell which Change is close to a Handoff and what is still missing.

## What Changes

- **Stages:** a Change worked on by an agent is in one of the stages `implement`, `review` or `fix`, and in `handoff` once the plugin has handed it off. Each `review` after a `fix` starts a new round.
- **`kanban stage <change> implement|review|fix`:** the agent reports its stage. The plugin records it per Project and Change in its state directory, next to the attention marker.
- **Prompt:** Starts from the Board and wave members get one more sentence telling the agent to report each stage with that command.
- **Card:** an open Card with a stage shows a stage line with the four stages in order, marking each as done, current or to come, the current stage's name and its round, for example `implement ✓ › review 2 ● › fix › handoff`, or `✓●○○ review 2` when the full line does not fit. When the agent went away before a Handoff, the line says `stopped in review 2`.
- **Sidebar:** a new token `kanban_stage` shows the stage of the workspace's Most recently modified Change in the short form; the config snippet gets a row for it.
- Columns, Phases and the Progress bar are unchanged: the Phase still comes from the files only (ADR 0003).

Non-goals: no new columns; no stages beyond `implement`, `review` and `fix`; no names of reviewers or models; no stage for agents that do not report one; no stage in the detail view.

## Capabilities

### New Capabilities

- `review-stages`: the stage record, the `stage` subcommand, the prompt sentence, when the plugin sets `handoff`, and when a recorded stage holds.

### Modified Capabilities

- `board`: new requirement for the stage line on the Card.
- `sidebar-summary`: new token `kanban_stage`; the config snippet gets its row.

## Impact

- **Code:** `cmd/kanban` (subcommand `stage`, prompt sentence, Handoff sets `handoff`, Start clears the stage), `internal/cache` (stage record), `internal/start` (sentence), `internal/board` (stage line), the sidebar refresh (token `kanban_stage`), the config snippet.
- **Docs:** README (stages, snippet), CHANGELOG.
- No new dependencies; the Card cache format is unchanged.
