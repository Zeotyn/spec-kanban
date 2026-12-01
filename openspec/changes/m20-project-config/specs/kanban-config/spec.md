## ADDED Requirements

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
