# Check the PR

## Before publication

1. Check changes to workflows, scripts and deployment settings.
2. Check deployment targets, write permissions, secrets and repository restrictions.
3. Check triggers that grant write access.
4. Check for inherited jobs that update the repository from another source.
5. Keep the current GitHub security policy. Do not enable inherited bots.

If the author permits publication, use `publish`.
For an update without local state, check the author and committer first.

```powershell
python -X utf8 Tools/MilkyWay/upstream/preflight.py --publish
```

Check the latest `origin/master`. If the base changed, review the combined result.
Push only the update branch to `origin`.
Use `--repo MilkyWaySS14/MilkyWay --base master --head <branch>` when you create the PR.
If a request times out, check the remote branch and open PRs before you retry.

## Check continuous integration (CI)

1. Use `watch` to monitor the checks for the current commit.
2. Check the Actions runs for workflows that failed before the first job.
3. Match each run to the PR, event and commit. GitHub can test a temporary merge commit.
4. Check the build, packaging, integration tests, prototypes, YAML, audio and engine revision where applicable.
5. Check comments, reviews and comments on individual lines.

Investigate missing or cancelled checks. Report blocked administrative workflows separately.
If a check fails, read the log. Correct any regression on the same branch within the authorized scope.
Keep the MW behavior and test coverage. Repeat the checks after each push.
If a problem prevents further work, report the run URL and the remaining work.

## Merge only with permission

- Check that the applicable checks passed.
- Check that the PR has all required approvals.
- Check that the current commit matches the commit you reviewed.

Use `gh pr merge NUMBER --repo MilkyWaySS14/MilkyWay --merge --match-head-commit SHA`.
Replace `NUMBER` and `SHA` with the PR number and the commit ID you reviewed.
Do not use a squash merge, a rebase or a force push.

Check that GitHub shows the PR as merged. Fetch `origin/master`.
Use `git merge-base --is-ancestor` for each of the two revisions.
Both the upstream commit and the PR head must be ancestors of `origin/master`.
Report any missing history before the next update.

Check the workflows that ran after the merge.
Report the PR link, merge commit, CI results and any scenarios that still need a check.
