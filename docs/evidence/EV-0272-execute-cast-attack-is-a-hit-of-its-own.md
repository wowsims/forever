# EV-0272: Execute's cast attack is a hit of its own

- Claim: Execute's cast makes an attack of its own that always lands and deals no damage, beside its damage 20647. A
  landed Execute casts Iceblade Hacker's every-hit damage 1298414 once, off the damage, and an avoided one casts none.
  A landed Execute rolls Windfury Totem and Weaponmaster (Sword) on both. The cast attack never opens Overpower and
  leaves Old Guard Retaliator's crit for the damage.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), warrior streams on disk. Weaponmaster: the warrior
  streams on disk with a sword in the main hand that log the extra attack 1257049, 201 warriors, too many to list. Old
  Guard Retaliator: every stream on disk with the item, 7 reports with an Execute after a killing blow (§Reports).
  Overpower: 1,500 warrior streams drawn at random from the reports after hotfix push 114313 that hold an Overpower,
  too many to list
- Game build: not recorded. The Overpower reports start after hotfix push 114313. The hotfix each player ran is not
  recorded
- Date: Weaponmaster 2026-11-07 to 2026-12-02; Old Guard Retaliator 2026-11-22 to 2026-11-30; Overpower 2026-11-21 to
  2026-12-04
- Pull request: #1437
- Later count: Iceblade Hacker, §Count of the 2026-12-08 to 2026-12-09 reports

In the game files the cast rows (20662 at rank 5) carry a dummy and a trigger and no damage effect. They carry Suppress
Weapon Procs since hotfix push 114313 (EV-0155). The damage 20647 carries Not a Proc and no Suppress Weapon Procs.

## Iceblade Hacker

- Count: §Count of the 2026-12-08 to 2026-12-09 reports

The cast attack deals no damage, and EV-0195 has 1298414 answer no such special. A rolled equip proc, which a special
that deals no damage rarely rolls, rolls once per Execute (EV-0155).

## Overpower

The cast attack logs no outcome of its own. Windfury Totem says it always lands. An Execute whose damage is avoided
rolls the totem at a landed special's chance. The count is 269 against 259.7 for one roll (EV-0002 §Count of the
2026-11-21 to 2026-12-04 reports). A cast attack avoided as often as a special would read about 6% lower.

For the Overpower count, take each cast within 10 s of an Overpower of the warrior. The casts are Execute, Mortal
Strike, Heroic Strike, Slam, Bloodthirst, Sunder Armor and Hamstring. Count a cast only when none of its own logged hits
was dodged. No window may be open in the 5 s before it. Tally the Overpowers cast within 3 s after it. Leave out those
that a logged dodge of the warrior or a Bloodthrill gain (1289681, EV-0056) explains.

| Cast          | Casts | Overpowers no event explains |
| ------------- | ----: | ---------------------------: |
| Execute       | 8,573 |                            0 |
| Mortal Strike | 5,457 |                            0 |
| Heroic Strike | 3,579 |                            0 |
| Bloodthirst   | 5,515 |                            0 |
| Sunder Armor  | 2,726 |                            0 |
| Hamstring     | 1,787 |                            0 |
| Slam          |   102 |                            0 |

Overpower answers about one in five dodged white swings in the same streams. A cast attack dodged at a melee special's
rate, about 5%, and answered as often would leave about 90 after Execute.

## Weaponmaster

An extra attack 1257049 belongs to a hit when it logs 25 ms before to 25 ms after it. Count a hit only when both of
these hold:

- The warrior has no melee event in the 40 ms before it.
- The warrior has no more white swings in the 40 ms after it than extra attacks.

Take each warrior's Mortal Strike rate q from its own landed Mortal Strikes (20 or more). The rate predicts q a landed
Execute for one roll and 1 − (1 − q)^2 for two.

| Execute | Casts | Extra attacks | One roll | Two rolls |
| ------- | ----: | ------------: | -------: | --------: |
| Landed  | 9,076 |           758 |    417.2 |     810.8 |
| Avoided |   597 |            26 |     26.9 |      52.3 |

A landed Execute rolls twice, and an avoided one rolls once, off the cast attack.

## Old Guard Retaliator

The wearer's first hit on another target after its own killing blow crits 0.609 of the time (726 hits). All its other
hits crit 0.162 of the time (31,431). An Execute in that place crit 13 times of 14 landed (3 more were immune), so
the cast attack does not use the crit.

## Reports

Old Guard Retaliator: A6xvK1zmrWLcFPpX 2; TndRkm9YK7XpjP1B 3; VHtPYrMa8xCRcvdW 1; dx7W4bVK8aqRZrQB 1;
jqMzKCVw2pQDNYrh 1, 2; kL7chzHqxmZPtd14 1; kpMx7HTQGZKb62Xc 2, 5.

## Count of the 2026-12-08 to 2026-12-09 reports

- Sources: the streams of EV-0195 §Count of the 2026-12-08 to 2026-12-09 reports
- Game build: 1.60.1.71309 and 1.60.1.71346 by report date, after the hotfix of 2026-12-08 at about 21:00 UTC; whether
  each player relogged is not recorded
- Date: casts from 2026-12-08 21:00 UTC to 2026-12-09 05:00 UTC
- Pull request: not recorded

For Iceblade Hacker, count as EV-0195 §Count of the 2026-12-08 to 2026-12-09 reports counts. An Execute cast 20662
takes its damage 20647 as its own hit.

| Execute 20662          | Casts |   0 |   1 | 2 or more | Background |
| ---------------------- | ----: | --: | --: | --------: | ---------: |
| Damage landed, no kill |   222 |  22 | 200 |         0 |       0.18 |
| Damage avoided         |     8 |   8 |   0 |         0 |       0.25 |

- Iceblade Hacker: 200 of the 222 landed Executes show one 1298414, and none shows two. None of the 8 avoided
  Executes shows it.
- Windfury Totem still rolls twice on a landed Execute in the same reports (EV-0002 §Count of the 2026-12-08 to
  2026-12-09 reports).
- Warblade of Caer Darrow and Dreadfrost Saber were not counted.
