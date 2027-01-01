---
name: mw-sync-upstream
description: Use this skill to check upstream changes, prepare an update for MilkyWay SS14, or review an existing update. It also prepares Ukrainian PR summaries.
---

# Update MilkyWay from upstream

Read [AGENTS.md](../../../AGENTS.md) for the source repository and its history.
Read [CONTRIBUTING.md](../../../CONTRIBUTING.md) for the project rules.

## Before you start

1. Use a full clone of MilkyWay (MW).
2. Run each command from the repository root.
3. Check that Git, Python 3.11 or later, and PyYAML are available.
4. Check the GitHub CLI account before you search for or publish a pull request (PR).
5. Check the fetch and push URLs with `git remote -v`.

Use `origin` for MW. Use `upstream` for the source repository.
The script also accepts the previous remote name if `upstream` is absent.
Set `user.name` and `user.email` in the local Git configuration.
If the GitHub login differs from `user.name`, use `git config --local mw.githubLogin LOGIN`.
Replace `LOGIN` with the account name that the author confirms.

## Select the task

Set the script path in PowerShell.

```powershell
$sync = "Tools/MilkyWay/upstream/sync.py"
```

- For a preview, run `python -X utf8 $sync check`. Report the results. Stop here.
- For an existing PR, use its branch. Do not start a second merge.
- For a new update, follow the procedure below.

The preview fetches both master branches. It shows the commit counts, possible conflicts and a draft digest.
It does not change the working tree.

## Prepare the merge

1. Run `python -X utf8 $sync prepare`.
2. If MW contains the upstream revision, stop.
3. If the script reports an existing update, check that update before you continue.
4. If the script reports local edits to an upstream journal, investigate the edits before the merge.
5. Check any changes to the scripts before you run them again.

The script creates `update/upstream-YYYYMMDD` from `origin/master`. It starts the merge without a commit.
It saves the two commit IDs and the conflict paths in the Git directory for this worktree.
Git can reuse previous conflict resolutions. You must stage each resolution after review.

## Check the result

1. Follow the [merge procedure](references/conflict-resolution.md).
2. Check [MW gameplay](references/mw-gameplay.md), even if Git reports no conflicts.
3. Check the [journals](references/weekly-digest.md).
4. Run `python -X utf8 $sync finish`.

The script checks the index, journals and engine revision before it commits the merge.
It then checks the parents and gameplay data. It prints a Ukrainian PR summary.

If a check fails, inspect `HEAD` before you continue.
If the merge commit exists, correct the problem on the same branch.
Run `python -X utf8 $sync report` to repeat the checks. Do not repeat the merge.

## Review an update without local state

Use this procedure if the worktree lacks the saved revisions.
Set `$mw` to the MW base commit. Set `$upstream` to the upstream commit from the merge.
Check that `HEAD` contains both revisions.

```powershell
python -X utf8 Tools/MilkyWay/upstream/review.py $mw $upstream HEAD
python -X utf8 Tools/MilkyWay/upstream/collect_changelog.py $mw $upstream HEAD
```

Check each finding. Explain any intentional differences in the PR.

## Publish the update

1. Get the author's permission to publish the PR if necessary.
2. Run `python -X utf8 $sync publish`.
3. Run `python -X utf8 $sync watch`.
4. Follow the [CI procedure](references/ci-and-workflows.md).

The script checks the base revision, accounts and open PRs before it pushes the update branch.
It creates a PR or updates the existing PR. It never merges a PR.
Check that the author permits the merge before you merge the PR.
