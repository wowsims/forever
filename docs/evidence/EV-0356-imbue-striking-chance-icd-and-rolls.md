# EV-0356: Imbue Striking's chance, its ICD, which hits roll it and where its missile flies

- Claim: Imbue Striking 1308935 rolls just under its stated 20%, with its stated 5 s ICD, on each enemy a harmful spell
  hits, and its missile flies only at the enemy of the mage's last Arcane Missiles channel, alive and in front of the
  mage
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), 528 mages in the 594 reports listed with
  their fights under §Reports, 448 of dungeons and 146 of raids
- Game build: 1.60.1.70862 to 1.60.1.71619 by report start, the reports of each build in §Builds. The reports are other
  players', so the hotfix each player ran is not recorded
- Date: 2026-11-10 to 2027-01-01
- Pull request: #1887, #1894, #1900

The game files state ProcChance 20, a 5 s ICD and the harmful-spell bit alone (0x10000) as the proc mask. The proc casts
Arcane Missile 1308937, a missile of 20 yd/s with a range of 30 yd, at a plain enemy target. Its class flags
(family 3, 0x200000) are those of the missiles an Arcane Missiles channel fires. No other spell in the sim's spell store
carries them. The scroll's tooltip reads "causing it to occasionally unleash an Arcane Missile at targets you damage with
a spell".

## Method

- Take the reports with Arcane Missile 1308937 in their ability list, and ask each for that spell's damage events.
- In dungeons keep the mages with 20 or more of them in a report.
- In raids keep two sets of mages. The first has 25 or more in the last two days' reports with at most 4 mages. The
  second is the 45 newest in each raid zone with 60 to 250.
- Fetch each mage's damage, misses and casts with `includeResources`. A cast then carries the mage's place and facing,
  and a hit the enemy's place. The facing runs clockwise, so the angle on the map is its negative.
- Two members can log one raid, so keep a mage's fight once. Drop a fight that overlaps a kept fight of the same mage in
  another report.
- The logs do not show whether the staff carries the imbue. So count a roll only between two landings of the mage's
  missile. One lands in the 10 minutes before it, the other 10 s to 10 minutes after it.
- The proc logs no cast, only its missile landing. Count a roll only 5.05 s or more after the last missile landed. Give
  it a missile that lands in the 1.7 s after it.
- Group the rolls less than 1.7 s apart into a burst of at most 2.5 s. Leave out a burst that holds a roll of Arcane
  Missiles, Blizzard, Counterspell or Polymorph.
- Fit one chance a roll to the bursts. A burst of n rolls procs with a chance of 1 - (1 - p)^n. The intervals are 95%
  likelihood intervals, and the Wilson 95% where the table says so.
- The channel's enemy is the target of the mage's last logged Arcane Missiles missile in the same fight. It is alive if
  the mage hits it again 2 s or more after the burst.
- Take the mage's facing from the nearest cast, up to 1.5 s away, and the enemy's place from the mage's nearest hit on
  it, up to 4 s away. Leave the missile itself out of those hits. The enemy is in front if it is under 90 degrees off the
  facing.

As a check, give every roll in these fights a made-up proc at 20%. Apply the ICD and the rule. The count then reads
20.1% [19.6, 20.6] in raids and 19.3% [18.3, 20.3] in dungeons.

## Where the missile flies

Of 40,779 missiles, 38,227 (93.7%) land on the enemy of the last logged channel. Another 2,323 (5.7%) land on the enemy
of a channel whose first missile logs only after the proc, since a channel's start logs nothing.

The other 229 (0.6%):

- 39 were in flight when a new channel began.
- 28 land on another copy of the same creature.
- 14 land on the enemy of an earlier channel in the fight.
- 148 land on an enemy of no logged channel. A channel stopped before its first missile logs nothing, so it would read
  this way.

| Enemies hit                                          |  Procs / rolls | Chance a roll      |
| ---------------------------------------------------- | -------------: | ------------------ |
| The channel's enemy alone, in front                  | 3,602 / 20,644 | 18.8% [18.3, 19.4] |
| The channel's enemy and others, it in front          |    660 / 6,510 | 18.2% [16.9, 19.6] |
| Others only, the channel's enemy in front            |    196 / 1,329 | 17.4% [15.3, 19.7] |
| Others, the channel's enemy behind                   |        6 / 959 | 0.6% [0.3, 1.2]    |
| Others only, the channel's enemy not hit again       |   239 / 72,955 | 0.3% [0.3, 0.4]    |
| Any, no Arcane Missiles channel yet in the fight     |    20 / 20,666 | 0.1% [0.1, 0.1]    |
| Any, the channel's enemy alive, its place not logged |    292 / 3,714 | 8.8% [7.9, 9.8]    |

| Angle from the mage's facing to the channel's enemy, others hit | Procs / rolls | Chance a roll      |
| --------------------------------------------------------------- | ------------: | ------------------ |
| Under 45 degrees                                                |   778 / 7,073 | 18.5% [17.3, 19.7] |
| 45 to 90 degrees                                                |      78 / 766 | 14.6% [11.7, 17.8] |
| 90 to 135 degrees                                               |       4 / 561 | 0.7% [0.2, 1.6]    |
| 135 to 180 degrees                                              |       2 / 398 | 0.5% [0.1, 1.5]    |

- Fights with no Arcane Missiles: 966 fights hold 34,996 hits that can roll and 16 procs. The mage has procs in fights
  before and after each.
- Left out of the table: bursts that hit the channel's enemy, which the mage does not hit again. They read 436 / 3,904
  alone and 160 / 2,111 with others. An enemy that dies before the missile lands logs no proc.
- The channel's enemy alone, behind the mage: 9 of 74 rolls proc. A mage has to face the enemy of a single-target cast,
  so these are readings taken while the mage turned.
- Distance, with the channel's enemy hit and in front: 19.6% under 10 yd, 19.0% from 10 and 18.7% from 20. It is 17.5%
  from 30 and 17.4% from 40. So the missile's range of 30 yd does not stop it.
- Cause: not known. In the game files only the class flags link the missile to Arcane Missiles.

## What rolls

Each row has the channel's enemy alive and in front. A burst holds one kind of spell.

