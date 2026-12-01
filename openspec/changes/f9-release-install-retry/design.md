## Context

`gh release create` returns as soon as the release is published, but the asset downloads at `releases/download/v<version>/...` can answer 404 for a few seconds after that. "Install from the release" runs `scripts/build.sh` right away. On a 404 for `commit.txt`, `build.sh` falls back to building from source (Go is set up in the job), so its stdout is not `downloaded kanban <version>` and the step fails. All later steps are skipped, including "Move branch release".

## Goals / Non-Goals

**Goals:**
- A release run survives a short delay before GitHub serves the assets.
- A failed release job can be re-run without a manual fix.

**Non-Goals:**
- Changing `scripts/build.sh` or how end users install.
- Re-uploading or replacing assets of a release that already exists.
- Waiting forever: the retry stays bounded, so a real problem still fails the run.

## Decisions

- **Retry in the workflow step, not in `build.sh`.** For any commit that is not a release, the 404 on `commit.txt` is the normal path in `build.sh`; a retry there would add its whole wait to every development install and every `test` job. In the workflow the retry costs nothing when the first attempt works.
- **5 attempts, 5 seconds apart.** About 20 seconds of waiting in the worst case, well above the one-second gap seen in run 46631053025. Shell loop only:
  ```sh
  for i in 1 2 3 4 5; do
    out=$(sh scripts/build.sh) && [ "$out" = "downloaded kanban $VERSION" ] && break
    [ "$i" = 5 ] && { echo "::error::no download of v$VERSION after 5 attempts"; exit 1; }
    sleep 5
  done
  test "$(bin/kanban --version)" = "$VERSION"
  ```
  A fallback build between attempts is harmless: the next successful download replaces `bin/kanban`.
- **Skip `gh release create` when the release exists.** `gh release view "$GITHUB_REF_NAME" >/dev/null 2>&1 || gh release create ...`. A re-run then keeps the published binaries; rebuilding them would not be byte-identical in every case, and replacing published assets would change what users already verified.

## Risks / Trade-offs

- [A re-run skips creation even if the earlier run left a broken release, for example a missing asset] → The install step still downloads and verifies against the existing release, so a broken release fails the run instead of moving `release`.
- [A longer GitHub delay than 20 seconds] → The run still fails as today; the release is published and the branch can be moved by re-running the job.
