## Context

`c` calls `board.Config.Path` (creates `config.json` as `{}`), opens it with `editor.Open` (a `tea.ExecProcess` wrapper), and on `configEditedMsg` calls `board.Config.Reload`, which re-reads the settings and returns hidden Phases, the wave and a warning. After m20-project-config, `internal/config` decodes a file into a raw struct of pointers, layers a Project raw over the global raw per key, and builds the effective `Config`. The Board is one Bubble Tea model with modes (details, filter, `start>` line, Card menu) drawn with the terminal palette (ADR 0004, board spec "Terminal palette only").

## Goals / Non-Goals

**Goals:**
- Every setting visible with its value, origin and help; no invalid value can be entered.
- Edit Global and Project levels in one place; save on close.

**Non-Goals:**
- No new settings, no mouse support in the form beyond what Bubble Tea gives for free, no new dependency.

## Decisions

### D1: The form edits raw levels, not the built Config
The form holds two raw values (global, Project) as loaded, plus a dirty flag per level. A row's value is the Project raw's when set, else the global raw's, else the default, and that also gives its origin. Editing writes into the raw of the current level. `⌫` sets the pointer to nil. Saving encodes the raw with `omitempty` pointers, so only set keys are written (kanban-config "Writing a config file"). Validation runs by building the layered raw after each edit; an edit that would fail (e.g. last Phase hidden) is refused before it lands.
Alternative: edit a `Config` and diff against defaults. Rejected: cannot tell "set to default" from "unset", the same reason as m20 D1.

### D2: Settings as a table of descriptors
`config` exports one descriptor per setting: key, label, help text, kind (bool, choice, phases, number, text) and, for choices, a function returning the options (`agent`: "automatic" + `Kinds`; `source`: automatic/openspec/speckit; `base`: "current branch" + `git branch --format=%(refname:short)` from `cmd/kanban`). The form iterates the table; adding a setting later means one descriptor. "automatic" and "current branch" mean "unset" on that level.

### D3: The form is a Board mode
A new mode in `internal/board` like the details view: own `Update` for keys, own `View` filling the popup. It needs three callbacks in `board.Config`: `Levels() (global, project Level, warning string)`, `Save(global, project *Level) error` (nil = unchanged), and `Branches() []string`. `Path` becomes `Paths() (global, project string, err error)` for `E`. `Reload` stays and runs after a save.

### D4: Text fields through the editor
`⏎` on a text row writes the value to a temp file (`os.CreateTemp`, `.md` suffix so editors wrap text) and opens it with `editor.Open`; the message carries the row. On return the file is read, trailing `\r?\n` trimmed, the temp file removed. A `prompt` without `{change}` sets a notice and keeps the old value.

### D5: Save and backup
`config.Save(dir, project string, level Raw)`: encode, validate by re-decoding, back up a broken existing file to `<file>.bak`, write atomically (temp + rename in the same directory, as `internal/cache` does), remove an empty Project file. Errors show in the form's notice line and keep the form open.

### D6: Docs
README: the `c` row says "settings form", the Settings section starts with the form and keeps the key table for reference; CHANGELOG under Unreleased.

## Risks / Trade-offs

- [A long `instructions` value in a narrow popup] → The row shows it cut with `…`; `⏎` shows the whole text in the editor.
- [Branch list is long in big repositories] → `←`/`→` steps through it; the current branch and the configured value come first. A type-to-filter is a possible follow-up.
- [Someone edits the file by hand while the form is open] → The form saves its own view over it; acceptable for a single-user tool. `E` reloads from disk.
- [Board grows] → The form lives in its own file (`form.go`) with its own tests, so `board.go` only gains the mode switch.
