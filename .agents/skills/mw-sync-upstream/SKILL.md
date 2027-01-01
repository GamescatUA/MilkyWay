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
3. Check that Git and the MW command-line tool (CLI) are available.
4. Check the GitHub CLI account before you search for or publish a pull request (PR).
5. Check the fetch and push URLs with `git remote -v`.

Use `origin` for MW. Use `upstream` for the source repository.
The CLI also accepts the previous remote name if `upstream` is absent.
Set `user.name` and `user.email` in the local Git configuration.
If the GitHub login differs from `user.name`, use `git config --local mw.githubLogin LOGIN`.
Replace `LOGIN` with the account name that the author confirms.

## Use the MW CLI

Use the `mw-cli` artifact from the **MW upstream tools** workflow for the revision you trust.
Select the binary for your operating system and processor.
Use `darwin` for macOS. Rename the file to `mw.exe` on Windows or `mw` on Linux and macOS.
Keep the binary outside the worktree in a directory on `PATH`.
On Linux and macOS, give the binary execute permission.

If the author requests a local build, use Go 1.25 or later.
Run `go -C Tools/MilkyWay install ./cmd/mw` from the repository root.
Use the binary in `GOBIN` or the default Go binary directory.
Run `mw upstream --help` to list the commands.

The CLI reads existing state files in the Git directory.
Use the original worktree to resume an update.
Exit code 1 indicates findings, conflicts or an incomplete CI result.
Exit code 2 indicates a command error. Check the message before you continue.

## Select the task

- For a preview, run `mw upstream check`. Report the results. Stop here.
- For an existing PR, use its branch. Do not start a second merge.
- For a new update, follow the procedure below.

The preview fetches both master branches. It shows the commit counts, possible conflicts and a draft digest.
It does not change the working tree.

## Prepare the merge

1. Run `mw upstream prepare`.
2. If MW contains the upstream revision, stop.
3. If the CLI reports an existing update, check that update before you continue.
4. If the CLI reports local edits to an upstream journal, investigate the edits before the merge.
5. Check any changes to the CLI before you run them again.

The CLI creates `update/upstream-YYYYMMDD` from `origin/master`. It starts the merge without a commit.
It saves the two commit IDs and the conflict paths in the Git directory for this worktree.
Git can reuse previous conflict resolutions. You must stage each resolution after review.

## Check the result

1. Follow the [merge procedure](references/conflict-resolution.md).
2. Check [MW gameplay](references/mw-gameplay.md), even if Git reports no conflicts.
3. Check the [journals](references/weekly-digest.md).
4. Run `mw upstream finish`.

The CLI checks the index, journals and engine revision before it commits the merge.
It then checks the parents and gameplay data. It prints a Ukrainian PR summary.

If a check fails, inspect `HEAD` before you continue.
If the merge commit exists, correct the problem on the same branch.
Run `mw upstream report` to repeat the checks. Do not repeat the merge.

## Review an update without local state

Use this procedure if the worktree lacks the saved revisions.
Set `$mw` to the MW base commit. Set `$upstream` to the upstream commit from the merge.
Check that `HEAD` contains both revisions.

```powershell
mw upstream review $mw $upstream HEAD
mw upstream digest $mw $upstream HEAD
```

Check each finding. Explain any intentional differences in the PR.

## Publish the update

1. Get the author's permission to publish the PR if necessary.
2. Run `mw upstream publish`.
3. Run `mw upstream watch`.
4. Follow the [CI procedure](references/ci-and-workflows.md).

The CLI checks the base revision, accounts and open PRs before it pushes the update branch.
It creates a PR or updates the existing PR. It never merges a PR.
Check that the author permits the merge before you merge the PR.
