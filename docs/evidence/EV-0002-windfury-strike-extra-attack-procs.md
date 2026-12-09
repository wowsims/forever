# EV-0002: Windfury Totem hits after the 2026-11-14 hotfix

- Claim: after the 2026-11-14 02:00 UTC hotfix a Windfury Totem hit takes armor and the 100 ms cooldown, and
  extra attack procs and the Seals of Command, Fury, Righteousness and Wisdom proc off it; an Execute rolls the totem from
  its cast attack, whether its damage lands or not, and again from its landed damage; Sweeping Strikes' copied hit 12723 never rolls it and its normalized hit
  26654 rolls it once.
- Sources: Warcraft Logs reports uploaded after the 2026-11-14 02:00 UTC hotfix; report codes not recorded
- Game build: not recorded
- Date: 2026-11-14
- Pull request: #1012
- Later count: Windfury Totem Rank 3's attack power, §Count of the 2026-12-05 logs
- Later count: Execute, §Count of the 2026-11-21 to 2026-12-04 reports
- Later count: Execute after the 2026-12-08 hotfix, §Count of the 2026-12-08 to 2026-12-09 reports

Count only clean Windfury hits. A hit is clean when the parent hit has no grant of its own and nothing else happens
within 150 ms. Count each child in its own measured lag window. On parents with no Windfury hit, the same window expects
0.3 grants. Parents that cannot proc the item themselves still show grants after their Windfury hit:

- Thrash Blade: 5 of 91 against 1 of 2,993.
- Hand of Justice: 2 of 84 against 0 of 1,867.

One protection warrior's raw logs from before the hotfix read Thrash Blade 1 of 264.
The Windfury hit rolls weapon procs before the hotfix as well, from when it logs in its own damage line (about
2026-11-13 18:10 UTC, EV-0128).

Count the extra attack procs below per clean Windfury hit against per white swing. The white rates of Thrash Blade and
Hack and Slash mix both hands' swings and drop the swings whose granted swing was avoided. So their rates read low. Per
main-hand hit, the Windfury hit procs Thrash Blade and Hack and Slash at the white chance (EV-0128).

| Proc                 | Off the Windfury hit | Rate | White rate                            |
| -------------------- | -------------------- | ---- | ------------------------------------- |
| Hack and Slash       | 60 of 2,208          | 2.7% | 1.5%                                  |
| Thrash Blade         | 30 of 1,003          | 3.0% | 1.3%, or 2.5% with no off-hand weapon |
| Sword Specialization | 8 of 198             | 4.0% | 4.8%                                  |
| Hand of Justice      | 4 of 272             | 1.5% | 1.8%                                  |

Count paladin seals the same way:

| Seal                  | Off the Windfury hit | White swings   |
| --------------------- | -------------------- | -------------- |
| Seal of Command       | 29 of 136            | 2,055 of 7,096 |
| Seal of Fury          | 88 of 97             | 5,036 of 5,657 |
| Seal of Righteousness | 32 of 38             | 1,503 of 1,948 |
| Seal of Wisdom        | 23 of 47             | 1,173 of 2,721 |

Seal of Command also read 24 of 101 when the parent hit had not procced it. Seal of Light was not measured. Seal of
Light and Seal of Wisdom hear melee abilities through their rows, the Windfury hit among them. Echo of Command off the
Totem hit read 0 of 64 (white swings 2,663 of 3,921). A Windfury hit, then Seal of Command, then a Windfury hit read 0
of 29, which the 100 ms cooldown blocks.

Sweeping Strikes, per landed or cast hit:

| Reading                             | Measured  | Expected                              |
| ----------------------------------- | --------- | ------------------------------------- |
| Sweeping Strikes' copied hit 12723  | 0 of 490  | never                                 |
| Whirlwinds with a 26654, one struck | 63 of 119 | 44.8 if it never rolled, 56.5 if once |