| Spell                            |  Procs / rolls | Chance a roll      |
| -------------------------------- | -------------: | ------------------ |
| Arcane Blast                     |    635 / 3,470 | 18.7% [17.5, 20.0] |
| Fire Blast                       |    344 / 1,840 | 18.7% [17.0, 20.5] |
| Flamestrike, its impact          |    166 / 1,490 | 18.4% [15.9, 21.2] |
| Flamestrike, a ground tick       |       27 / 231 | 17.0% [11.6, 23.7] |
| Pyroblast                        |    256 / 1,386 | 18.5% [16.5, 20.5] |
| Arcane Explosion                 |    118 / 1,064 | 17.5% [14.7, 20.7] |
| Frostbolt                        |    172 / 1,047 | 16.5% [14.4, 18.8] |
| Arcane Wrath                     |      162 / 900 | 18.0% [15.6, 20.5] |
| Frost Nova                       |       61 / 617 | 15.1% [11.7, 19.0] |
| Fireball                         |      119 / 614 | 19.6% [16.6, 22.9] |
| Scorch                           |       25 / 201 | 12.7% [8.6, 17.7]  |
| Cone of Cold                     |        15 / 84 | 21.5% [12.9, 32.3] |
| Greater Cryoblast, from a scroll |        10 / 82 | 31.4% [14.8, 59.4] |
| Cryoblast, from a scroll         |         3 / 25 | 15.2% [4.0, 35.8]  |
| Ice Lance                        |         6 / 24 | 25.0% [10.8, 44.2] |
| Frostfire Bolt                   |         5 / 22 | 22.7% [8.9, 42.6]  |
| All of them                      | 4,458 / 28,483 | 18.7% [18.2, 19.2] |
| All of them, raid boss fights    | 3,240 / 20,994 | 18.7% [18.1, 19.2] |
| All of them, raid trash          |    263 / 1,720 | 17.6% [15.8, 19.6] |
| All of them, dungeons            |    955 / 5,769 | 19.1% [18.1, 20.2] |

These events are alone, with nothing else that can roll in the 1.7 s either side. The intervals are Wilson 95%. A
Blizzard cast takes a missile that lands in the 2.6 s after it. The start of a channel takes one that lands within
0.15 s of when its own is due. That is one missile interval before the first missile lands.

| Event                                         |       Procs | Rate               |
| --------------------------------------------- | ----------: | ------------------ |
| Start of a Missile Barrage channel            |   163 / 919 | 17.7% [15.4, 20.3] |
| Start of a channel with missiles 1 s apart    | 223 / 1,258 | 17.7% [15.7, 19.9] |
| Blizzard, its cast                            |    73 / 188 | 38.8% [32.2, 46.0] |
| Counterspell                                  |      8 / 48 | 16.7% [8.7, 29.6]  |
| Polymorph                                     |      1 / 43 | 2.3% [0.4, 12.1]   |
| Wand shot                                     |   1 / 3,517 | 0.0% [0.0, 0.2]    |
| Damage over time tick                         |   3 / 1,251 | 0.2% [0.1, 0.7]    |
| Ignite tick                                   |     1 / 934 | 0.1% [0.0, 0.6]    |
| Missed or resisted cast                       |     3 / 576 | 0.5% [0.2, 1.5]    |
| Damage from an item, an aura or the encounter |     0 / 466 | 0.0% [0.0, 0.8]    |
| White swing                                   |      0 / 79 | 0.0% [0.0, 4.6]    |
| Blizzard pulse                                |      0 / 29 | 0.0% [0.0, 11.7]   |

- The stated 20%: the count reads 18.7% where the check of the method reads 19.3% to 20.1%. A staff without the imbue
  between two procs would lower the count. So would a missile lost in flight, which logs nothing.
- Arcane Missiles: the start and each landed missile roll. With no roll in the 4.5 s before them, 36 of 45 Missile
  Barrage channels in raids proc, 80.0% [66.2, 89.1]. One roll each at 20% gives 72.0%, and the start alone gives 20%.
- Area spells: each enemy hit rolls. One roll for each enemy gives the same chance as a spell on one enemy.
- Blizzard: the cast rolls and the pulses do not. Its 38.8% is over one roll's 20%. The logs do not show how many
  enemies the cast rolls on.
- Polymorph: 43 casts are too few to tell a low chance from none.

## The ICD

- Of 36,417 gaps between two landings in a fight, 20 are under 4 s and 381 under 5 s. The two missiles' flights differ.
- A roll that finds no enemy for the missile still starts the ICD. The table takes Missile Barrage channels with no
  earlier channel's enemy alive, and counts the rolls in the 4.5 s before each.

| Rolls before the channel | Raids, channels that proc | Dungeons, channels that proc | 20% a roll, ICD used | 20% a roll, ICD not used |
| ------------------------ | ------------------------: | ---------------------------: | -------------------: | -----------------------: |
| 0                        |            36 / 45, 80.0% |             224 / 408, 54.9% |      72.0% and 67.9% |          71.7% and 68.1% |
| 1                        |          111 / 164, 67.7% |           882 / 1,786, 49.4% |      61.6% and 58.3% |          71.5% and 70.5% |
| 2 to 3                   |          356 / 620, 57.4% |         1,152 / 2,617, 44.0% |      54.3% and 50.9% |          72.5% and 71.2% |
| 4 or more                |            13 / 23, 56.5% |              59 / 130, 45.4% |      48.6% and 45.6% |          71.4% and 70.6% |

The two 20% columns give raids first and dungeons second. Dungeon channels proc less at every count, since a staff
without the imbue is not left out here.

## Damage

- Of 40,779 missiles 1,250 miss (3.1%), and 16.8% of the landed ones crit.
- The crits take the same crit damage bonus as Arcane Missiles. In the 290 logs with enough of both, the median crit is
  1.95 times a hit, against 1.98 for Arcane Missiles.

## Builds

The reports of builds 71427 and 71542 were not counted.

| Build | Reports | Channel's enemy in front           | No channel yet, or its enemy not hit again |
| ----- | ------: | ---------------------------------- | ------------------------------------------ |
| 70862 |       3 | 5 / 39, 20.0% [7.4, 40.6]          | 0 / 316, 0.0% [0.0, 0.6]                   |
| 70888 |       1 | 2 / 10, 24.5% [4.5, 60.0]          | 1 / 28, 3.6% [0.2, 14.7]                   |
| 70938 |      79 | 131 / 757, 20.0% [17.1, 23.2]      | 32 / 10,097, 0.3% [0.2, 0.4]               |
| 70959 |      57 | 151 / 862, 20.4% [17.6, 23.4]      | 15 / 7,838, 0.2% [0.1, 0.3]                |
| 71037 |      86 | 215 / 1,349, 19.2% [16.9, 21.5]    | 32 / 12,771, 0.2% [0.2, 0.3]               |
| 71091 |      13 | 18 / 125, 16.8% [10.5, 24.7]       | 10 / 1,690, 0.6% [0.3, 1.0]                |
| 71139 |     146 | 280 / 1,666, 18.9% [17.0, 20.9]    | 44 / 22,368, 0.2% [0.1, 0.3]               |
| 71309 |      51 | 128 / 790, 18.3% [15.6, 21.3]      | 19 / 6,968, 0.3% [0.2, 0.4]                |
| 71346 |      12 | 25 / 171, 16.1% [10.9, 22.4]       | 6 / 1,677, 0.4% [0.1, 0.7]                 |
| 71619 |     146 | 3,503 / 22,714, 18.6% [18.1, 19.1] | 100 / 29,868, 0.3% [0.3, 0.4]              |

## Examples

Each spell is the only one that can roll in the 1.7 s before its missile lands. The times are from the start of the
fight.

