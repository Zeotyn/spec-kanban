# kanban-config Specification

## Purpose
Defines the user settings of spec-kanban: where the config file lives, which settings it holds with their defaults, and how a missing or invalid config is handled.
## Requirements
### Requirement: Config file location
The plugin SHALL read its settings from `config.json` in herdr's config directory for the plugin, as given to plugin commands in `HERDR_PLUGIN_CONFIG_DIR`. When that variable is not set, as for `kanban start` run from a shell, the plugin SHALL use the directory that `herdr plugin config-dir spec-kanban` prints. A missing file, or a config directory that cannot be determined, SHALL mean all defaults without a warning.

#### Scenario: Board opened through herdr
- **WHEN** `HERDR_PLUGIN_CONFIG_DIR` is `~/.config/herdr/plugins/config/spec-kanban` and that directory contains `config.json`
- **THEN** the Board uses the settings from that file

#### Scenario: Start from a shell
- **WHEN** the user runs `kanban start m1-board-view` in a shell without `HERDR_PLUGIN_CONFIG_DIR`, and `config.json` exists in the directory `herdr plugin config-dir spec-kanban` prints
- **THEN** Start uses the settings from that file

#### Scenario: No config file
- **WHEN** the config directory has no `config.json`
- **THEN** all settings have their defaults and no warning is shown

### Requirement: Settings and defaults
The config file SHALL be a JSON object with these optional keys:
- `agent`: a string, the agent kind Start launches, overriding the kind detected from the invoking pane. It SHALL be one of the kinds herdr's `agent start --kind` accepts (`claude`, `codex`, `gemini`, `opencode`, …), matched exactly. Default: unset.
- `prompt`: a string, the complete text Start sends to the agent, in which every `{change}` is replaced by the Change name. It SHALL contain `{change}` at least once. It applies to every Project, whatever its Source. Default: unset, meaning the Source's command followed by `instructions` (see below).
- `instructions`: a string, extra text Start appends to the Source's command, separated by one space and passed verbatim (no `{change}` replacement). The Source's command is `/opsx:apply <change>` for OpenSpec and Spec Kit's implement command for Spec Kit. One text applies to every Source. An empty string counts as unset. It is ignored when `prompt` is set. Default: unset, so Start sends the Source's command alone.
- `hide`: a list of Phase names (`Draft`, `Ready`, `In Progress`, `Review`, `Archived`, ignoring case) whose columns the Board does not show. It SHALL leave at least one Phase shown. Default: empty.
- `worktree`: a boolean, whether Start runs the agent in the Change's git checkout rather than in the Project. Default: `true`.
- `base`: a non-empty string, the git ref a new worktree's branch starts from, overriding the detected base. Default: unset.
- `commit`: a boolean, whether Start commits a Change's uncommitted planning files on the base before it creates the Change's worktree (see the agent-start spec). Default: `false`.
- `source`: `openspec` or `speckit`, the Source that reads a Project recognised by both. Default: unset, meaning OpenSpec.
- `wave`: an object with the optional key `size`, the maximum number of Changes in a wave (see the waves spec), an integer of at least 2. Default: `{"size": 5}`; a `wave` without `size` has size 5.

A key that is left out SHALL have its default.

When both `prompt` and `instructions` are set, the settings SHALL be kept, `prompt` SHALL be used and `instructions` ignored, and the Board and `kanban start` SHALL show a warning that `instructions` is ignored because `prompt` is set, in the same places as the config warning.

#### Scenario: Custom prompt
- **WHEN** `config.json` is `{"prompt": "/opsx:apply {change} with TDD and review loops"}`
- **THEN** starting `m1-board-view` sends `/opsx:apply m1-board-view with TDD and review loops`, and no Phase is hidden

#### Scenario: Hide Archived
- **WHEN** `config.json` is `{"hide": ["archived"]}`
- **THEN** the Board shows no Archived column, and Start sends `/opsx:apply <change>`

#### Scenario: Agent override
- **WHEN** `config.json` is `{"agent": "codex", "prompt": "/opsx-apply {change}"}` and the Board was opened from a pane running Claude
- **THEN** Start launches Codex and sends `/opsx-apply <change>`

#### Scenario: Worktrees off
- **WHEN** `config.json` is `{"worktree": false}`
- **THEN** Start opens the agent's tab in the Project and creates no worktree

#### Scenario: Base override
- **WHEN** `config.json` is `{"base": "develop"}`
- **THEN** Start creates new worktree branches from `develop`

#### Scenario: Prefer Spec Kit
- **WHEN** `config.json` is `{"source": "speckit"}` and the Project has both `openspec/changes` and `.specify/` with `specs/`
- **THEN** the Board shows the Project's Spec Kit Features

