# EV-0184: Masterwork Stormhammer's proc rate and its Chain Lightning

- Claim: Masterwork Stormhammer (item 12794) casts Chain Lightning (16921) at 1 proc per minute, priced on the weapon
  base speed (1.6) of each hit that rolls it and observed with paladins counted by EV-0155's and EV-0156's rolls, and the
  chain hits up to 3 targets, rolls each jump on its own from the spell's 105 to 145 at 70% a jump, crits for 1.5 times
  and has no cooldown.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports and fights listed below
- Game build: 1.60.1.70959 and 1.60.1.71037 by event time. Every region's version file named 70959 from 2026-11-18 21:17
  UTC and 71037 from 2026-11-20 18:23 UTC. The shaman's two runs and the first paladin run end by 2026-11-20 14:01 UTC,
  on 70959; the two runs in China start 27 and 95 minutes after the 71037 listing, on either build; the last run, on
  2026-11-22, is on 71037. The hotfix each player ran is not recorded. The first and last raidbots hotfix cache files of
  70959 (2026-11-17 15:47 and 2026-11-20 14:54 UTC) and the newest of 71037 (2026-11-22 18:07 UTC, 6,242 pushes) hold no
  record of a row of the item or of spell 16921, so no push moved these rows
- Date: 2026-11-19 to 2026-11-22
- Pull request: #1182
- Later count: the proc rate, §Count of the 2026-11-24 to 2026-12-14 reports

## Method

Count every player whose gear shows the mace. That gives 6 runs of 4 characters: 1 shaman (2 runs) and 3 paladins (4
runs). 2 runs are in Korea, 2 in the EU and 2 in China. All hold the mace in the main hand with a shield. Every gear
snapshot inside the 6 runs shows it. A fifth player deals the proc's damage in two more reports (8 damage lines) with no
gear snapshot of the mace. Leave that player out. No zone 3000 report read shows the mace or the spell before
2026-11-19.

The proc logs damage lines only, up to 3 a proc. Read a jump off the amount before the target's resistance and
absorbs:

- The first jump rolls 105 to 145.
- The second jump rolls 73.5 to 101.5.
- The third jump rolls 51.45 to 71.05.

The three ranges do not overlap. A line of the first range is one proc. Of the 249 procs, 11 have no first jump among
their damage lines:

- 5 start with a line on an immune target, which logs 186 to 340 ms before the jumps that land.
- 6 show later jumps alone.

Lines inside one proc are not in jump order. A third jump lands up to 900 ms after the first.

## Rate

- Count: §Count of the 2026-11-24 to 2026-12-14 reports

| Read                             | Wearers |  Procs | Rolling hits | PPM [95%]            |
| -------------------------------- | ------: | -----: | -----------: | -------------------- |
| All hits, paladins in (Rate)     |     189 | 10,171 |      372,863 | 1.023 [1.004, 1.041] |
| All hits, paladins out           |     129 |  5,604 |      200,008 | 1.051 [1.023, 1.078] |
| Paladins                         |      60 |  4,567 |      172,855 | 0.991 [0.959, 1.016] |
| Warriors                         |      68 |  3,093 |      112,536 | 1.031 [0.995, 1.067] |
| Rogues                           |      58 |  2,424 |       84,234 | 1.079 [1.038, 1.120] |
| Shamans                          |       3 |     87 |        3,239 | 1.007 [0.910, 1.109] |
| Runs with no off-hand weapon     |     103 |  6,387 |      239,836 | 0.999 [0.975, 1.019] |
| The same runs, paladins left out |      43 |  1,820 |       66,981 | 1.019 [0.983, 1.058] |

