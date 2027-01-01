# Check the merge

## Resolve conflicts

1. Run `git diff --name-only --diff-filter=U` to list files with conflicts.
2. Compare the available index stages. Stage 1 contains the common base. Stage 2 contains MW. Stage 3 contains upstream.
3. Check files that either branch renamed or deleted.
4. Check each resolution that Git reused through `rerere`.
5. Stage each file separately after review.

Preserve upstream fixes and APIs. Keep the intended MW behavior.
Do not select one side for all files.
Prefer `_MilkyWay` files for new content.
Keep the MilkyWay, Pirate and Goobstation credits.
Use an MW comment to explain each change to a shared file.

If a design decision remains open, keep the branch. Report the file paths and the possible outcomes.

## Check the engine

Compare the MW base, the upstream revision and the proposed result.

- Use `git ls-tree <ref> RobustToolbox` to check the engine commit.
- Check the path, URL and branch in `.gitmodules`.
- Check the expected commit in `.github/workflows/no-submodule-update.yml`.

Use the engine revision from upstream with its corresponding settings.
Do not stage a different commit from the local submodule.
Investigate any difference before publication. Keep the check for the engine revision.

## Check the index and history

1. Check that `git ls-files -u` returns no paths.
2. Review `git diff --cached` for edits from both branches.
3. Run `git diff --cached --check`. Identify which whitespace errors came from upstream.
4. After the commit, check `git diff $upstream HEAD` for missing MW changes.
5. Check `git diff $mw HEAD` for new behavior that can bypass MW settings.
6. After each correction, check that both original revisions remain ancestors of `HEAD`.
