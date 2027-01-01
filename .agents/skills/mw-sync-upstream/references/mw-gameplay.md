# Check MW gameplay

Use the MW base and subsequent decisions from the maintainer to determine the intended behavior.
The examples below describe MW at PR #3. Check for new paths and changes to test names.
Update obsolete test expectations. Keep the behavior that each test must check.

## Lobby and characters

- Compare the preset IDs and voting filters. PR #3 had four presets for voting.
  They were `Blueshift`, `PirateGreenshift`, `Sandbox` and `SecretPlusHigh`.
- Check new presets, aliases, player limits and selection at low population.
- Check the selection rules for SecretPlus and Blueshift.
- Compare the species IDs. PR #3 had 22 species available at round start.
- Check character creation, saved profiles, the human fallback, rule overrides and equipment.
- Check that players cannot select Grey in the lobby.

See `GreySpeciesTest`, `ElfCantripLoadoutTest` and `NeocyteAntagFrameTest`.

## Roles and events

Check antagonist selection at round start, during the round and in events.
Check the corresponding guide entries.
`BasicAntagEventsTable` includes `ClosetSkeleton` and excludes `ButlerSpawn`.
See `CrewFeatureTest.StationEvents.cs`.

Ordinary mice cannot gnaw limbs. `ForumFixesTest` gives that ability to a mouse for the fixation scenario.

## Economy, voice and appearance

- Keep the Goobcoin shop and voice chat disabled.
- Keep the balance hidden in the lobby.
- Check purchases, rewards, objectives, commands, server defaults and build presets. See `UkrainianMenusTest`.
- Check Roboto Mono, the size of the custom marking editor, MW branding and lobby assets.
- Check Ukrainian rules, Discord links and translation IDs.

## Limits of the script

The script compares explicit YAML fields. It detects new duplicate Fluent keys within each file.
Check inherited values, C# defaults, runtime behavior and keys across files separately.
Review new selectors and prototype IDs even if the counts stay the same.

## Manual scenario for the PR

1. Open the lobby.
2. Check the voting options and species list.
3. Load a saved profile with an unavailable species.
4. Check that the character becomes human.
5. Check the shop, balance and voice controls.

Add a scenario for the change with the greatest risk. Identify each step that still needs a check.
