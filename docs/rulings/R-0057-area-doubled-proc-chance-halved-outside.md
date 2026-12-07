# R-0057: A ProcChance column twice the tooltip's chance is the chance in the tooltip's area, halved elsewhere

- Skill: wowsims-procs
- Code: `sim/common/forever/items_trinkets.go`, `halvedOutside`, The Lion Horn of Stormwind 14557 and Uther's Strength
  11302
- Pull request: #1089
- Evidence: not needed: the game files state it

An item proc can meet both of these conditions:

- Its tooltip doubles its chance in an area.
- Its ProcChance column holds twice the chance the tooltip states.

Such a proc rolls the whole column in an encounter in one of the areas, and half of it in any other encounter.

- The Lion Horn of Stormwind's 20847 holds 10, which its tooltip prints as `${$h/2}%`, 5%, doubled in Strongholds and
  Cities.
- Uther's Strength's 8397 holds 4 and states the 2% on its first effect, doubled in Wasteland and Haunted areas.

The sim fixes the encounter's areas for the run, so the trigger takes its chance when the trigger is built. The stats
sheet lists the item's doubling under each area.

If a proc's stated rate is the chance outside the area, the proc keeps that rate and doubles it in the area instead.
Darkmoon Card: Heroism's entry rate is its rate anywhere, twice that in Strongholds and Cities.

The owner ruled it for The Lion Horn of Stormwind on 2026-11-17 in #1089. Uther's Strength follows the ruling (#1255).
