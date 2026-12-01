## 1. Pipeline

- [x] 1.1 In `.github/workflows/pipeline.yml`, step "Create the release": run `gh release create` only when `gh release view "$GITHUB_REF_NAME"` fails
- [x] 1.2 In step "Install from the release": wrap `sh scripts/build.sh` in a loop of up to 5 attempts, 5 seconds apart, that stops when the output is `downloaded kanban $VERSION`, and fails with an `::error::` message after the last attempt; keep the `bin/kanban --version` check after the loop
- [x] 1.3 Check the new step scripts with `shellcheck -s sh` (copy each `run:` block into a temporary file)

## 2. Verify

- [x] 2.1 Run the loop locally against the published `v0.6.0` on its commit (`git worktree add` at `v0.6.0`, `VERSION=0.6.0`) and confirm it stops after the first attempt
- [x] 2.2 Run it once with a non-existent version (`VERSION=0.0.0` plus a manifest edit in the temporary worktree) and confirm 5 attempts and a failing exit status
- [x] 2.3 Add a line under `## Unreleased` in `CHANGELOG.md`: the release pipeline retries the install and can be re-run