#### Scenario: Spec Kit default prompt
- **WHEN** no `prompt` is configured and the user starts a Feature of a Spec Kit Project whose integration is `claude`
- **THEN** Start sends `/speckit-implement`

#### Scenario: Instructions for OpenSpec
- **WHEN** `config.json` is `{"instructions": "with ponytail, TDD and review loops"}` and the user starts Change `m1-board-view`
- **THEN** Start sends `/opsx:apply m1-board-view with ponytail, TDD and review loops`

#### Scenario: Instructions for Spec Kit
- **WHEN** `config.json` is `{"instructions": "with ponytail, TDD and review loops"}` and the user starts a Feature of a Spec Kit Project whose integration is `gemini` with `invoke_separator` `.`
- **THEN** Start sends `/speckit.implement with ponytail, TDD and review loops`

#### Scenario: Empty instructions
- **WHEN** `config.json` is `{"instructions": ""}` and the user starts Change `m1-board-view`
- **THEN** Start sends `/opsx:apply m1-board-view`, with no trailing space, and no warning is shown

#### Scenario: Prompt wins over instructions
- **WHEN** `config.json` is `{"prompt": "/opsx:apply {change} quickly", "instructions": "with ponytail"}` and the Board opens
- **THEN** the footer warns that `instructions` is ignored because `prompt` is set, and starting `m1-board-view` sends `/opsx:apply m1-board-view quickly`

#### Scenario: Wave size
- **WHEN** `config.json` is `{"wave": {"size": 3}}` and the user marks a fourth Card on the Board
- **THEN** the fourth Card is not marked and the footer says `a wave holds at most 3 changes`

#### Scenario: Default wave size
- **WHEN** `config.json` has no `wave` key
- **THEN** a wave holds at most 5 Changes

#### Scenario: Commit on Start
- **WHEN** `config.json` is `{"commit": true}`
- **THEN** Start commits a Change's uncommitted planning files on the base before it creates the worktree

#### Scenario: Commit off by default
- **WHEN** `config.json` has no `commit` key
- **THEN** Start commits nothing and refuses a Change that is not on the base, as before

### Requirement: Invalid config falls back to defaults with a warning
When `config.json` cannot be read, is not valid JSON, contains an unknown key, or a setting breaks its rule (an `agent` herdr does not know, a `prompt` without `{change}`, an unknown Phase in `hide`, all Phases hidden, an empty `base`, a `source` other than `openspec` or `speckit`, an `instructions` that is not a string, a `wave` with an unknown key or a `size` below 2 or not an integer, a value of the wrong type), all settings SHALL have their defaults. The Board SHALL show a warning naming the file and the problem in place of its footer when it opens, until the next key; `kanban start` SHALL print the warning to stderr and continue.

#### Scenario: Typo in a key
- **WHEN** `config.json` is `{"promt": "/opsx:apply {change} with TDD"}` and the Board opens
- **THEN** the footer warns that `config.json` has an unknown key `promt` and defaults are used, and Start would send `/opsx:apply <change>`

#### Scenario: Prompt without the Change
- **WHEN** `config.json` is `{"prompt": "go on"}` and the user runs `kanban start m1-board-view`
- **THEN** stderr shows a warning that the prompt lacks `{change}`, and the agent receives `/opsx:apply m1-board-view`

#### Scenario: Unknown agent kind
- **WHEN** `config.json` is `{"agent": "Codex"}` and the Board opens
- **THEN** the footer warns that `agent` `Codex` is not a herdr agent kind and defaults are used, so Start launches the kind detected from the invoking pane

#### Scenario: Broken JSON
- **WHEN** `config.json` is not valid JSON and the Board opens
- **THEN** the Board shows all five columns and the footer shows the warning; the next key restores the key help

#### Scenario: Worktree as a string
- **WHEN** `config.json` is `{"worktree": "no"}` and the Board opens
- **THEN** the footer warns about the wrong type of `worktree` and defaults are used, so Start creates worktrees

#### Scenario: Unknown source
- **WHEN** `config.json` is `{"source": "spec-kit"}` and the Board opens
- **THEN** the footer warns that `source` `spec-kit` is not `openspec` or `speckit` and defaults are used

#### Scenario: Instructions not a string
- **WHEN** `config.json` is `{"instructions": ["with ponytail"]}` and the Board opens
- **THEN** the footer warns about the wrong type of `instructions` and defaults are used, so Start sends `/opsx:apply <change>`

#### Scenario: Wave size too small
- **WHEN** `config.json` is `{"wave": {"size": 1}}` and the Board opens
- **THEN** the footer warns that `wave.size` must be at least 2 and defaults are used, so a wave holds at most 5 Changes

