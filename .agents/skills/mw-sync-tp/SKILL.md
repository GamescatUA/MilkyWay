---
name: mw-sync-tp
description: Check, prepare or review a weekly MilkyWay SS14 sync from TP (SpaceStationUA/Goob-Station master), resolve upstream conflicts, preserve MW gameplay, collect upstream changelogs for Ukrainian sync PRs and follow CI. Use only for MW upstream sync work.
---

# MilkyWay weekly TP sync

Use TP master as the immediate upstream. TP already integrates Goob and vanilla. Read the repo instructions, CONTRIBUTING.md and relevant docs/contributing guides. Helpers in Tools/MilkyWay/upstream require Python 3.10+ and Git. The review and digest also use PyYAML. Run commands from the MW root, checking exit status separately. Preserve full pinned SHAs across shell calls.

## Establish scope and revisions

- For review of an existing PR, use its actual base, head and recorded TP parent. Inspect the diff and CI without starting a second merge. For check-only requests stop after reporting incoming commits, overlap and likely conflicts.
- Inspect status, index, working diff, operations in progress and fetch/push URLs. Preserve user work with an isolated worktree if needed. Expect origin MilkyWaySS14/MilkyWay and tp SpaceStationUA/Goob-Station on github.com. Stop on mismatch. In a new clone preparing a sync, add a missing tp with `git remote add tp https://github.com/SpaceStationUA/Goob-Station.git`. For read-only checks use the verified URL directly if needed.
- Record previous tracked tips before fetching. Fetch each branch separately, stop on failure and capture FETCH_HEAD immediately after each fetch.

```powershell
git fetch --no-tags --no-recurse-submodules origin refs/heads/master
$mw = git rev-parse --verify 'FETCH_HEAD^{commit}'
git fetch --no-tags --no-recurse-submodules tp refs/heads/master
$tp = git rev-parse --verify 'FETCH_HEAD^{commit}'
git rev-list --left-right --count "$mw...$tp"
git merge-base --is-ancestor $tp $mw
```

Check previous tips against their new tips for rewrites. Investigate missing history or a shallow clone before proceeding. Ancestry exit 0 means current, report both tips and stop. Exit 1 means pending. Other errors require diagnosis. Confirm a common ancestor. Inspect local and remote update/tp-* branches and open MW sync PRs. Report existing work, its pinned TP revision and newer upstream changes. Resume only when requested. Preview with `git merge-tree --write-tree --name-only $mw $tp` (1 means conflicts). Report incoming changes from the merge base to TP.

## Prepare and review

Use a clean checkout. Before committing run the identity check below. Repeat with --publish before pushing or opening/merging a PR. The check compares Git author and committer with repository-local user.name and user.email. Publication also verifies HEAD and the github.com CLI account against local mw.githubLogin (defaults to user.name). If the login differs from the display name, use git config --local mw.githubLogin LOGIN with the maintainer’s confirmed login. Resolve mismatches before publishing. Never change global config.

```powershell
python -X utf8 "Tools/MilkyWay/upstream/preflight.py"
$branch = "update/tp-$(Get-Date -Format yyyyMMdd)"
git switch -c $branch $mw
git merge --no-ff --no-commit $tp
```

Follow [conflict resolution](references/conflict-resolution.md) and [MW gameplay](references/mw-gameplay.md) even for a clean merge. Read [weekly digest and journal ownership](references/weekly-digest.md) before resolving changelog conflicts or resuming an existing sync. Review the staged result before committing. Keep MW as first parent and TP as second.

```powershell
git commit -m "Merge TP master at $tp into MilkyWay"
git show -s --format=%P HEAD
python -X utf8 "Tools/MilkyWay/upstream/review.py" $mw $tp HEAD
git diff --check $mw HEAD
```

Confirm the two parents exactly. The helper requires PyYAML. Exit 1 flags differences for investigation, 2 means incomplete review. Resolve findings or document justified changes. If dependencies are missing, perform the equivalent manual inspection and disclose limits. Review the complete MW delta against TP and the PR diff against MW. Recheck after fixes.

## Prepare the Ukrainian digest

Use [weekly digest and journal ownership](references/weekly-digest.md) and run `Tools/MilkyWay/upstream/collect_changelog.py` with the pinned MW base, TP tip and proposed head. For a check-only digest omit the head. Review unlogged changes and MW applicability. Include the reviewed digest in the proposed PR body and keep imported entries out of the MW bot block. Repeat after changing the result.

## Publish and verify

Follow [CI and handoff](references/ci-and-workflows.md). Respect the requested scope. Publication and merging each require user authorization, which may already be present. Use a merge commit into MW master. Never force-push, rebase, squash or push directly to master for a weekly sync.
