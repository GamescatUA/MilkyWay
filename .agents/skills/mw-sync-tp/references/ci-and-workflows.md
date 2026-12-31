# CI and handoff

Inspect changes under .github, automation scripts and deployment configuration before pushing. Check destinations, write permissions, secrets, repository guards, privileged triggers and inherited vanilla sync jobs. Compare enabled MW workflows with the actual changes. Keep the existing GitHub security policy. Do not enable inherited bots or change settings as a side effect.

With publication authorized, run python -X utf8 Tools/MilkyWay/upstream/preflight.py --publish, verify the committed identity and recheck origin master. If it advanced, reassess the combined result. Push only the dated branch to origin. Use the repo PR template in Ukrainian with explicit --repo MilkyWaySS14/MilkyWay --base master --head <branch>. On a timeout inspect the remote tip and PR list before retrying.

Record in the PR:
- Full MW base, TP tip, sync merge SHA and incoming summary.
- Conflict paths, resolution choices, deliberate deviations from TP and engine revision.
- Gameplay effects, coverage, pending checks, smoke scenario and the reviewed Ukrainian digest from [weekly-digest.md](weekly-digest.md).

Use GitHub Actions for builds, tests and lint unless the user requested local runs. For a published sync, monitor the latest head through completion. Inspect PR checks, Actions runs including startup failures with zero jobs, general comments, reviews and inline threads. Match runs by PR, event and revision, accounting for synthetic merge refs. Check applicable build, packaging, integration, prototype, YAML, audio and engine jobs. Missing or cancelled expected checks need investigation. Separate blocked inherited housekeeping jobs from gameplay CI and report them explicitly.

Investigate failing logs, fix sync regressions on the same branch within scope and recheck every new head. Preserve MW behavior and test coverage. Never bypass required checks. If blocked by permissions, infrastructure or an unresolved design choice, report the exact run and remaining work.

Only merge when authorized, applicable checks pass, required reviews are satisfied and the current head matches the reviewed SHA. Use --merge --match-head-commit <reviewed-sha> with the explicit MW repo and PR number. Verify the merged state, fetch origin master, confirm the pinned TP SHA and reviewed head are ancestors of the fetched master and inspect post-merge runs. Report any ancestry gap before another sync. Include the PR link, merge SHA, CI results and unverified scenarios in the handoff.