| Report           | Fight | Spell and the enemy it hits        | Time         | Last channel                       | Missile lands there |
| ---------------- | ----- | ---------------------------------- | ------------ | ---------------------------------- | ------------------- |
| nJ6pzjVGPrRFQ1Wa | 19    | Flamestrike on Steelbark Ancient   | 00:00:18.884 | Rotting Keeper, 5.4 s before       | 00:00:19.237        |
| Jza3nR6wKAGPVb49 | 12    | Fire Blast on Wind Totem           | 00:01:55.121 | Water Totem, 8.6 s before          | 00:01:55.501        |
| jw3a6dHcpyADRtGm | 50    | Arcane Blast on Wild Spirit        | 00:02:26.579 | Valdrus Blackthorne, 15.6 s before | 00:02:27.097        |
| 8Kn4vG6FzRMwfDAk | 1     | Arcane Blast on Onyxian Lair Guard | 00:05:00.051 | Onyxian Whelp, 23.5 s before       | 00:05:00.576        |
| mRwqZft1ckMnB7X4 | 49    | Arcane Blast on Elder Sendariel    | 00:02:14.265 | Baelin Ashleaf, 65.1 s before      | 00:02:14.813        |
| VHpabk7tNTwZAz3M | 37    | Arcane Blast on Druid of the Claw  | 00:05:23.077 | Elder Minderel, 3.4 s before       | 00:05:23.642        |
| NAYFXZ7gnpvVcBKq | 51    | Fire Blast on Wild Spirit          | 00:03:20.910 | Valdrus Blackthorne, 21.1 s before | 00:03:21.491        |

These fights have no Arcane Missiles and no proc, between fights of the same mage that have procs.

| Report           | Fight | Enemy             | Hits that can roll |
| ---------------- | ----- | ----------------- | -----------------: |
| j2BgWwnH7kPC4G6b | 47    | Council of Thorns |                756 |
| NAYFXZ7gnpvVcBKq | 48    | Council of Thorns |                452 |
| FdTAjfDXWya9Lp7b | 46    | Council of Thorns |                432 |
| 4R17zkJDw3hmcTf8 | 45    | Council of Thorns |                406 |

## Reports

Raids:

