# EV-0272: Execute's cast attack is a hit of its own

- Claim: Execute's cast makes an attack of its own that always lands and deals no damage, beside its damage 20647. A
  landed Execute casts Iceblade Hacker's 1298414 twice, once off each, and an Execute whose damage is avoided still
  casts it once. The cast attack never opens Overpower.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), warrior streams on disk. Iceblade Hacker: the first 60
  wearer streams of the item in the local index, in the fights whose gear lists it in the main hand, 14 reports with an
  Execute (§Reports). Overpower: 1,500 warrior streams drawn at random from the reports after hotfix push 114313 that
  hold an Overpower, too many to list
- Game build: not recorded. The Iceblade Hacker reports start after hotfix push 114399, the Overpower reports after
  hotfix push 114313. The hotfix each player ran is not recorded
- Date: Iceblade Hacker 2026-11-27 to 2026-12-02; Overpower 2026-11-21 to 2026-12-04
- Pull request: not recorded

In the game files the cast rows (20662 at rank 5) carry a dummy and a trigger and no damage effect, and Suppress Weapon
Procs since hotfix push 114313 (EV-0155). The damage 20647 carries Not a Proc and no Suppress Weapon Procs.

## Iceblade Hacker

A trigger is a damage event of the wearer: Execute's 20647, Heroic Strike's 11567 and Bloodthirst's 23894. A killing
blow (an event with overkill) is left out, since the Frost damage on a dead target never logs. The count is the
wearer's 1298414 damage events on the same target 300 to 560 ms after the trigger (the Frost damage's 0.4 s travel);
the background is the same window 1 s later. Landed is a hit, crit, block, blocked crit or glance.

The cast's attack lands and deals no damage, and EV-0195 has Iceblade Hacker's 1298414 answer such a special. A rolled
equip proc, which a special that deals no damage rarely rolls, rolls once per Execute (EV-0155).

Triggers by the number of Frost damage events in the window, then the background.

| Trigger                | n     | 0   | 1     | 2   | 3   | Background 0 / 1 / 2 / 3 |
| ---------------------- | ----- | --- | ----- | --- | --- | ------------------------ |
| Execute, landed        | 159   | 27  | 2     | 81  | 49  | 149 / 10 / 0 / 0         |
| Execute, avoided       | 10    | 1   | 7     | 1   | 1   | 10 / 0 / 0 / 0           |
| Heroic Strike, landed  | 3,217 | 188 | 2,523 | 469 | 37  | 2,946 / 256 / 14 / 1     |
| Heroic Strike, avoided | 238   | 220 | 17    | 1   | 0   | 212 / 23 / 3 / 0         |
| Bloodthirst, landed    | 1,824 | 15  | 1,424 | 381 | 4   | 1,600 / 220 / 4 / 0      |

130 of the 132 landed Executes that show any Frost damage show two or more, where a landed Heroic Strike or
Bloodthirst shows one, with a white swing's in the window now and then. The landed Executes with none are not explained
by these counts.

## Overpower

The cast attack logs no outcome of its own. A cast that could miss, be dodged or be parried would leave a landed
Execute with one 1298414 now and then; §Iceblade Hacker counts 2 of 132.

The Overpower count takes each cast of Execute, Mortal Strike, Heroic Strike, Slam, Bloodthirst, Sunder Armor and
Hamstring within 10 s of an Overpower of the warrior, whose own logged hits were not dodged and with no window open
from the 5 s before. It counts the Overpowers cast within 3 s after it that no logged dodge of the warrior and no
Bloodthrill gain (1289681, EV-0056) explains.

| Cast          | Casts | Overpowers no event explains |
| ------------- | ----: | ---------------------------: |
| Execute       | 8,573 |                            0 |
| Mortal Strike | 5,457 |                            0 |
| Heroic Strike | 3,579 |                            0 |
| Bloodthirst   | 5,515 |                            0 |
| Sunder Armor  | 2,726 |                            0 |
| Hamstring     | 1,787 |                            0 |
| Slam          |   102 |                            0 |

A cast attack dodged at a melee special's rate, about 5%, and answered by Overpower as often as a dodged white swing is
in the same streams, about one in five, would leave about 90 after Execute.

## Reports

Iceblade Hacker: 1Jwgx7A9cHWDZh6R 1; 1yW89mkYCdGHL3Rh 2; 2Gf4v9gxCVqTjDZA 7; 2wyBNkmTADHcJFf6 3; 31tYyXdPGrkhW6qH 2,
17; 3PnyVtNRJfK6bMLX 3; 4Jn91hqZWmzYKAF2 3; 4xtnpNT2qBLrgh6w 1; 6ZvyNJA7r2DVtGbz 1; 6nBq8rYNVcwJ9bHx 1;
7nZAbHw4TfyL1rD9 2; 7pfaRYrJAwz8tvB4 2; 8fhXAcD9gCQqMPzw 8, 17, 22; 9mCw4vx3BcQ8g2ha 1.