| Lone unit        | Window     | Wearers | Procs |  Units | PPM [95%]            |
| ---------------- | ---------- | ------: | ----: | -----: | -------------------- |
| One-hand white   | [-20, 433] |     102 |   366 | 16,357 | 0.839 [0.765, 0.916] |
| Specials         | [-20, 433] |     116 |   240 |  9,146 | 0.984 [0.860, 1.119] |
| Dual-wield white | [-20, 433] |      85 |   383 | 16,642 | 0.863 [0.773, 0.945] |
| One-hand white   | [-20, 400] |     102 |   380 | 17,344 | 0.822 [0.750, 0.893] |
| Specials         | [-20, 400] |     116 |   249 |  9,903 | 0.943 [0.818, 1.078] |
| One-hand white   | [-20, 859] |     101 |   203 |  8,068 | 0.944 [0.800, 1.081] |
| Specials         | [-20, 859] |      95 |   113 |  3,796 | 1.116 [0.889, 1.351] |

- Rate: all hits read 1.023 [1.004, 1.041] with paladins in, which rounds to 1.0. The read sits 0.002 under the 1.025
  edge.
- Credit window: Chain Lightning is a missile. Its first jump lands a median 167 ms after a lone hit. Read off 832 lone
  hits, the window is [-20, 433] at 500 ms isolation and [-20, 859] at 1,000 ms.
- Status: the rate is observed because the window ends past 400 ms. The other bars pass. On a 400 ms window cut short
  of the flight, the specials still overlap all hits. 189 wearers of four classes give the rate, and the interval lies
  within 2% of the read.
- Lone units: specials overlap all hits on every window. One-hand white reads under all hits at 433 and 400 ms, where
  the window cuts off the chain's flight, and overlaps them at 859 ms.
- Paladins: their read, 0.991 [0.959, 1.016], is apart from the other classes' 1.051 [1.023, 1.078]. The owner keeps
  them in this rate (owner ruling, 2026-12-14). With them left out it would be 1.05.
- Runs with no off-hand weapon: there the paladins overlap the 40 warriors and 3 shamans, and the pool reads 0.999
  [0.975, 1.019].
- Hands: main-hand runs read 1.001 [0.979, 1.021] and off-hand runs 1.050 [1.008, 1.088]. Off-hand rogues sit
  highest. They read 1.073 [1.029, 1.120] when white swings are split between the hands by damage, and 1.023 when split
  by the weapons' speeds.
- Paladin rule: paladins count by EV-0155's and EV-0156's rolls. A weapon where their rate reads apart from the other
  classes' leaves them out and says why (owner ruling, 2026-11-23). This mace is the exception the ruling of 2026-12-14
  makes.
- Damage lines: counting every line as a proc reads 2.09, about twice the rate.
- Kills: 43 of 5,758 killing hits have a first jump on the dead target. No correction is made for a chain lost with its
  dying target, so such a roll counts with no proc.
- Swap drop: before it, the read is 1.007. The drop takes out 158.8 active minutes, 1.6% of the hits, in 24 runs.
- Dates: from 2026-11-24 01:00 to 2026-11-25 01:15 UTC, before paladins count, the read is 1.165 on 63 procs of 2
  wearers. From 2026-11-25 01:15 it is 1.022 on 10,108 procs. The two overlap.
- Wearers: 60 paladins in 107 runs, 68 warriors in 110, 58 rogues in 101 and 3 shamans in 3, so 321 runs in 317
  reports. 186 runs hold the mace in the main hand, 133 in the off hand and 2 in both hands.

## The chain

Of the 530 damage lines, 423 hit, 92 crit, 14 meet an immune target and 1 misses. None is logged as a resist, in part or
in full. The 515 lines that deal damage are 238 first jumps, 163 second jumps and 114 third jumps. No line reads under
51, where a fourth jump would fall.

In the sim, each jump rolls on the spell hit table. The one miss shows that a jump can miss in the game. All four
wearers are level 60, by 51 talent points in every CombatantInfo. 512 lines are not immune and hit a mob of known
level. On them, the sim's table with the wearer's spell hit expects 0.4 to 0.7 misses. One is seen. Without that hit,
the table expects 7.3 to 10.4. One miss cannot tell the table from another small miss chance. So whether the game rolls
each jump on the spell hit table is not settled here.