1YDXW3HGjvLRNcaV 8,10,48,50,54-58,60-61,63-65,67-68,70-76; 1bX8PKAvgLYt42mR
1-2,4-6,8-10,15-16,20-25,27-28,31,33,35-38,41-51,55-59,61-64,67-72; 1fdmNCVP39FaZhTg
2,4,9,12,14-16,18,20-21,23,25,27,33,35,37,43-44,48; 2FNr6hYLDpnJgT8M 27,31-32,34-37,39-42,44-49,51,53,56-62;
2G7Qn4NxMCbZ3KBt 1,3-4,6-7,9-10,12-13,15,18; 2dybkjMpvT1w93GJ 1; 2nX7AyMQgbkhcrp8 31-35,37,39,41,44,46,48-55,57-62,72;
3ByzgAWHGJbrFf8j 2-3,5-6,8; 3DaqgTzfmB8LdMVt 3,7,9,12-13,15-17,19,21-26,30-32,34-35,37-40,43-46,49-55,57-59;
3a14JhCZLKMAQmDW 26,28,30-32,34,36,39-40,42,44-52,57-58; 3p6DNjrP1qxGCLah
1-7,9,12,15,19,21,23-27,30,32,37-38,40,42-43,45-46,48,50-57; 3rVzjFKGgWXvMZJP
1,3-4,7,10,13,15-16,27,29-30,32,35,39,41-42,44,47-48,50,52,54,57-59,62-64; 3w2CaMcrzkW1K7XY
1,3,5,8,12,14,16-17,21,23-25,27-29,33,35-37,41,46-48,50; 43N6vkgJd1y7ZXrL
17,19,22-23,28-30,32,35,37,39-41,43-47,49,53-54,56; 4R17zkJDw3hmcTf8 1,3,5-10,13,15,18,21-27,31,34,37-38,40-42,46,48;
4VNvhpDX71qJGFBW 24; 6JrXaRYMtzPfWq3v 1; 6Qt4Zwqd8yfMz3V2 18,21-24,26-29,31-33,35-36,39-40,43,46,48-49,58-66;
6c8GvCkpJyw7XarK 1,5,10-12,14,16-17,19,21,23-24,26-27,31-32,34-37,39; 6hazFTAbyZxW79Cv
38-39,41-42,44,46-47,49-60,65-70,72; 6nY7AgRNyC98Dzpb 1-6,11,13-14,18,21-22,25,28-29,31,33,36-39,41,43; 6rxqKmzhJM2fNRVc
1,3-4,6-7,9-13,15,18,20-22,27-29,37-40,42,44-45,47,50-53; 7ZPKtYTQcbAkJaxm 5,8-10,12,14-25,27; 7cKLj8BYxAThVr6m
1,3,7,12,16-19,21,27-28,36-37,39,41-42,44,47,49,52-53,55-56,58,61-62,68,72-74; 8Kn4vG6FzRMwfDAk 1-2; 9q2PKr7Cwx6cdWLg
1-4,6-12,14,16,22,25,27-28,33-35,37-38,41,43-46,48,50-53,55-61; 9qJjFx1tVDMC3N2A 66-81; BZWNfmbhQFacd3y9
1,4-6,8,10-12,14,17,19,21-22,24,26,29-30,33-34,36,40-41; Bp8WJkywQgrL2tvn 26-27,29,31-33,35,37,40,42-44,48;
BpbyNGgrq2f7amZQ 1,3,6,8-10,14-15,20,22-25,30-31,33-34,36,38,40,42,44,46; BrvYf3kRg6yqtNpj 43,49,51-52; BthdKPR6xpVGCcQz
1-2; Bw7pL3Y8ZFbvX9Qt 1,4-5,7,10,12,18,23-24,27-30,32-35,38,40-42,46,48-50,52-56,58,60-61,63-66; CVqxD9mpcWBJR7Xw 51;
CdzjgAFTNr1KQJP7 1,4-5,9-15,18-22,24,26,28-29,33-37,39-40,43,46,48-54; CzFV834dK1w9mvRk
1,4,8,10,12,14,17,21,23,25,27,29,31,33,35-36; DXqVxwK2gLaC9WYf 2,5,8,11,13,17,20,25,28,30,32,36,40,42-43;
DhJM7X3LQ4cBafg8 1-7,9-15,17-19,32-47; DvBmkRrbG7Mfq98j 3-4,6-9,11-13,16,20-22,24-27,29,41-44,47-51,54-55;
F43CzLhHxgvXnf1k 56,58-59; FdTAjfDXWya9Lp7b 7,9-10,12-16,18-19,21,24-28,31-33,36,38-40,42-44,47-48; FmGPN3gVMqJ9w6KQ
1,3,7,14-18,20-21,23-24,28-29,32-34,36-38,42-43,45,47,50-51,53-56,58,60-63; GTNHfhMABFx6kDCV 1,6-12,18,21-22,31-33;
HArGBxnaXDfwTd1L 1,3-5,8-10,15,18,26,35,39-41; HDkR4LNvaCPVbFjW 4,11,13-14,16,19,22,27,30,32,34,36-38,41,45-48;
HXPqafD6wrgYdNkZ 1,3-4; HpAVk6rxD13y2LF4 1; Hpd7ThKAxfLcmqw8 2-8,10-13,15,19,22-28,31-32,34-35,37-38,40-43,45-58,60,63;
HqGM9Z4VX8dtAC1T 1,3-5,8-10,13-14,16,18,20,24-27,32,34-39,41-45,47,49-50,53-55; Hzjf6dKLrbnATmkG
2,4-5,10,13-16,20,22-23,25-27,29-39,41-47; JZfKPYcajbpDz9rM 1,3-5,9-12,14-16,21-22,24-31,33,37,39,41,44,46;
JaZkFtjmGLPw9q87 1,3-7,9,14,16,18,22,26,29,31-32,40; Jk9nV3GPDQWcgmFX 2-3; Jza3nR6wKAGPVb49
1,3-4,6,8-12,14-15,18,20,43-47,50,52-56; KpFCg97vRjqVQ1mf 9,17; KxkAHP4jNT6J2pL7
16-17,23-29,31-32,35,37-38,40-41,43,45-47,52; LKMXB2vxRd84Q6pn 53; MV3zadtWfwD9cBXQ
2,4,7,9-10,12-16,18-20,25-26,28-29,31,33,38; N3F1MKYxkz6BqALH 3; NAYFXZ7gnpvVcBKq
3,8,12,15,17,19-23,26-32,34,36,39-41,43-44,49,51,53-54,57; NFPYdrqzXhxyHV19
1,3-6,11,13,15-18,20-21,23-29,32-33,36,39,41-42,44-50; NTmQdtYwJL96gDzy 1-2; NY3VhDBFkn1agxRv
1-4,6,9-10,12-15,17-18,22-24,26-28,30,33-37,39-42,48-51,54-55,57-58,60-64,67; PL6JYCvDQVjKaq3h
1,3,6,13,16,18,22-26,30-31,34-38,40,43,46,49,51,53-54,56-57,59-60; QFZ9PVA8fjxbc6wp 5-6; QfAxB7Dv1jdKXpWR
1,3-7,9,12-14,16-18,20,83-94,96; QhDjHyVY3vKLxgMW 10-23,28,30-31; R3tnQLKDf6qXHTGg
24,26,28,30-31,33,35,38,40-41,44,47-51; R8qTwgXGQzZfhnPV
2-5,7-8,10,12,14-16,20,22,26-27,31-32,35,41-45,47-48,50-57,59,61-66; RGxTMrcKv3pgL1wV 3-6; RKhFQ46PCwMHN87q
1-2,7-8,13-17,19-22,26,29-30,32-33,35-36,40,42,44,46-50,52-54; RkF3BCcD98zH7pjA
2,4-5,9,11-12,14-15,17,21,33-34,36-37,40-41,44,46,50,52,54-55; THb9xJDdXytAvNQj 1,12,17,21-25,27-32,37-40;
TJYDLdCtnmbyAag6 1-4; TawpJCLNbRrXqQvF 8,11-12,14,16,19,21-22,26,29-35,37-38,40-41,45-46,48-49,52-53,56-58,60-61,63-69;
VHpabk7tNTwZAz3M 30-31,33-37,39,41-42,44-45; VfrXQ6JYm1pwNc78 1,3,5,7-11,13-16,19-27,29-31,33-34,36-39,41;
VgXwAaCjBLr2QDKh 3-4; Vw8XxtAqpGbNhY7r 20,26-30,32,34-36,38,43-44,46-47; XLc9xHgwCYfjZJmy
1-3,5,7,11,13,17-25,40-44,46,49-50,54,56-57,59-62; Xgp4qAVKdkcTf7G8 1,3-6,9,11-15,17,19,23-28,35,37,39,43,45-47,50,52;
XnAagBT1Wh6HNLRV 4-5,7,12,15,22,24,39-40,42-44,46-47,49-57,59,62-63; Y7VPT4MndctHa1yQ
2,4-6,8-14,16,18,21,23-24,26,28,30,32,35-37,41,45-51; ZDmFQHghbXnTNdvp 1,3,7-9,14,17,19,21,23-26,29-32,35,37-38,40;
ZMB7v1DVydkK6HaW 4,6-16,18-19,21-23,26,28,33,35,38,42-43; ZNamh93qVkRPncyx 5,7-9,11,15,17-19,21-23,26,29,64-66,72,79,81;
ZYmvpRbwC9XjnyWk 1-2,5,8-10,15,17-18; ZfrW1MV7wnv8JNqX 1,3-9,12,16-21,23,25,28,42-43,45-46; Zjym3KkQqPzJXCgW 1;
aAD8c6MxLh9tRBnY 10,15,22,38-39; aCKrYFGQHLhVdxZ1 3,6-8,11,14,17,19-21,23,25-27,29-31,33,35-43; aqNYwKk8jF47RAXb
1,3-5,7-14,19-21,23,34,37-39,41,43-45,47-48; b42AmLC37jvVRBzQ 1-2,4,6,8,10,12-14,16,18-19,23,28,31,33,39-40,42-45;
bw6xnJAFzaZq8fNR 5,7,10,12,16,19,21-23,28-30,32,41,43-44,46-52,54-57; cG1prFhmnWt387yZ
4,8-9,11-14,17,21,26,29-30,34-35,38-40,43-44,47,49,51,53; cjpQCx68vzNb72m3 1; dRV69fGtcTKQhMyq 1-9; fvFWDH1n2kyGmBgb
8,12-13,15,20-21,23-24,27-29,31-32,34,36,39,41,43,46; fzLtDRqN2xdk3jHc 5,8,10,12,14-20,22; gcFm6VYvnWDMTA8j 1-2;
ghATQXxGmRJa84by 19-20,23-24,28-29,32-33,36,38,42-44,46,48,50-51,54-55,63,65-67,69-70; gtW1PTDBbCjhMHJy 1;
hCfvyLMPAQ7rZmcX 1-3; j2BgWwnH7kPC4G6b 1,3,6,8,11-12,14,16-17,19,21,25,27-29,33,37,39-41,48,50; j4C3HRkctaQdLNDy 6,37;
jAPRa6rVGHZJ8wq1 22-24,29,34-35,37,39-41,43-49,51-53,55-56,58-62,64-65,67-80,82,84; jDhvBzb9TwFWym1N 40-42,45-46,48-54;
jH62LdnqagAx8bcJ 1,4-7; jMcZvyaHX8Qn7DKA 1-5,7-8,12-14,16-17,19-22,24-25,27,29-31,33-38,42-43; jpz3Mc7aRFnNHdAX
1,5,8-9,11-12,15-16,21,23,25,30,33-34,38,40,42-43; jw3a6dHcpyADRtGm
1,4-5,8,10-14,16,20,23,25-27,31-32,34,36-39,43,45-46,48,50,52-57; mAn7cRVarwTXkhYd 2,4,6,8,10,13-14,48-51,54-63;
mRwqZft1ckMnB7X4 17-20,24,28,30,33-34,36,38,40,49-59; mab3yXBgP9nM1hxW 4-5,7,11,13,15,17,20,22,24-27,31-46,48,50-52;
nJ6pzjVGPrRFQ1Wa 1-2,4,6-8,13-17,19-20,24,27-28,31-32,34-37,40-41,43-45,47-48; nQfPXB3KCm6JYvwj 1-2; nZQV7NcJYCmdaTt9
1,3,5-7,11,14-15,17,20-22,24,28,30,33,35,37,39,41-43; nqg94B7CyLXArjZt
6,9,12,14,17-18,26-29,32,37,39-42,44-48,50-51,54-60,62,64-67; nrwyhxLRCjQB6WFX 1-9,13-14,16-17; p4L9qdzKnWjMm8ak
3,5-6,9,14-15,18-25,27-28,30-31,33,36-39,42-43,45-50,52-53,55,58; pWGxRAaBz3mjKg7Z
1-7,10-14,16-17,22-23,25,28,31,34-36,38,42-47,49,51-59; pwGzb6TZxqkdM29H
3-9,13,15-16,20,24-28,30-31,33,35-36,38,40-43,46-48,50-53,55-65,67-68; q2AmvLBHfWP8gYhn
1,3-10,12,14-16,18,21,25-27,29-32,35-39,41,43-45,47-48,50-53; q8TyC4VcP2fpWHhv
1-4,19,23-24,26-27,34,37-38,40-41,43-46,65-66; qAjBzWd7T96Hr4Cy 1-2,5-6,10-13,16-17,21,24,26-27,31,33-34,36,39-41;
qLNHT21R3DhdfAwy 2-5,7,9-10,12,14-15,18,20; rjvbDNfBV82apyk3
3,6-12,14-15,19,21-22,24-25,27-28,31,33-35,37,39,42-43,45-49,54-56,63,65,67-72,75,78,82,85-88,90-97,102-112;
rtzQR2jwPy4pgkZF 1-3,5,7-8,13,46,48-50,52-53,55-58,60; tH6fK7ACr4nZkMq3
1,3-5,8-12,14,17,20-24,26,28-31,33-35,37-39,41-47; tzQx6ragpnmAGcb9
5-6,8,10-11,13,18-21,23,25,29,31-36,38,40-41,47,50-51,53,55; vRnzPNhCbT4BDxya
8,13,15,18,24-25,32-33,36,38-39,47,49,51,53; vVwDdAyg4XPfB7JG
1-3,5,7,10-11,14-15,18-20,22-23,26,28-29,31,33,35-38,40-41,43; vt4KXy3Wcdjfpwnq
3-4,7-13,15,20,22,24,26,29,31,34-36,40-41,43-44,47-50; wMAJ1dNhRv2qTnmB 15,18,20-21,23,26-29,32,34-35,37-39,53,55-57;
wMpJB8y6Gd9bkDPL 1,3,6-7,9,11-12,15,18,20,24-26,29,34,39,43-44,46-47,49-52,56-61,63,66-71,74,76-79,82-83;
wfNzRa47n6vXyPmg 1,3,8,22,24-25,29-34; x3zqHTprZd9GKaLA 3-4,6,9,14-15,17-18,21,23,25-29,31-33,35-44,46-50;
x8thF1P3gBQzkL9j 1; xVKqyGTkapwDANWd
1,3,5-6,8,10-12,14,16,20,23,26,29,31-33,36,38-40,42-45,47,49-52,57-59,61,63-64,67-69; xzvLQ2fdVX1ZmAKN 6-7;
y36Cqam7VNpHBLkg 2-4,6-11,13-18; yLkqXfFZJHxG6AMv 11,13-14,16-17,20-21,23-31,41-42,45-46,48,52,55,57-79;
yTR1cN7AzJjDGwHC 46-47,49,51-54,57-58,61-63,66-68,80,83-87,90; zBV2bTtxP8j46pJX 1,3,5-7,9-11,14-21,23-24,26-28,32-33;
zN3CG76T8WprjL2X 4; zvH3GypBmthnVgNr 1,3,6-8,10-13,16,18,23-25,27,30-33,36-39

