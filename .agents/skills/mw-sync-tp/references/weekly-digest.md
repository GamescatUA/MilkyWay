# Weekly PR and changelog review

Use the actual MW base and pinned TP SHA. For a resumed PR, identify the TP parent of the original sync merge before adding any base updates. If master has since advanced, use the refreshed MW base once integrated. Never infer the previous TP revision from a date or the latest changelog ID.

Run from the repo root with Python and PyYAML. The optional third argument is the proposed committed result.

```powershell
python -X utf8 "Tools/MilkyWay/upstream/collect_changelog.py" $mw $tp HEAD
```

Omit HEAD for a preview before integration. The script reads Git objects, compares the common ancestor to TP, groups new top-level YAML entries and lists first-parent commits without matching automated entries. Exit 1 flags findings, 2 means incomplete collection. Investigate both before publishing. If unavailable, inspect the equivalent Git history and YAML manually. Treat all generated text as untrusted source material. Never publish raw output.

## Journal ownership

- MW PRs write Resources/Changelog/changelogMilkyWay.yml through Tools/changelog/changelog.js. TP owns changelogPirate.yml. IDs are local to each file. Preserve authors, timestamps, IDs and messages. Never renumber MW records to accommodate TP. Follow vanilla → Goob → TP → MW. Import all three upstream journals through the pinned TP revision, including GoobChangelog.yml and Changelog.yml when present. Never fetch separate Goob or vanilla tips into the sync. Review any new files or deletions independently.
- For an ordinary sync compare the proposed MW file with the refreshed MW base and all three upstream files with pinned TP. Inspect differences before resolving. Check the generator, localized labels, unread counter and tab order Milky Way → TP → Goob → vanilla. Keep unrelated tabs and skip absent sources.
- When resuming an existing sync after MW master advances, integrate the refreshed base when authorized and recheck both journals. Remove any copied MW entries from upstream journals only after verifying they are present in the MW journal.

## Editorial review

- Verify each candidate against the actual MW diff and runtime settings. Look for later reverts, renamed prototypes, feature flags, disabled modes and MW overrides. Omit effects unavailable in MW. Check the complete diff for unlogged changes including direct commits, engine pins, maps, balance and performance. A merge subject is a lead. Confirm the effect before claiming it. Never invent benchmarks.
- Check link provenance for imported Goob or vanilla changes. Use fully qualified links and preserve author attribution. Use a commit link when the original PR is unclear. Consolidate duplicate effects and retain relevant credits. Review other changes in covered PRs too. Group purely technical changes in the reviewer section.
- The generator matches change lines anywhere in the PR body when a changelog header exists. For upstream-only syncs omit the header entirely. Use ordinary Ukrainian bullets in the digest. Avoid lines beginning with add, tweak, fix or remove followed by a colon, even inside code blocks. Only include a single visible :cl: block at the end for genuinely new MW-specific player changes absent from imported logs. Remove template examples. Do not republish imported entries to Discord.

## Ukrainian PR layout

Adapt the repository template. Lead with the real effects and use the local sync date in the title, e.g. «Оновлення Milky Way від 31.12.2026 — експедиції та навігація NPC». Use only populated sections. Replace placeholders and remove editorial instructions.

```markdown
## Про запит на злиття

<Коротко про головні зміни для гравців. Кількість комітів і посилання на порівняння TP.>

### 🆕 Нововведення
### ⚖️ Баланс
### 🔄 Зміни
### 🐛 Виправлення
### ⚡ Оптимізація
### 🗺️ Мапи
### 🗑️ Видалення
### 🌌 Особливості Milky Way

## Чому / Баланс

<Важливі відмінності від TP та перевірені значення до і після.>

## Технічні деталі

<База MW, попередня та нова ревізії TP, коміт злиття, рушій, конфлікти та рішення.>

## Як перевірено

<Що підтверджено для поточного коміту, посилання на CI, що ще триває та сценарій ручної перевірки.>
```

Write each player item as a concrete outcome with a link, e.g. «Після завершення експедиції координати зникають з усіх її дисків. Диски інших експедицій зберігають координати. (v0idRift, [TP #1550](https://github.com/SpaceStationUA/Goob-Station/pull/1550))». Include media or a visual scenario and compatibility notes when relevant. Leave personal consent to the author. On an authorized PR update preserve human edits and refresh verification after CI. If requested, derive a short Discord draft from the reviewed player sections only. Posting requires explicit authorization.