In the sim, only melee and ranged hits cast the chain, so a jump never starts a new proc. Whether a jump can start a
new proc in the game is not settled here.

| Jump | Lines | Lowest | Highest | The row's range |
| ---- | ----: | -----: | ------: | --------------- |
| 1    |   238 |    105 |     153 | 105 to 145      |
| 2    |   163 |     73 |     102 | 73.5 to 101.5   |
| 3    |   114 |     51 |      72 | 51.45 to 71.05  |

Three first jumps read above 145: 146, and 148 and 153 on one mob. Each jump rolls on its own. Look at the procs with no
other proc within 2 s and one first and one second jump on record. They number 127. 12 of them have the second within 1
of 0.7 times the first. The second reads 0.53 to 0.94 times the first. A crit deals 1.5 times the amount. 88 of the 92
crits read 1.48 to 1.55 times the amount before the target.

Two procs start within 35 ms of each other four times, 0, 15, 31 and 32 ms apart, so the proc has no cooldown. The
pairs start:

- Off a white swing and its two Windfury Weapon hits.
- Off a white swing and its Seal of Righteousness hit.
- Off a white swing, its Seal of Fury hit and a Holy Strike.
- Off two white swings 38 ms apart with their Seal of Fury hits.

## Reports and fights

9H72ZkdBGfhCy6P3 65, 69; aRfyqH7A3t9bZXdm 4; mGzTNLp3CdYafHM8 2; WdbKG4RkmjxA7YV3 1; Z6kDfqLt9n38yY2a 1. The shaman's
runs are aRfyqH7A3t9bZXdm and Z6kDfqLt9n38yY2a. The player left out is in 2jL7TrZMxAR3khbt 198 and vc3myqk7DJdBjn14 32.

## Count of the 2026-11-24 to 2026-12-14 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000 and the raids of zones 3001 to 3003), 317 reports with a
  wearer from 2026-11-24 01:00 UTC on, in the EU and the US with one each in China, Korea and Taiwan; the ten with the
  most procs are FJ1zGmgyxRVQBa4L, hgyH7VYkCnftFwjz, waz6hqYWLBkxZ9Tg, 4FcRgKTmP197AGfx, B2D1dxp7vXhyYWbK,
  TwxcPmN3zHG916Rf, qAjxVKp3X7kPJtnD, Vkyv8g2PR3dnwj9J, 1QrkdAgPJB8XC2bH and 3RqcGPZJyWLfHDNj
- Game build: 1.60.1.71037 to 1.60.1.71346 by report date (71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25
  02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC in the US and the EU, 71309 from 2026-12-05 00:57 UTC, 71346 from
  2026-12-09 00:58 UTC), most reports on 71346; the hotfix each player ran is not recorded
- Date: 2026-11-24 to 2026-12-14
- Pull request: #1573

The count is EV-0136 §Count of the 2026-11-24 to 2026-12-14 reports, run on the mace with these additions:

- Read the procs off the damage lines by the jump ranges of §Method. Take a line of 104 or more, before the target's
  resistance and absorbs, as a first jump and so a proc. A line with no first jump from 1,000 ms before it to 700 ms
  after starts a proc of its own, at most one in 700 ms.
- Divide a warrior's line in Defensive Stance (71) by 0.9 before reading its jump. Without that, a warrior's first and
  second jumps overlap.
- If both hands show the mace, let every white swing roll. Abilities roll on the main hand, and Whirlwind, Shank and
  debuff landings on both hands.
- Split Whirlwind by spell id: 1680 rolls the main hand and 462891 the off hand.
- In place of the missile rule, leave out only the killed target's procs, from 20 ms before the kill to 50 ms after.
  Leave out a two-roll ability's procs on its own target up to 800 ms after it. Keep the hits.
- Credit the procs on [-20, 433]. All hits read the same on [-20, 400] and on [-20, 859].