Dungeons:

16QkTByWJ2v4chRH 1; 1AQJLpPmZ4FzyXft 1,3-4,6; 1B7xALryMTXV2FzP 1; 1Gg92cW6XBhkwYb4 1-2; 1KdGMmCwkZjzDBTF 8;
1RFfGAwPbL2hDKrN 1; 1RWyKkmwZFP2bx6a 2; 1v7rXCRqAWJwF89Z 1; 1zR6wGQAhCHJTYLM 1; 29PaGBD3HRfnT7zv 1; 2AxKTNv8j6BRmGrF 1;
2Bx3nKyHArVTdZC1 1,3-4; 2G64aBwYtf7DjpNR 1; 2GdRVNwx7vBpPh3A 1,3-4,6; 2RwtGkry3ABgpnCj 1; 2YjHXtRm6w94LnCd 1,4-5;
2gqnHkrxvLcp3tYG 1; 2jWCacXkvdP1AQ6G 1,3-8,10; 2p7HmCQvM6gKTYz9 1-2; 2zvVAfqphRNJHxdQ 1; 37J9ZcDhX1t8ywxB 1,3,7;
3DMd4Z9QcCJ2VT6Y 1; 3JWcvCD7ZVA8LRbB 1,4; 3L1qYnPjHTr7cfXA 1-2; 3MkD4fJzAr9QKVyT 1; 3RbxrTpgfZFt8GdY 1; 3ZbVkz6M4LKH8pxy
1; 3ZcFbTry9qahGNjx 1; 3p4Pq7cLYhKD2xN8 1; 3z47hngmBW8fraby 1,5; 436rTjRbcgA27Z91 6,8,10-11; 48VQ1rxamwhkWTyG 1-2;
49kgZ36jfGADhRwc 1,4,7; 4A3RY7ZqNgGfw1aj 1; 4DdkYLpjcxrtHhM1 1,4; 4J9Acz8gj1aBXK6y 1,4; 4LX9Dabq3ZJhGR6y 1,5-8;
4LXhGbcg8F3kYnJy 1,3; 4NVFKP9cgarCJmkf 9; 4bRALt21Z6rg9mHd 2-10; 4cnp7z13mM96Gtxb 1; 4h1WHz6pMGcnrvjN 1,3;
4mGavCLwMhdWF8NR 1; 4xD1ztgPHnjbfAJ3 1; 6G3dtKC2AwXD4fjM 1,3; 6JBAF3MLxC7n28pT 5; 6R7z2m3x9FAGJKDB
12,23,35,46,58,69,81,92,104,115,127,138,150,161,173; 6RKxArTMF38XptaY 1,6; 6bxR3caWhGLzdyN8 16,18,21,26;
6dLT2pmrwtRqkJKV 1,4; 6f4VvqWtw9B7xXYL 1,4; 6hP8Q74zKtNTkZBH 1-2; 6kmHt9Whp3rAz8qn 1; 6tQky2WGKjNT1Dg9 1;
6yVThPQrJzKNj7Bv 1,3,5-7; 79thcj6D2Ly1graw 1,5; 7AV1Px9LBbMTz8kj 1-2; 7DANwQCW3yJ9PpH4 1,3; 7FAfBjRM4tVmbxnY 1,3;
7LGwJjz8vc1ytQRZ 1,3-11,14-15; 7MF4tJ9Bq1ALV8Gk 1; 7NWDFCQ6bBTpGhvP 1; 7NqcJQvyKpCd3YAt 8,10-11,13; 7XJd39kgrvwyTmct 1;
7ZxcPNTjqvfzQHgX 1; 7ftgALDJwyqZdC8m 1; 7k3dWxyMJ8pBAvqf 1,3,9; 7n82gx49BrD1qwPF 1,6,9; 7x3ycAVKT9Ba4dMZ 1,6-7;
7yHBnf4r8cWk9VQ6 1,3; 83xBjRcyvPFbN69G 1; 8DNHZ9GaFrWw4pmq 3; 8Jqv7kF9WKhA2QC4 1,8-9; 8KgcPr9yHXvDmRjf
1,4-6,10-12,14-15,17; 8LhGN9fT4ZjFRJtq 1; 8NDfY79vABVxPJWj 1,3-5; 8Z1TNzMHLCXyGj7k 1; 8aDb1n9vfCNLYXJP 1;
8bTqwtL9kGdFV6Ba 1,4; 8cVFp91aH7Mv26AZ 1,4; 8h7XmTNCDK2dbBWQ 1-2,4; 8zW7KgCPV3ZFtBHN 1,5-7,12,14,16-17; 9GAVBJNWDbmZk7tq
1; 9GWyBvYNX1bKRJ6p 1; 9H72ZkdBGfhCy6P3 35; 9LnyaPjHVcpZ2C7z 1; 9MnACtPRVg4ZGxK1 1,4; 9PxCtXk1rap3JqGL 1;
9WGVfF3YHvPmRbdt 1,3,5-6,10,12,14-16; 9ZcCphv6nQ3wkd1P 1,3-9; 9g4R1A2YQxwGcfHV 1; 9hgx3k7Z12aXLt4M 1; 9vDHrGA2J1fwzq8Z
1; 9ybY86BfGZ3ahAxt 1-3; A2TQBqMLZJwxDj6a 1; AFZWTajkhBg62px7 11-13; APBKD3j6wYWG7xa4 3,5,7-8; ARgT3GzLQH7VBM2W 1;
AVJTwDqk1aK6FMZt 1,5,10; AZ2qXr4V3hYTdKgJ 1,3; Ay76HrMZFChPRwVa 1; B8YhdtQbP7pGLnqM 81,84-87,92,94,96-97,99-101;
BC7HDc1jV4bZhAmy 9; BLwWCA7Hg3Va9qdN 1; BkGMRAX4zv7Z8Vga 1; BpjTfZ8ryz4dn9bA 1,3-5,7-8; BywmTpWhLKrD4AGV
10,230,458,694,935,1178,1425,1678,1936,2195,2459,2723,2988,3245,3506,3750,4024,4302,4581,4831,5113,5396,5682,5940,6198,6487,6778,7070,7335,7601,7871,8142,8413,8684,8959,9236,9516,9801,10089,10377,10666,10956,11251,11546,11843,12141,12440,12740,13040,13346,13653,13994,14338,14685,15035;
BzQaJv2mpjyHDfNV 1,4; C4WrYmXHqb9TkzKh 1,5,8,10; CByqrmaW6D9g4xhT 1; CFyxNQqc932vRDkG 1,3,6-7; CGXFqgATBZdW1n7V 7,9-15;
CJrV8qpZL2Kyv9jQ 1,4; CNZ9JGFch2M3DbvX 1,3-4,8-10,12; CTdKgpcwFn6P7ZHh 1; Cmbn3tHvzfZ2Fg9A 6; CwDpKQxR6qzT82L7 1;
DHvLAnzTbRBmjMdX 3; Df9ZmQvM2Rz3hx4t 1-3; DfcML9Rj6x4zK31P 1-2; Dfq2nwC7QWJc418Z 1,3-4,6; Dg2Wq3XRzTQNL6FM 1;
DtCjTfLZzPyNB7aH 1-2; DtvJBz9W2aGZHpmb 1,4; FB9rXZG38zbkYVRH 1; FJ1Kw8AVnjkGfHgy 1; FJw7k6jyYa4pxGXR 1,4-5;
FMx73rVKWmz8qnBX 2; FVmtwxMRafvzCKXA 1; FYDP4GnaX9gKMyTm 1; FbkAhDQcP4KgpXGw 1; Fhng3XqzG94M6RJx 44; Fmda6xYp2c3BQZJ9 1;
FnTDMZ97G2LytKNb 1,3; FqXNLc9rWDCmVtnh 1; G3RJfg4BzmFxjbLH 1,3-7,9-10; G428r7YFXQjPVwcp 1,3-7; G72HnCqkLMYAQvc9 8,12;
GF4m6XZqfVcr3x82 2; GQ7rqymT1J83B2Pw 1,3; GThbgCWAkN74MBnd 1,4,6; GgMPjWyrVYZtzmB1 2,4,6-7,11; GhVtWLaAkc2XYy8C 3;
Gt3kTZwpcFd6LfMy 1; H1Pn4NGkAFdr6ZfM 1,8-9,11-16,18-19; H3wajFMt8m1G97Wb 1; H7TZwd9nAzqFYtR6 1; HRZQDvVmKAFqjxcg 1,3;
HT8X4vKDM6ZdQVGz 1-2,4; HdJZjAmDhqX6N48x 2,5; HgDdVqRj1YnBPw39 4; HmcPwG1Lr9D8bvQR 2,6-8,12; J2HaP4Fy7wcXRVtQ 1,3-4;
J613Y8qpAFH4xBMa 6,8; JKMTcCzQ4LrYAf8V 1,4,6,9; JQtzcPNykd2ZM81X 1; JTrLx3BjqDQy8VXK 1; Jx1Y7gVcA2fBtGwb
1,3-4,9-10,13-14,16; K2R3G8AvNpgHJ4Bt 2-3; K31wHYq4D8Pypjdf 1; KGCThn6HZqgWNFQ7 1; KM96qDPfZmzY3Ggn 1; KMDtzTwgVXrb7NZv
1,4-5; KNABnMQ61V4jkr3T 1; KWZaQjqPLJ7Ry8Gd 1; KdJAjMp64D1RayYk 1; KdvA1gjBqFwWrJPC 5,10; KnbcNJh9LVMQyYB8 12,14;
KrpFzavT3mkhZMGt 6; LDn9qdbaBjzAG1WZ 6; LDx93vcHQtrbBMCF 1-3; LP8jkvBgZhw6FxtK 1,10; LW1NQMFTh6RKXDfj 1,4,19-23;
LXZh3wYCJM4A8xfV 1,6; LcQXN9yptz86APMv 1-2,4; LmtNZ7K24rCyagRf 1,4,9,14,16,19-20,25; Ln1apW6g9MfcNHmz 1;
LyArhcBk6gxbMnRW 21,24-25; LyWmd9VFgcNX8aQw 1; MC2V1ByRzr4AqQK3 1; MCGv4fVc8nzRjLm1 1,3; MF6dTPfRVzGBCht1 2,5;
MHtFdYQ6JjkgxKPD 6; MqJFdTLDaVH9yWj7 34; N78xjtBVX3WTvKYn 1,3,5-6; NJ7f4qCnVpadMK1x 9-10; NMpBaKCP72zhcdWx 1;
NT2Zd8YGgcqjaVFC 104-105,107,110,113-115,117,120-124,128,131-132,136-137,139-141,143,146; NatJB3nZcb8F7zPm 1;
NgW2vZG9JXQKwR3y 1,19,37,55,73,91,130,152,174; NwJcQjqtMPgWpa6R 1; P38GTpq1RN6AYcLn 6; PD4HZ2TAB7MgwCht 6;
PHDbNhTqgGmwcdCr 4; PNxv369yb24Wt1JD 14; Pf3cnkKCtvVJ7dM4 1; Pgcm4bhDtdyzKV7H 3-11; PhMZ9RHcjQ4x8NGb 1; PnDRjdwb3JxpfFY4
1; PqAVBfHz49xZh3CJ 1; PqFpXZx4NQ2Mm81v 1,4; PrpZBKbqCQHRx1F7 1,3-4; PtYy7cZqd4WwDzAb 1; Px3hwLbnQR9B8YcG 1,5,7,10,12;
Py3gBx2Cr16jbkfa 3; QHP4zKFvjyk7rZhG 1,3; QVy6vDKjcCJHPFM3 1; QXnVMmpYC4R8Dw1A 1-2,4; QmCHxRYD9tbjLfW1 1;
Qp9NcjPxXL1YAB6F 1; Qv9XpDMwjqHPfZt6 1; QwmphLYJXT7GazMd 50; QyzHDmJFBktd7rKx 6-7,10-12; R3CDcTfm6bdNJrHx 1,3-7;
R7HfXnhk6Ldj9CNa 1; R7hzr8k4c1naBgwv 1; RJq8zX1xHdAw7aFh 1; RKb6gxTJN1DypGCV 4,6; RKfFHYaQr32CXk7P 1-5,7,9-10;
RNpnbZX1MCvj3GAa 4; RW1bcqrpYBj2L6y3 1; RfCYv4KF1qzgBnMc 8; RntdAZ9WGYv2gzwc 1,4,8; RpkqFDaLQn6bxwt8 9; T2ZX1cWaLhw3pDGV
9; T2pLrPgtzdkJ9hBY 1,4; T4JcyBPYg17Xjvpr 1-9; T9DWGh4cqmbv81fr 1; TDCny9HVYBAfqW4P 2; Tad4qwp7rAjBvx8f 1;
Tc1KPAk4mwVWXdpR 58; TdmKA42GXCDNpcRW 1,3,5-9,11-13,19-26,28-30; TvtbHnLdhPXqxNyF 1,3-7; V1b6xcMyJ4ngYrBq
1,4,9,11-12,14-15; V1rAM4acmG6PgCbT 1; VDHwC3fKyJ9bWBMx 1; VQ9cjWYDRqFHwTvn 1; Vf4FXPCGgmYtKd2L 3; VfT74mtMQWJHZdpK
1,3,5-10,12,14,17; VhT4dYJjwm1XHFRg 1-2; Vk876p1hMNjA4gCK 23,54,86; W3mjdgrG1JVkDKPn 6; W8rQqt71nT4PRGhK 1,5,8;
WCLd8AX1KagwvMPJ 4; WDx8PAh1XBmFcZfk 1; WMzDtk8ZGQYbRrqg 1; WQyfkJb1dPA3vpBX 3; WRTA2qB86w1HgJVv 2; WatgGk8RfH2phLMV 1;
WbtK7Rd2ryBPYCgJ 5,7-9; WvMm39P2bFyYj7fD 10; X93jK7N6aALMpWnD 3; XDY1cNxLC4vGpftV 21; XDpzZk3qwrvQGc4g 1;
XFj9gBYHpD4TJ6P8 1,3-4; XTbAYcxH8zamF7VK 1; Xahqp2HFvDMWgjAY 1,3-8,10,13,19,22-26,28-31; XdNt3YhjvHGR8JgD 1;
XtCHg2bVLJakWxM1 1; Xzfr4JMt1d7jgTwm 1; YFM9pq1zGj8KR2Ca 1; YGRqJZz92X4r1Vhw 1-4,7; YLdrGB6ygJ3aqxkD
6,61,116,981,984,1059,1062,1144,1147,1157,1234,1237,1247,1325,1328,1338,1340-1341,1418,1421,1431,1433-1436,1498,1501,1511,1513-1516,1579,1582,1592,1594-1597,1679,1763,1847,1932,2017,2102,2188,2275,2362,2452,2543,2634;
YRGbkazB6ntPqH9L 1; YRrGAbT6a2LpJ37K 1,5; YXZ6hmtkJBKw8Tpr 1; YarytN342pGZKdQx 1; Yb6G7k2f1tmDHBAa 1,4; Z2dX1bYkNzJ6tgjv
2,4; ZBDKNFrbAqd7HW8g 1,3; ZNTWV2mYkcRqCJBP 1; ZcFaA1KDdnXxzRYB 1,4-5; Zcy89wDzYrPm1CvR 6; ZtxCvLQBpkY4njm1 9;
a7ZLGVTvcFbkJRH8 1-3,5-6,9,11; aF3Tc2G8ANK49n6x 1; aNxdhvDpHBR9LQtb 1; aTKbc8PAkrt6Rzyj 1; aYZtxk1f4bmhGdBw 1,4,6-8;
acx2pm6QFKt9X3hB 1; af34kAcjV6F1G2vx 1; akdBJX3CR7fn82Pw 1,3; amX4Qv9krV8AMDcZ 3; arN7jzx3AyFmv2f6 3-5; aty9G7VkWgTmRZxf
1,4; av98JZCfHQgBKNYL 1,5; axyrjt7XwKBAvP4Y 1; ayPAkCtT4nJhBqY2 1; b2qgKRCHD4jrQckt 1; b3HZGwtkr2C47vQm 1,3,5,10,12;
b3zdkDwL8PyXCBVQ 1; b4d9mwjFRMPnYpLv 1; b9xGzmYPRWNCQcXr 1; bTyFDg7zPQvxdahp 1-2; bZYaDzrFgKVLC8tn 26; baDFpcVtk4vPGhxn
1; bapW9RQhFLvJmgtn 1,3-4,10-11,14; bg6yJPjV89dQkKBn 1,3-4; bxQRqG49NyjpcWzn 4; bzJPypvAwBkXqL41 1; c7nwpNWJ6xb123XG 14;
cCLRN3XwmTdJDAa1 2; cJW9mkGhKjPBHVRN 1; cRNhxVaX6mkMC7KZ 9; cyDRQJFngd2fK9PL 1,3; dCGQ2MAJmp17wWNL 1; dDZGBTXh6L4g2Mp1
1,3-6,8-11,14,16; dGaV2kvYTPrBWFbA 1,3-6,9-10; dGhawD4rxCAH7bR2 1,8,16; dWNX12GnCxJvzjyB 7; dhNCj6JGLZYbF1H3 1;
dw1KPGaL2hMnvXkB 1,3-4,6-7,11; dwChg23RHJFm7bV1 1,3,5; f1gtyCMPmRjQ9GLb 1; f6QWYRBhmH8Zba2A 1; fAPNn9jb7JZzLhry 9,11;
fCtad468jDQKPzp2 1; fG6zktcyDQZMA3K2 1; fGLwA7YTKMk2tqRQ 1,4; fGpMPw4A3cjHB6qy 11; fJQTYPFLHv1gBWdn 1,3-6;
fPcZvNR3bd8k1whB 1; fgLaBRmybtYXrN8J 1,3; fj37qmZ9hbRzktFA 1; ft3QDzyFgH9Cqj7w 5-10; fv36tMAyxQYghqKJ 1;
gKT8jMnAzqrG1w9b 1; gjtVF3BJPD1HRqWC 1,3,5,10-11,14-15; gnb1RzNpad39HyjD 1; gt4mW9CN1KMa7THv 1; h4PwA9HTkvNZXfyr 1;
hG2rdnXg7Qbp4LVT 2; hJT3t8xBMb2py4Fq 1; hMLfVKwtTNP4BHX7 1,3; hRzbpMrDY3cgQX7n 1,3; hrVXpdmHW2tbYZfN 1; hrYR7JKqbFN46yz1
8,10-11,14; hvqbWBnLmQKAPVd2 1; jM3dtQ7vcGZ9fhWn 1; jPyGzgdwt24TRmBr 1; jQd4cfKz6tW3pLBa 1,3,5-7,9,11; jXTtGz93bNgwZM6p
1,3-4,7-8; jgHpzbRd827XqyvV 1,3,6; jrPWFdYfQNz3xG6C 18; jvRW4DBHmhzgZqYA 1,6,8-9,12; jwhV9F2qfypm17AM 29,31;
k2V1gXqxnQGMd4cA 1; kGZbm9pq2QB41Mgj 1; kPGmvDxN9CwL6cWQ 1,3-4; kQ3fMgtpyZdF2j8q 359; kTb7y8JWt2aKjpXM
3,5,7,9,11,13,15,17,19,21,23,25,27,29,31,33,35,37,39,41,43,45,47,49,51,53,55,57,59,61,63,65,67,69,71,73,75,78,81;
kmdcWhqbnz7VBw3A 7; ky1DLdPWq79jRHnG 4; mB7D2aMPKjfdzZYv 8; mDh1QrtjnT23YXHg 1,3-4,6; mPjnyzWkGFNwh2JQ 1;
mc8QrvxKg2MLAFpb 1; mqnZ7bkf3v86prGV 3,6; mrHzLhDPfayKp6Rc 1,3; mxrZg2zwKHCBvX96 1,3-4,7-8; n18w9Rp7YW3AMJP4 1;
nNFZ3Rc79WTL6MXj 5,7-10,14,16; nVhw4g31RzQkWaCm 1,3-7; nYHgB2LKbtFDWVGw 1,3-5,7-9,11; nZMP1DrV82fYzy3B 1;
nd6fKBCN9LT7jvAQ 1; nhC7APDzkJaLxXgv 1; nj3Q7NMyDWTCkz6f 1; ntQJxRY6NTz3BCV1 1-4,6,8,10,12,17; pKjcM12dLTnbgZFQ 1;
pQcYzVFLJH9ktBh4 1; pRD63PgLXkAqMn78 8; pdrCzAQ91HbtTJPL 1; ptBm1J24D7kYHaMx 1,5,7-8,29-30; q4xrRhnT2KVWJDLQ 1;
q6XCTjmKM2QLzwpr 1; q9Z8ptKXj4VJBnwx 41-42; qCbXQd9rmPTaR1vx 1; qLVpjytXZY6R1Jr2 1; qN9TwM4ZYkcBf8pK 1; qr2dZmkCtw7vB3LQ
1,3; qzb86YckjVAQLGaK 2; rADCtcX4JNf3pvMR 1; rTzVg1BxmZh6pFKC 1,4-8; rWRXNfPMFbg8HhYC 1; rjMPpLXcgH31NCWa 5;
rptgJLHGAMm8VX39 1; rtbRmx3ZF6JqVnMp 5; ryXdRqx3gQ2PCcGN 1; rypV9bXDzJ6ThtGQ 1,3-6,8-9,11-12,14,18-20,23-27;
t3JxVDzgHQ7Kb2jm 1; tBrdTwn9F31H4hMb 1; tC3PzKQb7qD9fh1Y 16; tCKTvJaYLF4P1gHz 2; tJB14fWzp3dF9xRN 1; tNVTcXhrMnWDQBbF 7;
tVP6r4Na2wfCTKH7 1,3,9,12; tbJ1HTgNVv2mMn6k 1,3; trhf4mwbY729a3Pp 1,3,12-13,15,17-22,24,26-27,31,34-37,39-43,45;
tvFX8r42w7Kg39nM 3; vGTRdWMxZYChHtzw 1; vN8w1XZnDCyqkzBb 1; vXBQrqj6dMJK3fw8 1; vjMdKT3NDyrAPwYf 1,3-7,9;
vkRtJhdfnVYrz9q8 1; vrq4B6m1nZ7yRpVG 1; w1pmh2GnAxkBHr9Q 4; w6ZX3LxzHjVPKnha 1; w7pg31PYHx2mra6Z 1-7; w9yTLfbdxvQgANhW
3; wDRV2yMk4h7GPgWq 3; wKVyC3pxQht4ZTXL 1-2; wLjRZnqyzMNDP176 1; wTbpPFNyZ6dXjBC8 1,5; wTqxjrZNCKYgn4zL 1;
wVnb4F9Z2KG3QtYL 4; wX2vTAqHz496LkZn 1; wYmr1kfWPpVz7jyZ 6,8-10; wdRgBVHMYcvX94fr 1; wmthR48VFHBgpbWz 3;
wzd1W7rVLFxqPfJ8 22,25,27-28,30; xDw6AQkgXhvrZz8t 2; xFCGzPZBL1MwaW8h 20; xgpW2VYkyQcmKGN9 1; y4aTKrZ8xg1b3z6h
1,3-7,10-12,15; y6kYARn4dpCKavZ8 1,5; y8znrP7GAKJTQgYw 23; yC1cg6WxdQvz9anP 1-8; yCAaZ2LP7wnJxp9F 1; yGWn8kFH2wbDrZag 3;
yLjkTYJft9DV2FGM 1; ybzmtahGdWBQfCkY 1; ycKZtfqvNPmxkzMH 4; ycbTwMrKVDGjFZX1 1,3-6,9-10,15; ygkbH2Nz9aZcYfPC 1;
yhfMbW8xPJn12QpL 1; z27CGvLWV4r9hQ86 8,11; z8b9dxDVyAqwrHtF 1; zCYy14B6MjqfQpZh 1-3; zDbPW6atn9T4AZhy 12;
zGh9pKBAZmkJXwL3 1; zHcqTfwVpjXDPKd3 1,3; zJy8XThH9DNqxmdR 1; zQ6hH3GATVNgBLWt 1,3,5-7; zgKhRvQ6yTndcb7w 1;
zk2GwXrTZbA43KRB 4,6,10-11; zrRkw2dZByPXgHcv 1,6-7; zwA49kx1JMcpaVq7 1-3
