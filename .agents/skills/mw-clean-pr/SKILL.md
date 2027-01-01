---
name: mw-clean-pr
description: Clean comments, fork prefixes and MW markers in a MilkyWay PR or branch. Use for a final cleanup pass or a review of specified commits. Preserve behavior, tests, credits and upstream history.
---

# Clean a MilkyWay PR

Read [AGENTS.md](../../../AGENTS.md) and [the style guide](../../../docs/contributing/style.md).
For a review request, report findings without edits. For cleanup, edit only the requested changes.
Do not start an upstream sync.

## Determine the scope

1. Check the remotes, current branch, worktrees, index and working tree. Preserve staged and unstaged work.
2. Use the PR or branch that the user specified. Otherwise use the current branch.
3. For a PR, read its repository, source branch, head commit and base branch from GitHub.
   Use `gh pr view --json url,headRefName,headRefOid,baseRefName,isCrossRepository,state` for the current branch.
   Supply the PR number or URL when the user selects another PR.
4. Fetch the actual base branch from the base repository. Fetch the PR head from the correct repository.
   Check the head against `headRefOid`. Keep unpublished local commits outside a PR-only request.
5. Without a PR, use the requested base or the verified default branch of the MW remote.
   Use the local branch tip unless the user selects a different endpoint.
   If a stacked branch has an unclear base, resolve the base before editing.
6. Save the full base and head commit IDs as `$base` and `$head`.
   Use an isolated worktree if the target differs from the checkout or local changes overlap.
   Never assume that a detached HEAD or the default branch identifies the intended feature.

If the range is empty, report that result. Do not expand the range to find work.
If Git lacks history or the PR lookup fails, distinguish that failure from an absent PR.

## Select the commits

Run these commands in PowerShell with the saved IDs.

```powershell
$range = "$base..$head"
git log --first-parent --reverse --format="%H %P %s" $range
$commits = @(git rev-list --first-parent --no-merges --reverse $range)
git diff --stat "$base...$head"
```

Check each exit code. The first command shows merge boundaries.
The second command excludes merge commits and commits from their side branches.
The final diff gives context only. It can contain imported code.

- If the user supplies a first commit, resolve its full ID. Include that commit and subsequent selected commits.
- If the user supplies a last commit, include it and stop there.
- Check that both boundaries belong to the requested first-parent history. Exclude merges even at a boundary.
- Respect an explicit list of commits. Skip unrelated work, imported patches and commits outside the requested feature.
- If a merge reversed the parent order, inspect the graph before you select any changes.

Restrict `$commits` to the selected IDs. Review the commits from oldest to newest. Compare each commit with its own parent.

```powershell
foreach ($commit in $commits) {
    git diff --find-renames "$commit^" $commit
    if ($LASTEXITCODE -ne 0) { throw "Cannot read the commit diff." }
}
```

Use the feature in that commit as context. Track later edits and renames.
Edit only surviving changes in scope and references that require an update after a rename.
Keep later fixes and unrelated lines intact.

## Decide which comments to keep

Remove a comment if the code already gives the same information.
Apply this rule to XML summaries, UI descriptions, implementation steps and comments about the development process.
Remove port history and comparisons with other projects from explanatory comments.
Keep required credits, licenses, attribution records and source links that the license requires.

Keep a short explanation when deletion would hide a constraint, invariant, security boundary or necessary workaround.
Prefer one or two lines. Keep longer text only if a shorter version loses essential information.
Preserve public API contracts, tool directives and documentation that callers need.

A comment cannot justify a defect. Check the underlying behavior before you remove the explanation.
If a workaround hides a bug, report the location, trigger and consequence.
Preserve the constraint until the implementation changes. Do not change behavior to simplify a comment.

## Check MW markers

Use one consistent `MW: <feature>` label for each feature across all formats.
Use the same label when several commits implement one feature.
Follow the syntax in AGENTS.md. Keep regions limited to changed lines.

- In MW directories and map files, remove redundant MW markers from the selected changes.
  Keep useful explanations without the marker. Remove both delimiters of a redundant region.
- In shared files, preserve required MW markers even when no explanation is necessary.
  Correct a wrong feature label only within the selected changes.
- Preserve upstream markers and attribution. Do not mark unchanged upstream code.
- Keep tests and their coverage. Preserve unrelated names and paths.

## Remove source fork prefixes

Check new MW files and local identifiers in the selected commits. Apply this rule to every source fork.
A cleanup request includes these renames when they preserve behavior.

1. Check the original diff and the purpose of each name. Identify prefixes that only name the source fork.
2. Keep meaningful abbreviations. For example, CE can mean Chief Engineer. Never remove a prefix by pattern alone.
3. Remove the source prefix from each new MW filename and its matching declarations.
   Check classes, partial types, components, systems, methods and fields.
   Use a name that describes the feature. Do not automatically substitute an MW prefix.
4. Check for collisions in the destination directory, namespace and component registry.
   If a name conflicts, choose a more specific name that describes the function.
5. Rename related files together. Include XAML files and their code files.
   Update all necessary references, including tests, resource paths, registration names and strings.
6. Search the final tree for the old names. Check case differences and indirect references.
   Explain any remaining references that must retain the old name.

Keep the names of upstream files, third-party APIs and actual dependencies.
Preserve existing public or serialized IDs, network contracts and references in saved data.
If a rename requires a migration or a compatibility change, report the dependency before changing that name.
Keep all required credit and license information.

## Protect database migrations

Do not generate, remove or regenerate migrations during cleanup.
Leave timestamped migration files and their Designer files intact.
For each model snapshot, compare the affected entities with the parent commit.
Preserve entity order, existing regions and unrelated changes.
If the generator rewrote the snapshot, reconstruct only the intended model delta from the parent.
Never replace the final snapshot with an older file that omits later edits.

Use the EF checks in AGENTS.md only when the author requests local verification.
Check both contexts for each affected revision with a current build. Report any checks you skipped.

## Preserve history and verify the result

Leave edits unstaged unless the author requests staging or commits.
A cleanup request alone does not authorize a history rewrite or publication.

If the author requests per-commit amendments, use this procedure.

1. Save each original tip in a new backup branch. Check that each backup points to the original commit.
2. Use a clean, isolated worktree. Record the original commit list and merge boundaries.
3. Amend each affected commit in order. Preserve its author, purpose and message.
   Create no separate cleanup commit. Do not flatten merges or replay imported commits.
4. If a rewrite would change an excluded merge, stop before that rewrite. Report the boundary.
5. Compare the old and new ranges with `git range-diff`. Compare both final trees with `git diff`.
   Check that the original branch still points to the saved tip before updating it.
6. Publish only with permission. For an authorized rewrite, use an explicit lease against the original remote tip.
   Stop if the remote tip changed.

Review the final diff. Run `git diff --check` and `git diff --cached --check`.
For committed edits, also check the diff between the original and new tips.
Check region pairs, file syntax, licenses, markers, tests and unrelated edits.
Report the branch, base, range, excluded merges, changes, remaining concerns and verification status.
