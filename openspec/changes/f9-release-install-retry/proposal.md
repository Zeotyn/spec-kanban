## Why

The release run for `v0.6.0` (run 46631053025) failed at "Install from the release": `scripts/build.sh` asked for `commit.txt` one second after `gh release create` returned and GitHub answered 404. The release itself was fine, but the step after it, "Move branch release", never ran, so `--ref release` installs did not get the new version until the branch was moved by hand. Re-running the job does not help either, because `gh release create` fails when the release already exists.

## What Changes

- The "Install from the release" step retries: up to 5 attempts, 5 seconds apart, until `scripts/build.sh` reports the downloaded binary. Only the pipeline waits; `scripts/build.sh` and end-user installs are unchanged.
- The "Create the release" step skips creation when the release for the tag already exists, so a failed release job can be re-run and reaches "Move branch release".

## Capabilities

### New Capabilities

### Modified Capabilities
- `plugin-host`: "Branch release follows the newest release" gains the guarantee that a release whose assets are not served yet still moves `release`, and that a re-run of the release job does not fail on the existing release.

## Impact

- `.github/workflows/pipeline.yml`: the steps "Create the release" and "Install from the release".
- No change to `scripts/build.sh`, the Go code or the manifest.
