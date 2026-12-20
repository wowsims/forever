# EV-0179: Barovian Family Sword's proc rate and its heal

- Claim: Barovian Family Sword (item 14541) casts Siphon Health (18652) at 1.9 procs per minute, priced on the weapon
  base speed (2.1) of each hit that rolls it, with paladins counted by EV-0155's and EV-0156's rolls. The drain goes on
  with every proc, with no hit roll, its ticks crit at the class base spell crit for 150%, and each tick heals the wearer
  through Siphon Health (18653) for the 49 the drain's row states, whatever the tick dealt; the heal crits on a roll of
  its own.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights listed below
- Game build: Warcraft Logs reports 1.60.1.70938 to 1.60.1.71037 by report date (70938 from 2026-11-13 01:36 UTC, 70959
  from 2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23 UTC); the hotfix each player ran is not recorded. The last
  raidbots hotfix cache file of each of the three builds (the newest from 2026-11-22 03:29 UTC, 6,241 pushes) holds two
  pushes with a record of the item or of its two spells: 112758, the drain's `SpellName` and `Spell` rows, out by
  2026-10-30, and 16791757, the item's `Item`, `ItemSparse` and `ItemSearchName` rows, out by 2026-11-11. Both are in
  all three files, so no push moved these rows between the first run and the last
- Date: 2026-11-14 to 2026-11-22
- Pull request: #1174
- Later count: the drain's hit table and its ticks' crits, §Count of the 2026-11-10 to 2026-12-19 reports

## Method

Sample every player whose gear shows the sword or who casts Siphon Health in a report. That is 15 runs of 12 characters.
They are 11 paladins (13 runs) and 1 warrior (2 runs), 11 runs in the US and 4 in the EU. Count once a run that two more
reports hold again. One holds it whole and one only its last 48 minutes. Leave out two reports with one proc each.

A proc is an application or a refresh of the drain by the wearer. Both log at the millisecond of the hit that cast it.
Of the 1,816 in the 15 runs, 1,689 log at the same millisecond, 116 one later and 11 further off or with no hit near.

A unit is the wearer's hits on the melee table at one millisecond on one target. Give a proc to the unit at its
millisecond on its target.

Count only units strictly between the first and last proc of a stretch. A stretch is a wearer's procs with no gear
snapshot of another main hand between them. The longest run with no proc is 102 units. Treat a unit with a killing blow
as no roll, as in EV-0153.

Of the 1,816 procs, 1,772 are in the rate. Three groups are outside it:

- The 32 that open or close one of the 16 stretches.
- The 2 on the 351 killing-blow units.
- The 10 with no melee-table hit at their millisecond.

Count a white swing, a seal's hit, Holy Strike and a Windfury Totem hit as one roll each. Count a melee ability as one
roll too. Count Judgement of Command as two rolls. Count Execute as two rolls in these warrior runs of 2026-11-17.

The two-roll hits stay in the count. Without the units that hold only a Judgement of Command or an Execute (528 rolls,
35 procs), the chance is 1,737 of 25,838. That is the same 6.72%. Every run starts after the hotfix of the Judgement
rows on 2026-11-13.

A lone white swing is a white swing with no other melee-table hit of the wearer within 100 ms. It needs no roll table
and checks the rate.

Pair each drain tick with the heal the wearer logs as Siphon Health 18653 within 5 ms of it.

## Rates

| Count                          | Runs | Procs |  Rolls | Chance per roll | PPM [95%]         |
| ------------------------------ | ---: | ----: | -----: | --------------: | ----------------- |
| All rolls, both classes (Rate) |   15 | 1,772 | 26,366 |           6.72% | 1.92 [1.84, 2.01] |
| All rolls, paladins            |   13 | 1,594 | 23,534 |           6.77% | 1.94 [1.85, 2.03] |
| All rolls, the warrior         |    2 |   178 |  2,832 |           6.29% | 1.80 [1.56, 2.07] |
| Lone white swings, both        |   15 |   142 |  2,122 |           6.69% | 1.91 [1.63, 2.24] |
| Lone white swings, paladins    |   13 |    75 |  1,109 |           6.76% | 1.93 [1.55, 2.40] |
| Lone white swings, the warrior |    2 |    67 |  1,013 |           6.61% | 1.89 [1.50, 2.38] |

The intervals are Wilson intervals on the chance. Across the 15 runs the chance per roll gives a chi-square of 20.3 on
14 degrees of freedom. The paladins' lone white swings read the warrior's chance. The paladins' roll count agrees with
both, so the paladins are in the rate (owner ruling, 2026-11-22). Every wearer swings at the sword's 2.1 s, so these
logs cannot tell procs per minute from a flat chance per hit.

By what a unit holds, the units of one hit:

| Class   | Unit                  | Units | Procs | Chance |
| ------- | --------------------- | ----: | ----: | -----: |
| Paladin | white swing           | 8,235 |   528 |  6.41% |
| Paladin | Seal of Righteousness | 5,652 |   396 |  7.01% |
| Paladin | Holy Strike           | 1,851 |   142 |  7.67% |
| Paladin | Seal of Fury          |   578 |    42 |  7.27% |
| Paladin | Windfury Totem hit    |   550 |    43 |  7.82% |
| Paladin | Judgement of Command  |   178 |    25 | 14.04% |
| Warrior | white swing           | 1,268 |    86 |  6.78% |
| Warrior | Whirlwind             |   512 |    30 |  5.86% |
| Warrior | Windfury Totem hit    |   151 |     8 |  5.30% |
| Warrior | Execute               |    86 |    10 | 11.63% |

No unit of one roll holds two procs.

## The drain and the heal

