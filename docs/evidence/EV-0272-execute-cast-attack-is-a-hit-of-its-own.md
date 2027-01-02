# EV-0272: Execute's cast attack is a hit of its own

- Claim: Execute's cast makes an attack of its own that always lands and deals no damage, beside its damage 20647. A
  landed Execute casts Iceblade Hacker's every-hit damage 1298414 once, off the damage, and an avoided one casts none.
  A landed Execute rolls Windfury Totem and Weaponmaster (Sword) on both. Weaponmaster's 200 ms ICD keeps the two rolls
  to one extra attack. The cast attack never opens Overpower and leaves Old Guard Retaliator's crit for the damage.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), warrior streams on disk. Old Guard Retaliator: every
  stream on disk with the item, 7 reports with an Execute after a killing blow (§Reports). Overpower: 1,500 warrior
  streams drawn at random from the reports after hotfix push 114313 that hold an Overpower, too many to list
- Game build: not recorded. The Overpower reports start after hotfix push 114313. The hotfix each player ran is not
  recorded
- Date: Old Guard Retaliator 2026-11-22 to 2026-11-30; Overpower 2026-11-21 to 2026-12-04
- Pull request: #1437
- Later count: Iceblade Hacker, §Count of the 2026-12-08 to 2026-12-09 reports
- Later count: Weaponmaster, §Count of the 2026-12-09 to 2027-01-02 reports

In the game files the cast rows (20662 at rank 5) carry a dummy and a trigger and no damage effect. They carry Suppress
Weapon Procs since hotfix push 114313 (EV-0155). The damage 20647 carries Not a Proc and no Suppress Weapon Procs.

## Iceblade Hacker

- Count: §Count of the 2026-12-08 to 2026-12-09 reports

The cast attack deals no damage, and EV-0195 has 1298414 answer no such special. A rolled equip proc, which a special
that deals no damage rarely rolls, rolls once per Execute (EV-0155).

## Overpower

The cast attack logs no outcome of its own. Windfury Totem says it always lands. An Execute whose damage is avoided
rolls the totem at a landed special's chance. The count is 272 against 263.7 for one roll (EV-0002 §Count of the
2026-11-21 to 2026-12-09 reports). A cast attack avoided as often as a special would read about 6% lower.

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

- Count: §Count of the 2026-12-09 to 2027-01-02 reports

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
- Pull request: #1486

For Iceblade Hacker, count as EV-0195 §Count of the 2026-12-08 to 2026-12-09 reports counts. An Execute cast 20662
takes its damage 20647 as its own hit.

| Execute 20662          | Casts |   0 |   1 | 2 or more | Background |
| ---------------------- | ----: | --: | --: | --------: | ---------: |
| Damage landed, no kill |   222 |  22 | 200 |         0 |       0.18 |
| Damage avoided         |     8 |   8 |   0 |         0 |       0.25 |

- Iceblade Hacker: 200 of the 222 landed Executes show one 1298414, and none shows two. None of the 8 avoided
  Executes shows it.
- Windfury Totem rolls twice on a landed Execute in the same reports (EV-0002 §Count of the 2026-11-21 to
  2026-12-09 reports).
- Warblade of Caer Darrow and Dreadfrost Saber were not counted.

## Count of the 2026-12-09 to 2027-01-02 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the warrior streams on disk with a sword in the main
  hand that log the extra attack 1257049, 191 warriors with an Execute in 284 reports, too many to list
- Game build: 1.60.1.71346 to 1.60.1.71619 by report start: 71427 from 2026-12-14 18:41 UTC, 71542 from 2026-12-18
  00:58 UTC and 71619 from 2026-12-22 22:02 UTC. Every report starts after the hotfix of 2026-12-08 at about 21:00 UTC.
  The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-09 to 2027-01-02
- Pull request: #1909

### Method

Take each warrior's own events in the fights whose gear puts a sword in the main hand. If fights of one player overlap
in time, keep the one with the most events. Two players often upload the same run.

An extra attack 1257049 belongs to a hit when it logs 25 ms before to 25 ms after it. Count a hit only when all of
these hold:

- The warrior deals no damage in the 150 ms before it, periodic damage left out.
- No special or proc of the warrior deals damage in the 40 ms after it.
- The warrior has no more white swings in the 40 ms after it than extra attacks.
- No extra attack of another source logs within 60 ms of it.

Leave out killing blows. Keep the warriors with 50 or more white swings that meet these conditions. At least 2% of those
swings have to bring an extra attack, which leaves out the warriors without the talent.

Take each warrior's rate q from its own landed specials (50 or more): Mortal Strike, Heroic Strike, Bloodthirst,
Overpower, Hamstring, Whirlwind, Victory Rush, Slam and Spearing Strike. Leave white swings out of q, since a granted
swing that logs in the same millisecond passes for a hit of its own. The rate predicts q an Execute for one roll and
1 − (1 − q)^2 for two. Take the interval from 2,000 draws of whole warriors.

### Rolls

| Execute | Casts | Extra attacks | One roll | Two rolls | Over one roll [95%] |
| ------- | ----: | ------------: | -------: | --------: | ------------------- |
| Landed  | 6,921 |           589 |    288.0 |     562.8 | 2.05 [1.87, 2.22]   |
| Avoided |   716 |            34 |     30.8 |      60.2 | 1.10 [0.74, 1.48]   |

- Landed Execute: it rolls twice, which predicts 1.95 times one roll.
- Mortal Strike alone as q: a landed Execute reads 2.25 [2.03, 2.48] times one roll, above the 1.95 of two rolls.
  Mortal Strike's own rate reads lower, 3.8% against 4.2% for the specials together, weighted by each warrior's
  Executes.
- Avoided Execute: it rolls once, off the cast attack. The other specials, avoided, show an extra attack on 6 of 6,773.

### ICD

The game files state a 200 ms ICD on 12281, the proc that grants the extra attack 1257049.

Take every landed hit by its time since the warrior's last extra attack. Leave out the white swing that extra attack
grants. Count the hits with an extra attack of their own. Leave out a report that logs more than 2% of the warrior's
hits several times.

| Time since the last extra attack |  Hits | With an extra attack | Share |
| -------------------------------- | ----: | -------------------: | ----: |
| 25 to 174 ms                     | 4,838 |                    0 |  0.0% |
| 175 to 199 ms                    |   228 |                    5 |  2.2% |
| 200 to 999 ms                    | 5,988 |                  386 |  6.4% |

- ICD: the closest two of 17,893 extra attacks log 191 ms apart, which fits 200 ms and the log's own spread.
- Share from 200 ms on: it reads above the talent's 5%, since an extra attack counts for every hit within 25 ms of it.
  The 386 hits share 277 extra attacks, 4.6% of the hits.
- Execute: take the landed Executes with no other damage of the warrior in the 150 ms before. None of these 13,646
  brings two extra attacks, where two free rolls would give about 24.
