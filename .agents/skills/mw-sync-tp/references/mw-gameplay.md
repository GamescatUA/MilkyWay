# MW behavior to protect

Use the pinned MW base and subsequent intentional MW decisions as the source of truth. These examples come from MW PR #3. Check renamed tests and new upstream paths. Update stale TP expectations while preserving meaningful coverage.

| Area | Expected behavior and review |
| --- | --- |
| Lobby | Four votable presets at PR #3 were Blueshift, PirateGreenshift, Sandbox and SecretPlusHigh. Compare IDs and voting filters. Review new presets, aliases, player limits, low population, SecretPlus and Blueshift selection. |
| Characters | 22 round-start species at PR #3. Inspect character creation, saved profiles, fallback to human, rule overrides and loadouts. Grey stays unavailable. Check GreySpeciesTest, ElfCantripLoadoutTest and NeocyteAntagFrameTest. |
| Antagonists | Trace round start, midround and event pools plus guide entries. BasicAntagEventsTable includes ClosetSkeleton and excludes ButlerSpawn. See CrewFeatureTest.StationEvents.cs. |
| Economy and voice | Keep Goobcoin shop and voice chat disabled and lobby balance hidden. Check purchase, reward, objective and command paths plus server defaults and build presets. See UkrainianMenusTest. |
| Mice | Ordinary mice lack limb gnawing. ForumFixesTest explicitly grants the capability for the fixation scenario. |
| Presentation | Review Roboto Mono, custom marking editor sizing, MW branding and lobby assets, Ukrainian rules, Discord links and translation IDs. |

The helper compares explicit YAML fields and detects new within-file Fluent duplicates. It cannot prove runtime behavior, inheritance, cross-file locale resolution or C# defaults. Check new selectors and changed prototype definitions separately. Review new IDs even when counts stay constant.

Smoke scenario for the PR: open the lobby, inspect voting and species choices, load an unavailable saved species and verify fallback, then check shop, balance and voice visibility. Add a scenario for the highest-risk incoming change. Mark unexecuted steps clearly.
