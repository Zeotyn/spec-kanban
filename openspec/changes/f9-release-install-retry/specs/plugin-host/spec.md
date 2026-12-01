## MODIFIED Requirements

### Requirement: Branch release follows the newest release
The repository SHALL keep a branch `release` that points at the commit of the newest published release. After a `v<version>` release is published, the release pipeline SHALL move `release` to that tag's commit by fast-forward only; when the tag's commit is not a descendant of `release`, the pipeline SHALL leave the branch unchanged and fail that step. Before it moves the branch, the pipeline SHALL install from the published release and SHALL retry that install for a bounded time while GitHub does not serve the release's assets yet. A re-run of the release job for a tag whose release already exists SHALL keep the published release unchanged and continue with the install and the branch move. The README SHALL document installing with `--ref release` so that `herdr plugin update` brings each new release.

#### Scenario: Update brings the newest release
- **WHEN** a user installed with `herdr plugin install zeotyn/spec-kanban --ref release` at `v0.4.0`, `v0.5.0` was published since, and the user runs `herdr plugin update spec-kanban`
- **THEN** the plugin is at the commit of `v0.5.0` with its downloaded, checksum-verified binary, and `kanban --version` prints `0.5.0`

#### Scenario: No new release
- **WHEN** the user runs `herdr plugin update spec-kanban` and no release was published since the install
- **THEN** herdr skips the plugin as unchanged, even when `main` has new commits

#### Scenario: Tag behind the branch
- **WHEN** a tag `v0.4.1` is pushed on a commit that is not a descendant of `release`, which points at `v0.5.0`
- **THEN** the release `v0.4.1` is published, `release` still points at `v0.5.0`, and the pipeline shows the failed branch step

#### Scenario: Assets not served yet
- **WHEN** the release `v0.6.0` was just created and GitHub answers 404 for its `commit.txt` for the first few seconds
- **THEN** the install step tries again, installs the downloaded binary once the assets are served, and `release` moves to the commit of `v0.6.0`

#### Scenario: Re-run after a failed step
- **WHEN** the release job for `v0.6.0` failed after the release was created and is re-run
- **THEN** the existing release and its assets stay as they are, the install step passes, and `release` moves to the commit of `v0.6.0`
