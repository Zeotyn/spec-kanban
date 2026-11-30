## Context

A Change's Phase comes from its files on every load (ADR 0003). The loop an agent runs inside its session (implement, review, fix, review …) leaves no trace in the files, so only the agent knows where it is. The plugin already has a channel from the agent back to the plugin: the Escalation sentence in the start prompt makes the agent run `kanban escalate`, which resolves the Board's Project through the Main pane record and writes an attention marker into the plugin's state directory (`cache.WriteMark`). Readers (Board, sidebar) show a marker only while it still holds, judged against herdr's agents.

See proposal.md for why.

## Goals / Non-Goals

**Goals:**
- Show on the Card and in the sidebar which stage a Change is in, which round, and what is still to come.
- Keep the Phase derived from the files.

**Non-Goals:**
- No new columns, no stages beyond the three, no stage in the detail view.

## Decisions

### D1: The agent reports, the plugin records
A subcommand `kanban stage <change> implement|review|fix`, announced in the prompt like the Escalation sentence. It resolves the Project the way `escalate` does (shared helper), so a worktree agent records under the Board's Project. The round is computed when recording (`review` after `fix` → +1, first `review` → 1), so the agent only names the stage.
Alternative: derive the stage from commits or task sections. That lost because it is a guess, and rounds do not show in files.

### D2: A stage record next to the attention marker
`cache.WriteStage(user, proj, change, name)` / `ReadStages(user, proj)` in the user state directory, one small JSON file per Change (`{"stage":"review","round":2}`) under `stages/<hash(project)>/`, written atomically like markers. It is separate from the marker: a Change can be in `review` and wait for the user at the same time. The Card cache is not touched, so its version stays.

### D3: Holding is judged by the reader
Like the attention marker: readers combine the record with herdr's agents (`start.Running`). Agent present → current; absent → stopped; `handoff` holds while the Change is open. Nothing has to clean up after an agent that went away, and a Start removes the record (D4).

### D4: Who writes what
- `kanban stage` writes `implement`, `review`, `fix`.
- The Handoff path in `cmd/kanban` (where the Handoff marker or prompt is set) writes `handoff`, keeping the round.
- `startOne` and the wave member start remove the record before launching; resume leaves it.

### D5: One rendering, two widths
`board` gets a pure function `stageLine(stage, round, state, width) string` that returns the full line when it fits and the short form otherwise; the sidebar uses the short form from the same function, so Card and sidebar cannot drift. The stage line is an extra Card line below the Progress bar, so Card height grows by one only for Cards with a stage.

## Risks / Trade-offs

- [An agent does not report] → No stage line, as today. The sentence is short and placed before the Escalation sentence; if agents ignore it in practice, the instructions in `config.json` can repeat it.
- [An agent reports out of order, e.g. `fix` before any `review`] → Recorded as is (`fix` without a round shows as `fix`); the line still says where it is.
- [The agent settles with all tasks checked while in `fix` or `review`] → The watcher hands it off as before and records `handoff`; the stage line follows the Handoff, which this change does not alter.
- [Cards of different height in one column] → Accepted: only Cards with a stage get the extra line. While any Card shows one, a column holds as many Cards as fit at the taller height, and a click finds its Card by adding up the heights above it.
- [Empty `$kanban_stage` row in herdr] → If herdr shows a cleared token as an empty row, the snippet places the row so an empty one costs one blank line; checked in the smoke test.
