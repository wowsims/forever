# EV-0351: Mind Carver's proc rate, and raid bosses refuse slows on their casts

- Claim: Mind Carver (item 18396) procs Carved Mind 1302342 at 3.1 per minute on the cast time of the cast behind each
  landed harmful spell, at least 1.5 s, and a raid boss refuses a debuff's slow on casts while the spell's damage lands.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), the wearer streams on disk: 102 reports for the
  rate, and 1,221 for the slows. §Reports names the 10 with the most procs
- Game build: 1.60.1.71346 to 1.60.1.71619 for the rate, by report start: 71346 in 35 reports, 71427 in 31, 71542 in 19
  and 71619 in 17. The slows' builds are not recorded. The reports are other players', so the hotfix each ran on is not
  recorded
- Date: 2026-12-11 to 2026-12-28 for the rate. The slows' dates are not recorded
- Pull request: #1866

The game files state no rate and no ICD for the trigger 1302341.

## Rate

1. Run EV-0321 §Method on the item with a [-20, 100] ms window.
2. Leave out wand Shoot, which procs on none of 1,294 lone shots.
3. Take the runs from 2026-12-10 22:33 UTC on, as EV-0321 does for Galgann's Firehammer.
4. If the target is immune to Carved Mind, count it as a proc.

| Read as                       | Casters           | Casters' lone landings |
| ----------------------------- | ----------------- | ---------------------- |
| Procs per minute on cast time | 3.09 [3.00, 3.17] | 3.00 [2.86, 3.16]      |
| Flat chance per landing       | 8.1% [7.9, 8.4]   | 7.9% [7.6, 8.3]        |
| Procs / landings              | 5,845 / 71,744    | 2,506 / 31,698         |

| Class   | Wearers | Landings | Procs |  PPM |
| ------- | ------: | -------: | ----: | ---: |
| Mage    |      45 |   46,023 | 3,763 | 3.04 |
| Warlock |      34 |   25,721 | 2,082 | 3.18 |

- Rate: measured, as EV-0321 §Method defines it.
- Cast time: it fits better than a flat chance by 59.5 [33.4, 87.9] in log-likelihood.
- Landings without damage: they roll, though the tooltip names damaging spells. 80 of 1,063 lone curses and other such
  landings proc it (7.5%).
- Lone units that roll nothing: Ignite (0 of 3,015), Bane of Havoc's copies (2 of 1,108) and Hellfire Effect (0 of 205).
  The pulses of Blizzard and Rain of Fire roll nothing either (0 of 268).
- Area channels: Blizzard's cast rolls on each enemy as it lands. The sim prices that landing on 1 s (EV-0115).

## Slows on casts

Take up to 150 raid and 60 dungeon reports on disk for each spell, in the order of their codes. Count each time the
spell's debuff lands on a creature, and each damage event by its hit type. A raid boss is a boss of Hyjal Summit, Barrow
Deeps or Onyxia's Lair. Tell it by its creature id, since the logs hold names in several languages.

| Spell                            | What it does            | Raid bosses          | Dungeon bosses        | Other creatures          |
| -------------------------------- | ----------------------- | -------------------- | --------------------- | ------------------------ |
| Carved Mind 1302342              | slows casts             | 0 landed, 509 immune | 45 landed, 31 immune  | 852 landed, 76 immune    |
| Mind-numbing Poison III 11398    | slows casts             | 0 landed, 463 immune | 103 landed, 83 immune | 1,377 landed, 82 immune  |
| Brain Hacker 17148               | damage, slows casts     | 909 hits, 0 slows    | 229 hits, 107 slows   | 1,719 hits, 1,474 slows  |
| The Lobotomizer 1290950          | damage, slows casts     | 413 hits, 0 slows    | 189 hits, 68 slows    | 984 hits, 889 slows      |
| Fang of the Crystal Spider 17331 | slows attacks and casts | 1,078 landed         | 438 landed, 6 immune  | 3,195 landed, 128 immune |

- Raid bosses: no slow on casts lands in 2,294 chances. The damage of Brain Hacker and The Lobotomizer lands.
- Fang of the Crystal Spider: it lands on raid bosses. The logs do not show which of its slows they take.
- Dungeon bosses and other creatures: over every stream on disk, no creature that takes Carved Mind is ever immune to it.
  Some dungeon bosses and some raid adds are always immune.

The scripts are `spellfit.py`, `nodamage.py`, `immune.py` and `slows.py` in `requests/forever-mind-carver-1230` in the log
parser's folder.

## Reports

kZtfL8VMT1YyahGp; A1kgw9PzGxt3XnM4; cFVynaAW3pJ1bRDj; qtLKC7n9RV42Jk63; PLyYqtDnc2fHdCbV; Pj8fgALaTx7M2vBD;
mDcC61dgqbTYvyfN; DmbNtCrVMg3kYzLa; X3tzQF4h9gpNmn7H; YtaMHZ1dFLbKhJ3j.
