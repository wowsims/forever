# EV-0286: Abysswalker Greathammer's Light in the Dark rate and damage

- Claim: Abysswalker Greathammer (280206) procs Light in the Dark (1307940) at about 1.7 PPM on paladins' landed melee hits priced at 3.6 s, and an Undead or a Demon takes no more damage from it than another target.
- Sources: Warcraft Logs reports on forever.warcraftlogs.com, seven paladins with the hammer and one with two procs of it. The rates table names the counted fights.
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the hotfix each player ran is not recorded.
- Date: fights from 2026-12-10 01:17 UTC to 08:46 UTC.
- Pull request: not recorded

Light in the Dark states 168 Holy damage with a variance of 0.2, no coefficient and no proc row. Its second effect holds the 3 of the tooltip's "Deals 3 times as much damage to Undead and Demons". The hammer is a two-hander, so no hand split enters the count.

## Method

Take each wearer's damage events of the fights below. One wearer is a paladin on a target that cannot die, over 37 minutes of white swings in two fights under Seal of Light. The other six are Retribution paladins on one kill of Kathris the Haunted each, found through that boss's rankings filtered to the hammer.

- Count each landed melee hit as one roll, priced at the weapon's 3.6 s. The hits are white swings, Holy Strike, Seal of Command strikes (20424), Seal of Righteousness hits (25713), Judgement of Command's damage (20966) and Windfury Totem hits. Judgement of Command rolls once in these reports (EV-0155).
- Leave out periodic ticks and every hit of a spell on the magic or ranged table.
- Leave out killing blows. The wearers' rolls hold four, none with a proc.
- Count a proc as a damage event of Light in the Dark, a missed one included. Every proc logs within 1 ms of a counted roll.
- Read the rate as procs divided by the sum of 3.6 s / 60 over every counted roll. Draw the interval as the Wilson interval of the chance per roll.
- Read the damage off `unmitigatedAmount`, which holds the caster's modifiers and none of the target's.
- If the same paladin's Exorcism (10314) or Holy Wrath (10318) hits a target, count it as Undead or Demon. Both spells hit only those two creature types.

## Rates

| Report and fights    | Rolls | White swings | Procs | Missed | Crit |  PPM |
| -------------------- | ----: | -----------: | ----: | -----: | ---: | ---: |
| Lr8KCfwyTW2mBqtn 1-2 |   723 |          722 |    77 |      0 |   15 | 1.78 |
| cD6fXHwAnN23BjtC 30  |   171 |           53 |    26 |      1 |    5 | 2.53 |
| CF2PdR34XqArZvTG 26  |   182 |           56 |    21 |      0 |    4 | 1.92 |
| anJw8pkZRrXFTz6L 47  |   181 |           52 |    16 |      0 |    4 | 1.47 |
| zTnH3k2cMbCPhatr 36  |   120 |           39 |    12 |      0 |    6 | 1.67 |
| PNaVHZfq8WQyx7nF 32  |   120 |           38 |     9 |      1 |    0 | 1.25 |
| tFqyVKYcHApnzJbW 75  |   126 |           56 |     6 |      1 |    0 | 0.79 |

| Count                         | Wearers | Procs | Rolls | Chance per roll [Wilson] |  PPM | 95%          |
| ----------------------------- | ------: | ----: | ----: | ------------------------ | ---: | ------------ |
| White-swing session           |       1 |    77 |   723 | 10.65% [8.61%, 13.11%]   | 1.78 | [1.43, 2.19] |
| Kathris the Haunted kills     |       6 |    90 |   900 | 10.00% [8.21%, 12.13%]   | 1.67 | [1.37, 2.02] |
| All hits                      |       7 |   167 | 1,623 | 10.29% [8.90%, 11.86%]   | 1.71 | [1.48, 1.98] |
| White swings alone, all seven |       7 |   113 | 1,016 | 11.12% [9.33%, 13.20%]   | 1.85 | [1.56, 2.20] |

| Kind of roll              | Rolls |
| ------------------------- | ----: |
| White swing               | 1,016 |
| Seal of Command strike    |   166 |
| Seal of Righteousness hit |   139 |
| Holy Strike               |   111 |
| Judgement of Command      |    99 |
| Windfury Totem hit        |    92 |

## Damage

| Hits                                              | Count |  Mean | Lowest | Highest |
| ------------------------------------------------- | ----: | ----: | -----: | ------: |
| White-swing session, hits that did not crit       |    62 | 197.3 |    165 |     225 |
| Every hit with no stack of Vengeance (20050)      |    13 | 181.1 |    169 |     194 |
| Every hit with five stacks of Vengeance           |    39 | 206.9 |    187 |     225 |
| Every hit without Crusader's Wrath (27499)        |    55 | 198.1 |    165 |     225 |
| Every hit with Crusader's Wrath                   |    22 | 197.7 |    169 |     224 |
| Kathris the Haunted kills, hits that did not crit |    68 | 198.0 |     92 |     225 |

- The rows on Vengeance and Crusader's Wrath are of the white-swing session and count its crits too, each at its amount before the crit bonus.
- A crit deals 1.5 times the hit in every report.
- The 68 raid hits land for 1.10 times `unmitigatedAmount` on 57 and for the same amount on 11.
- Two raid hits of one wearer read 92 and 100, under the spell's lowest roll of 151.2. Their cause was not read.

## Findings

- Light in the Dark: it procs at 1.71 PPM [1.48, 1.98] on all hits of seven paladins (167 procs, 1,623 rolls). The interval holds 1.5 and excludes 2.
- Light in the Dark: the session of white swings reads 1.78 [1.43, 2.19] and the raid kills 1.67 [1.37, 2.02]. The two intervals overlap.
- Light in the Dark: the rate is observed. Every wearer is a paladin, and six of the seven count one boss fight each.
- Light in the Dark: it can miss. 3 of the 90 procs on the raid targets missed, and none of the 77 on the first target did.
- Light in the Dark: abilities proc it. 54 of the 90 raid procs sit on a roll that is no white swing. Per roll, the raid's white swings read 12.2% (36 of 294) and its other hits 8.9% (54 of 606). This count cannot tell the two apart.
- Undead and Demons: the hit deals no three times as much. All 90 raid procs are on a target that Exorcism or Holy Wrath of the same paladin also hits. The 68 that hit without a crit read a mean of 198.0 before the target's modifiers.
- Undead and Demons: in rRHFmtvQpkyWdxaN fight 51 a paladin's two procs read 160 and 175 and land for 177 each. Both hit Giant Infernals, which the same paladin's Exorcism hits in that fight. The gear snapshots show another weapon there, so the fight enters no rate.
- Spell power: the hit takes none. Crusader's Wrath adds 65 and moves the mean by -0.4 (55 hits without, 22 with).
- Vengeance: the hit takes its Holy damage bonus. The hits at five stacks read 1.14 times those at none, and five stacks state 15%.
- Base amount: the hits with no stack of Vengeance read 181.1, 8% over the spell's 168. The log holds no gear or talents for that paladin, so the cause is not read.
