---
status: accepted
---

# Base from the current branch

This supersedes the base paragraph of ADR 0007.

Without a configured `base`, a new worktree starts from the branch the Project's checkout is on. The user plans a Change on that branch, so its files are there and the Handoff should merge back into it. Only a checkout on no branch (a detached HEAD, for example during a rebase) falls back to the old detection: the default branch `origin/HEAD` points at (its local branch when one exists, otherwise the remote ref), else the first existing of `main`, `master`, `develop`, else `HEAD`. A configured `base` still wins. The rule is the same for every Source and for the wave branch `wave-<N>`.

When Start or a wave member creates a new branch for a Change, kanban records the ref it started from in the user state directory (`bases/<hash(project)>/<change>`, next to the Main records), replacing an earlier record. A reused branch records nothing. The Handoff merges into the recorded base (a wave member into its wave branch first), and the Spec Kit merge check reads each Feature against its recorded base, one `git branch --merged` per distinct base. Without a record both use the rule above. The record states where the branch came from, so it wins over a later `git switch` in the Project or a later change of `base`. Records are not cleaned up; they are a few bytes and the next Start that creates the branch replaces them.

This changes behaviour: a Project checked out on a branch other than its default branch now gets worktrees from that branch. Set `base` to keep a fixed target.

## Considered Options

- **Keep the default branch, add `"base": "@current"`**: no behaviour change, but opt-in, and planning on another branch kept failing with `<change> is not on main` until the user found the setting.
- **Current branch without a record**: simpler, but the Handoff and the Spec Kit merge check read the base again later, so a `git switch` after Start sends the merge to the wrong branch.
