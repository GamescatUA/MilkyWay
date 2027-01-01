# Check the update digest

## Select the revisions

Use the MW base commit and the upstream commit from the merge.
For an existing PR, identify the original upstream parent before you update the base.
After you merge a newer MW base, use that base for the comparison.
Do not infer a revision from a date or a journal ID.

Run this command from the root of MW.

```powershell
python -X utf8 Tools/MilkyWay/upstream/collect_changelog.py $mw $upstream HEAD
```

Omit `HEAD` for a preview before the merge.
The script compares the common base with upstream. It groups new entries by change type.
It lists commits on the first parent chain that lack a matching journal entry.

Exit code 1 indicates findings. Exit code 2 indicates an incomplete review.
Investigate either result before publication.
If the script cannot run, check the Git history and YAML files manually.

## Check the journals

| File in `Resources/Changelog` | Expected source |
| --- | --- |
| `changelogMilkyWay.yml` | MW base |
| `changelogPirate.yml` | Upstream |
| `GoobChangelog.yml` | Upstream, if present |
| `Changelog.yml` | Upstream, if present |

Use one upstream revision for all inherited files. Do not merge the parent projects separately.
Keep the author, time, ID and message of each entry.
Each file has its own IDs. Do not change MW IDs to match another journal.

Check each difference before you resolve a conflict.
If the author requests work on an existing branch, merge the current MW base as necessary.
Check that the MW journal contains each local entry before you remove a duplicate from another journal.

Check `Tools/changelog/changelog.js`, localized labels and the unread count.
Check the tab order. MW comes first, then upstream, Goob and vanilla.
Skip absent sources. Keep other tabs.

## Review the Ukrainian PR description

The script updates only the text between `mw-sync:start` and `mw-sync:end`.
Keep the HTML comments that contain these markers.
Put manual notes outside this region.

1. Compare each entry with the MW changes and runtime settings.
2. Check for reversions, changes to IDs, feature flags, disabled modes and local overrides.
3. Identify changes that do not apply to MW.
4. Check direct commits, engine changes, maps, balance and performance.
5. Check each source link and author. Use the commit link if the original PR is unclear.
6. Explain technical changes and conflict resolutions in the review notes.

Keep the original language of each entry. Use Ukrainian for the summary and manual notes.
Do not infer player impact from a commit title. Do not invent performance measurements.
Add CI results, compatibility notes and a visual scenario or media where applicable.
Only the author can consent to a license change.

## Prevent duplicate entries

The bot reads change lines throughout the PR description when it finds a journal header.
Omit `:cl:` for updates that contain only upstream changes.
Use one visible block at the end for new MW changes that affect players.
Exclude imported entries from this block.

Outside that block, avoid lines that start with `add:`, `tweak:`, `fix:` or `remove:`.
This rule also applies to code blocks. Remove examples from the PR template.
Do not publish imported entries to Discord a second time.
If the author requests a Discord draft, use the player summary. Ask for permission before publication if necessary.
