## ADDED Requirements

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