Ranks 1 and 2 add no attack power, as EV-0008 reads it. Rank 3's hit adds 246 attack power.

- Count: §Count of the 2026-12-05 logs

Of the triggered hits that carry Not a Proc:

- The Seal of Command hit, Judgement of Command and Retaliation roll the totem at about a white swing's chance.
- Windfury Weapon hits never roll the totem (EV-0008, §Count of the 2026-11-25 to 2026-11-27 reports).

- The Windfury hit takes armor as a white hit does, rolls the weapon special's table of miss, dodge, parry and crit, and
  never glances.

## Count of the 2026-12-05 logs

- Sources: combat log with StatLedger and ThreatLog, a Tauren feral druid at level 60 in a Stratholme group, 18:46 to
  20:56 CET
- Game build: 1.60.1.71309, after the 2026-12-05 tuning hotfix (live about 05:10 UTC), logged in after it
- Date: 2026-12-05
- Pull request: #1426

Run EV-0268 §Method.

| Reading                                         | Hits fitting                                                                                    |
| ----------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| Windfury Totem Rank 3 hit 10610, Cat Form       | +246 attack power on 220 of 220; with no extra attack power 55 of 220; any X in [240, 252] fits |
| Windfury Totem Rank 3 hit 10610, Dire Bear Form | +246 attack power on 88 of 88; with no extra attack power 19 of 88; any X in [244, 252] fits    |

## Count of the 2026-11-21 to 2026-12-04 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), 1,500 warrior streams on disk drawn at random from the
  1,383 reports after hotfix push 114313 that hold an Overpower (EV-0272), too many to list
- Game build: not recorded; every report starts after hotfix push 114313 (2026-11-20 23:47 UTC), and the hotfix each
  player ran is not recorded
- Date: 2026-11-21 to 2026-12-04
- Pull request: #1437

A parent is an Execute's damage 20647 or a landed Mortal Strike, Bloodthirst or Heroic Strike of the warrior. Count
parents standing alone and under the totem as in EV-0008 §Count of the 2026-11-14 to 2026-12-02 reports. A parent procs
when a Windfury Totem hit logs up to 110 ms after it. Leave out a killing blow, since no totem hit lands on a dead
target. Take each warrior's chance q from its own landed Mortal Strikes, Bloodthirsts and Heroic Strikes (20 or more).
One roll predicts q. Two rolls predict 1 − (1 − q)^2.

| Parent                   | Parents | Procs | One roll | Two rolls |
| ------------------------ | ------: | ----: | -------: | --------: |
| Execute, damage landed   |  15,433 | 5,196 |  2,702.8 |   4,896.9 |
| Execute, damage avoided  |   1,522 |   269 |    259.7 |     471.4 |
| Mortal Strike and others |  43,727 | 7,685 |          |           |

The cast attack rolls the totem on every Execute at a landed special's chance, so it always lands, and the landed
damage rolls it again.

## Count of the 2026-12-08 to 2026-12-09 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the streams of EV-0195 §Count of the 2026-12-08 to
  2026-12-09 reports, 125 warriors with Iceblade Hacker in the main hand
- Game build: 1.60.1.71309 and 1.60.1.71346 by report date, after the hotfix of 2026-12-08 at about 21:00 UTC; whether
  each player relogged is not recorded
- Date: parents from 2026-12-08 21:00 UTC to 2026-12-09 05:00 UTC
- Pull request: not recorded

Count as §Count of the 2026-11-21 to 2026-12-04 reports counts.

| Parent                  | Parents | Procs | One roll | Two rolls |
| ----------------------- | ------: | ----: | -------: | --------: |
| Execute, damage landed  |     152 |    53 |     27.3 |      49.4 |
| Execute, damage avoided |      23 |     3 |      4.0 |       7.2 |

The hotfix that took Execute's cast attack away from Iceblade Hacker (EV-0195) left the totem's two rolls.