### Requirement: Project config
Besides the global `config.json`, the plugin SHALL read an optional Project config for the Project it works on: the file `projects/<id>.json` in the same config directory, where `<id>` is derived from the Project's absolute path, holding a JSON object with the key `project`, the Project's absolute path, and any of the keys of the global file with the same rules. A file whose `project` differs from the Project's path SHALL be treated as missing. The plugin SHALL never write a config file into the Project. The effective settings SHALL be layered per key: a key set in the Project config wins over the global `config.json`, which wins over the default; `wave.size` counts as its own key, so a Project config with `{"wave": {"size": 3}}` changes only the wave size. The rule that `prompt` makes `instructions` ignored SHALL apply to the layered settings. The Board, its reload after `c`, `kanban start`, the watcher of a Start, waves, `kanban escalate`, `kanban stage` and the sidebar sync SHALL use the layered settings of their Project. Where the Source preference is needed to find the Project, the global `source` SHALL be used to find it and the layered settings to read it. A Project config is found by the Project's path only, so after the Project is moved or renamed its Project config SHALL no longer apply.

#### Scenario: Base for one Project
- **WHEN** the global `config.json` is `{"commit": true}` and the Project config of `/work/shop` is `{"project": "/work/shop", "base": "develop"}`
- **THEN** a Start in `/work/shop` uses base `develop` and commits the plan, and a Start in any other Project uses the default base and commits the plan

#### Scenario: Project overrides one key
- **WHEN** the global `config.json` is `{"instructions": "with TDD", "hide": ["archived"]}` and the Project config is `{"project": "/work/shop", "hide": []}`
- **THEN** the Board of `/work/shop` shows the Archived column and Start sends `/opsx:apply <change> with TDD`

#### Scenario: Wave size alone
- **WHEN** the global `config.json` is `{"wave": {"size": 4}}` and the Project config sets `{"wave": {"size": 2}}`
- **THEN** a wave in that Project holds at most 2 Changes

#### Scenario: Prompt from the Project, instructions from global
- **WHEN** the global `config.json` sets `instructions` and the Project config sets `prompt` to `/opsx:apply {change} fast`
- **THEN** Start in that Project sends `/opsx:apply <change> fast` and the Board warns that `instructions` is ignored because `prompt` is set

#### Scenario: No Project config
- **WHEN** no Project config exists for the Project
- **THEN** the global settings apply and no warning is shown

#### Scenario: Moved Project
- **WHEN** the Project with a Project config is moved from `/work/shop` to `/work/shop2`
- **THEN** the Board of `/work/shop2` uses the global settings

#### Scenario: Nothing in the repository
- **WHEN** the user sets a Project config for `/work/shop`
- **THEN** no file is created below `/work/shop`

### Requirement: Broken Project config falls back to the global settings
When a Project config cannot be read, is not valid JSON, has an unknown key, or a setting breaks its rule (the same rules as the global file, plus a missing or non-string `project`), it SHALL be ignored and the global settings (or their defaults, when the global file is broken too) SHALL apply. The Board SHALL show a warning naming the Project config file and the problem in place of its footer when it opens, until the next key, as for the global file; `kanban start` SHALL print it to stderr and continue. When both files are broken, the warning SHALL name both.

#### Scenario: Typo in a Project config
- **WHEN** the global `config.json` is `{"commit": true}`, the Project config has the unknown key `bse`, and the Board opens
- **THEN** the footer warns about the Project config file and `bse`, and Start commits the plan as the global file says

#### Scenario: Both broken
- **WHEN** the global `config.json` and the Project config are both invalid JSON
- **THEN** all settings have their defaults and the warning names both files

### Requirement: Writing a config file
When the settings form saves a level, the plugin SHALL write that level's file (the global `config.json`, or the Project config with its `project` key) as a JSON object holding only the keys set on that level, so a key left unset keeps following the next level and future defaults; a level with no keys set SHALL be written as `{}` for the global file and removed for a Project config. The file and its directory SHALL be created when missing. The file SHALL be replaced atomically, so a crash never leaves half a file. When the file on disk is broken (it could not be read or parsed) at the moment of saving, the plugin SHALL first copy it to `<file>.bak`, replacing an earlier copy. A level that was not changed SHALL not be written. A saved file SHALL pass the same validation as on reading.

#### Scenario: Only set keys
- **WHEN** the user sets `commit` on the Global level and leaves everything else at its default
- **THEN** the global `config.json` is `{"commit": true}`

#### Scenario: Overwriting a broken file
- **WHEN** the global `config.json` holds invalid JSON and the user saves a change on the Global level
- **THEN** the invalid file is kept as `config.json.bak` and `config.json` holds the saved settings

#### Scenario: Project level emptied
- **WHEN** the Project config only held `base` and the user removes it with `⌫` and saves
- **THEN** the Project config file no longer exists

#### Scenario: Nothing changed
- **WHEN** the user opens the form and closes it with `esc` without a change
- **THEN** no file is written

