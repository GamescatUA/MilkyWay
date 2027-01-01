---
name: mw-sync-tp
description: Check, prepare, review or publish weekly MilkyWay SS14 syncs from TP master. Use for MW upstream updates, conflict analysis and Ukrainian sync PR digests.
---

# MilkyWay weekly TP sync

Use the repository's local command from a full MW checkout. It needs Git, Python 3.11+, PyYAML and authenticated GitHub CLI for PR discovery and publication. TP integrates Goob and vanilla. Fetch only TP master for upstream content. Read AGENTS.md and CONTRIBUTING.md.

## Select the action

```powershell
$sync = "Tools/MilkyWay/upstream/sync.py"
python -X utf8 $sync check
```

Check fetches both master branches, reports divergence, previews conflicts and collects the incoming digest without changing the checkout. Stop here for check-only requests. For an existing PR use its branch and pinned revisions. Never start another merge just to review one.

## Prepare a new sync

```powershell
python -X utf8 $sync prepare
```

This checks local Git identities, remotes, active sync branches and PRs, history and journal ownership. If current, stop. Otherwise the command creates update/tp-YYYYMMDD from origin/master, records both revisions and conflict paths in this worktree's Git directory, and leaves the merge uncommitted. Git rerere is enabled for this operation only with automatic staging disabled.

Inspect status, unmerged paths and the staged result. Follow [conflict resolution](references/conflict-resolution.md), [MW gameplay](references/mw-gameplay.md) and [journal ownership](references/weekly-digest.md). Analyze even clean changes. If unexpected journal edits stop preparation, investigate them before starting any merge. Never discard changes to bypass a safeguard. Review changes to the helper code before running it again. Resolve conflicts and stage only reviewed paths.

## Commit and generate the PR

```powershell
python -X utf8 $sync finish
```

Finish verifies the index, journals, engine and parents, commits locally, checks gameplay indicators and prints the generated Ukrainian PR block. If review findings occur after the commit, inspect HEAD first. Fix the issue on this branch and regenerate with report. Never repeat an already committed merge.

```powershell
python -X utf8 $sync report
```

Analyze changes without journal entries, runtime applicability, design decisions and compatibility. Keep any commentary outside the generated markers. Check the [digest rules](references/weekly-digest.md). A failed check blocks automatic publication. For intentional differences or a resumed branch without saved state, independently review the pinned revisions with the helpers below and document any exceptions in the PR.

```powershell
python -X utf8 Tools/MilkyWay/upstream/review.py $mw $tp HEAD
python -X utf8 Tools/MilkyWay/upstream/collect_changelog.py $mw $tp HEAD
```

## Publish only when authorized

```powershell
python -X utf8 $sync publish
```

Publish rechecks the report, Git and GitHub identities, base and active PRs. It pushes only the sync branch and creates or updates its MW PR. The expected GitHub login defaults to local user.name. If different, configure the confirmed account with git config --local mw.githubLogin LOGIN. Keep personal settings out of version control.

Run `python -X utf8 $sync watch` to monitor the published revision and recheck mergeability. Follow [CI and handoff](references/ci-and-workflows.md) for CI, failures and follow-up. Publication does not authorize merging. Use a merge commit only when requested. Preserve both parent histories.