No application misses or is resisted, on bosses and on other mobs alike. Every damage line of the drain that is not a
tick is an immune line.

- Count: §Count of the 2026-11-10 to 2026-12-19 reports

If a proc lands on a target that carries the drain, the proc refreshes the drain. The 5 s start again. The next tick
comes 1 s after the refresh (333 of 358 first ticks after a refresh, to the nearest 100 ms). An application that runs
its 5 s with no refresh ticks 5 times (635 of 649).

Of 5,956 ticks, 5,917 have a heal beside them.

- Heal amount: the heal reads 49 on 4,959 and 73 or 74, a crit of 1.5 times, on 921.
- Reduced heals: the other 37 read a quarter or a half of those, under a debuff on healing taken. 7 of them are crits.
- Tick amount: the heal does not follow the tick. 1,875 heals sit beside a tick that reads something other than 49.
  1,869 of them read 49, 73 or 74.
- Empty ticks: a tick that deals nothing still heals. All 28 such ticks, 16 absorbed and 12 on an immune target, have
  their heal.

Crits of the heal:

- Paladins: the heals crit on 881 of 5,298.
- Warrior: the heals crit on 47 of 619.

The tick crits at the class base spell crit, well under these rates, so the heal and the tick do not roll one chance.
Which chance the heal rolls is not measured. The sim rolls it on the wearer's spell crit.

- Count: §Count of the 2026-11-10 to 2026-12-19 reports

Before the target's resistance and absorbs, the tick's amount is 49 on 4,376 of the 5,751 ticks that neither crit nor
met an immune target. On the others, the amount moves with the mob. All but 26 of them read 48 or 50 through 54. The
26 read an amount outside 48 to 54. They read 24 on 9 ticks, 25 on 7, 44 on 7, and 45, 47 and 61 on 1 each.

- Mobs: one spawn reads one amount or two that differ by 1. 5 of 981 spawns read three, 49, 50 and 51.
- Bosses: most read 49 only.
    - Rend, The Beast and General Drakkisath: these level 62 bosses read 50 to 54.
    - Gandling, Rattlegore and Malicia: they read 49 and 50.
    - Halycon and Gizrul: they read 51 and 52 in the warrior's run aYyJ9hdFwXKgDk16, and 49 in the paladins' runs.

The same boss reads other amounts in other runs, so the mob's level alone does not set the amount. What moves it is not
measured. The sim ticks the row's 49.

## Reports and fights

2ca9MDYtNRHWP74j 22; aYyJ9hdFwXKgDk16 1, 6; DfmZ1A8HwytVKJPx 2; HTKhZkgwam7PLC16 5-7; J38xbrFytgM9p1LT 4-5;
KMR8X9qNQDY4rcF7 1; NXMZV9xjvWpB7GtP 57, 59-65, 67, 69-77, 79-82, 84-94, 96; pG8TNJwybLPYWmxF 2; qbtZdThvBCXVcfAW 11-14;
RFGVCxDvb8mf2dPT 1; Vtb8Qkyr7A1zpCKw 57, 60; WfKv2TphtRrzNA3d 9; XytmY8TQFjpC7fKP 1, 5; yKRFZQN9CXDw1rYG 7, 10, 13-14,
16; zDxgMqR83J2dXkWF 1-2. The warrior's runs are aYyJ9hdFwXKgDk16 and RFGVCxDvb8mf2dPT.

## Count of the 2026-11-10 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000, 3002 and 3003), every event of Siphon Health 18652 in
  the event streams of the log parser's store on 2026-12-20. Reports: 9zG6dAyHKZJLchnj; DvxhG2MaRg416XCj;
  hmAPHV2NCDZ7brMg; JMVD3LbHzmxP1hCf; LA64NzrhV2jamKHG; m4DNjd6HaTKv92xp; mRK8xY96HMpN2ynh; rB9tzhmRJvTnjKgf;
  rvRJnxmDBQNAcWbZ; rYpLvh2jPZNDxBQw; T6cV2d8xXGMrWBCQ; tBnwZ8mDc4K3ANW1; TNL4RGkQZdqwnBrb; xgMKtPbBYCAw7QZj;
  YLMWaXG7A3984g6f; zhPbYBykpdCa3gKn
- Game build: 1.60.1.71139 to 1.60.1.71542 by report start. The reports are other players', so the hotfix each player
  ran is not recorded
- Date: reports starting 2026-12-01 00:12 to 2026-12-18 09:12 UTC
- Pull request: not recorded

Count the drain's applications, ticks and crits as EV-0326 §Method counts them. For the crit size, divide each crit by
the median plain tick of the same wearer on the same target instance.

| Class   | Players | Ticks | Crits | Rate  | Wilson 95%   | Expected, base | Expected, base and Intellect | Expected, wearer's spell crit |
| ------- | ------: | ----: | ----: | ----- | ------------ | -------------: | ---------------------------: | ----------------------------: |
| Paladin |      11 | 6,130 |   219 | 3.57% | [3.14, 4.07] |          214.6 |                        467.1 |                       1,114.3 |
| Warrior |       1 |   285 |     0 | 0.00% | [0.00, 1.33] |            0.0 |                          0.0 |                          50.5 |

- Hit table: 1,491 applications and 457 refreshes take no miss or resist line, against 14.2 expected misses. The drain's
  5 damage lines that are not ticks are immune lines. 6 ticks met an immune target. No tick misses, against 84.6
  expected.
- Tick crits: the paladins' ticks crit at their 3.5% class base spell crit. Neither Intellect nor the wearer's spell crit
  raises it.
- Crit size: 73 crits against the median plain tick on the same target read a median of 1.500 (p10 1.490, p90 1.516).
