# EV-0156: What a Judgement of Command and the other Judgements roll

- Claim: a landed Judgement of Command rolls a chance-on-hit weapon effect once (EV-0155), and Windfury Totem and
  Vindication once; a Judgement that lands a debuff, a white swing's refresh of that debuff and Judgement of
  Righteousness roll no weapon proc. A weapon effect that fires on every main-hand hit fires once on a landed Judgement
  of Command and not on a Judgement under another seal.
- Sources: the 1,139 Warcraft Logs reports of forever.warcraftlogs.com zone 3000 from 2026-11-06 to 2026-11-19 in
  which a paladin lands Vindication 440667 and procs a chance-on-hit weapon or Fiery Weapon 13897: 1,172 paladins. The
  Method says how the units are cut.
- Game build: 1.60.1.70790 to 1.60.1.70959, each report dated against the build its region's version file named at
  the time (70862 from 2026-11-07 04:43 UTC, 70888 from 2026-11-10 15:11 UTC in the US and 2026-11-11 02:19 UTC in the
  EU, 70938 from 2026-11-13 01:36 UTC, 70959 from 2026-11-17 15:19 UTC). The hotfix of the Judgement rows on
  2026-11-13 is in the game files exports wowsims/gamedata#284 and wowsims/gamedata#285; which push each player ran is
  not recorded.
- Date: 2026-11-06 to 2026-11-19
- Pull request: #1119
- Later count: the weapon effect that fires on every main-hand hit, §Count of the 2026-11-16 to 2026-12-01 reports
- Later count: Warblade of Caer Darrow's share of main-hand hits with its damage, §Count of the 2026-11-13 to
  2026-12-19 reports

## Method

A unit is everything a paladin logs on one enemy with gaps of 250 ms or less. Its events are damage that is no tick, a
debuff landing, and a cast other than Melee. Leave the weapon's own proc events and Vindication's events out of the unit
and of its name. A unit holds a proc when a proc event lies from 30 ms before its first event to 150 ms after its last.
Count units between the paladin's first and last proc of the report. Count them with the weapon in the main hand and no
off-hand weapon. Skip stretches with no proc where 8 were due. Leave out a unit whose target dies within 400 ms. The
reason is that a killing blow logs no proc that lands on the target (EV-0153).

Take the chance per roll as the paladin's own share of lone white swings with a proc, per weapon. Fit each unit kind's
rolls so that, at that chance, they give the observed count of units with a proc. Take intervals at 95%, from a
bootstrap over paladins. "From 2026-11-14" is from 12:00 UTC of that day, except where a table says otherwise.

The tables hold different numbers of units of one kind. The table of rolls per unit under "The other Judgements" prices
a paladin only from 30 or more lone white swings. Those swings are on a target without the paladin's Vindication. The
table by region also takes the swings on a target that carries Vindication, so that table prices more paladins. The
table of where a proc logs counts instant weapon effects alone.

## Judgement of Command

A landed Judgement of Command rolls a chance-on-hit weapon effect once (EV-0155).

Windfury Totem, on the 169 paladins with 5 or more of its hits from 2026-11-14, when the log shows the hit. A Windfury
Totem hit is a swing, and a seal can proc off it. So a unit here is a Holy Strike or a Judgement of Command with no
white swing, and seal strikes riding along are allowed:

| Unit                 |  Units | With a Windfury Totem hit |
| -------------------- | -----: | ------------------------: |
| Holy Strike          | 13,737 |             1,462 (10.6%) |
| Judgement of Command | 12,198 |             1,319 (10.8%) |

Compared within each paladin, the judgement's share is 1.01 [0.94, 1.08] of Holy Strike's, which rolls the totem once
(EV-0008).

Vindication, on targets that do not carry the paladin's debuff, at a weapon speed of 3.4:

| Unit                          |  Units | Vindication goes on |
| ----------------------------- | -----: | ------------------: |
| Lone white swing              | 20,148 |       5,403 (26.8%) |
| Judgement of Command          | 13,827 |       3,709 (26.8%) |
| Holy Strike                   | 14,636 |       4,030 (27.5%) |
| White swing + Seal of Command |  7,262 |       3,480 (47.9%) |

The judgement rolls Vindication once. The white swing with a Seal of Command strike shows what two rolls read.

In the game files, the rank's dummy (20968 at rank 5) is on the melee table and lacks Not a Proc. It carries Suppress
Weapon Procs (EV-0155). The damage spell it names (20966) is on the melee table with Not a Proc.

## The other Judgements

Rolls per unit, from 2026-11-14:

| Unit                                 | Rolls | Units |
| ------------------------------------ | ----: | ----: |
| White swing + Judgement refresh      |  0.97 | 5,782 |
| Judgement, a debuff and no damage    |  0.00 | 2,770 |
| Judgement of Righteousness           |  0.00 | 2,283 |
| White swing + Seal of Command strike |  2.05 | 9,516 |
| White swing + Seal of Righteousness  |  1.99 | 3,448 |

The refresh is a landed white swing refreshing the paladin's own Judgement of the Crusader, Wisdom, Light or Justice on
that target. It logs 20 to 45 ms after the swing. An instant weapon effect logs at its swing's millisecond. One that
the refresh rolled would log at the refresh. None does:

| White swing + Judgement refresh | Units | Proc at 0 to 10 ms | At 11 to 19 ms | At 20 to 45 ms | Later |
| ------------------------------- | ----: | -----------------: | -------------: | -------------: | ----: |
| From 2026-11-14 00:00 UTC       | 5,446 |                542 |              2 |              0 |     1 |

A Judgement with no melee hit in its unit (a debuff alone, or Judgement of Righteousness), by the report's region, from
2026-11-14 00:00 UTC:

| Region | With a proc / units | One roll gives |
| ------ | ------------------: | -------------: |
| EU     |           0 / 4,332 |            550 |
| US     |           0 / 5,100 |            594 |
| CN     |             1 / 943 |            126 |
| KR, TW |             0 / 244 |             31 |

The one proc is Demonshear's Shadow Bolt landing 15 ms before the Judgement, the missile of an earlier swing.

wowsims/gamedata#284, exported on 2026-11-13 at 18:41 UTC, turns the DefenseType of every Judgement row from melee to
ranged. The rows are:

- the debuffs
- Judgement of Righteousness
- Judgement of Fury
- Judgement of Command's dummies and damage spells

wowsims/gamedata#285, exported at 19:42 UTC, turns Judgement of Command's ten rows back to melee.

## Count of the 2026-11-16 to 2026-12-01 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every indexed stream of a paladin with Warblade of Caer
  Darrow (13982) in the main hand: 26 streams of 14 paladins in 26 reports, 7LbVPynG8kChJDgd, CgXG9bvFH6jJVZKk,
  DfTMrcFAzq9ayQKt, G8V6HwM1cTR9nWYk, JQwbjnVYyGcP4rg8, PayThRGFLKmbNcnp, PdFynjQZ8aA6hgqJ, Q3XYxAvj7yDzp4c8,
  QPxz6Mw13rpdGybD, TLwPVXCAb4nNhz89, TQAHj82bV69Y4Fqh, Whwg8QmTVK1JNXac, XAB48wmjgLfVWnxQ, Xdyc1Y96BWMrP7f8,
  dnDg7j9kRw6WtbML, fxLMQjdb82cCHvmr, hMcKX7QLz83dbtvj, hZwALnTyCM9fzVrX, khfKmZYaDxgBn24t, n8zpm6yVRCcTNZxt,
  pBRwT8xtckgrMFLC, rQpg6YfW7cLRNAVM, vBxJfRt1LYnhKAgy, watv9ZMA2q3jGXgH, x2ZTbDch8CmAMPYG and yCd8M3aRqb2Nc7ht, every
  fight whose combatant info lists the weapon
- Game build: 1.60.1.70938 to 1.60.1.71139 by report date; the periods split at hotfix push 114313 (2026-11-20 23:47
  UTC) and hotfix push 114399 (2026-11-25 01:15 UTC) by report start; the hotfix each player ran is not recorded
- Date: 2026-11-16 to 2026-12-01 (report starts 2026-11-16 11:28 to 2026-12-01 18:06 UTC)
- Pull request: #1440

Warblade of Caer Darrow's effect (1298499, Frost damage) fires on every main-hand hit. So the number of its events
after a hit is the number of main-hand hits the game counted. Its damage logs 300 to 560 ms after the hit.

A unit is a landed hit of the paladin with no other damage event of the paladin within 150 ms. Killing blows are left
out. The count takes the effect's events on the hit's target from 300 to 560 ms after it. The same window 1 s later is
the background that the paladin's next hits put there. A repeated event is kept once.

| Period                     | Unit                 |     n | None |   One | Two | Background, one or more |
| -------------------------- | -------------------- | ----: | ---: | ----: | --: | ----------------------: |
| before hotfix push 114313  | Judgement of Command | 1,710 |   39 | 1,671 |   0 |                     313 |
| before hotfix push 114313  | Holy Strike          | 2,062 |   63 | 1,998 |   1 |                     129 |
| before hotfix push 114313  | White swing          | 2,220 |   84 | 2,136 |   0 |                      78 |
| push 114313 to push 114399 | Judgement of Command |   158 |   15 |   143 |   0 |                      21 |
| push 114313 to push 114399 | Holy Strike          |   208 |   41 |   167 |   0 |                      10 |
| push 114313 to push 114399 | White swing          |   185 |   31 |   154 |   0 |                       6 |
| after hotfix push 114399   | Judgement of Command |   963 |   36 |   927 |   0 |                     154 |
| after hotfix push 114399   | Holy Strike          |   995 |   41 |   953 |   1 |                      52 |
| after hotfix push 114399   | White swing          | 1,767 |   93 | 1,674 |   0 |                      66 |

No Judgement of Command in any period shows two events, where two hits would put two after most of them. So a landed
Judgement of Command is one main-hand hit to the effect, as a Holy Strike and a white swing are. The reading is the same
in the three periods.

The next table takes the Judgement casts themselves (20271), with no other damage event of the paladin within 150 ms
of the cast. Killing blows are left out. The casts are split by what the Judgement struck within 50 ms. The count takes
the effect's events on any target from 300 to 560 ms after the cast:

| Judgement cast                                     |     n | Streams | None |   One | Two |
| -------------------------------------------------- | ----: | ------: | ---: | ----: | --: |
| Judgement of Command damage landed                 | 2,839 |      26 |   90 | 2,749 |   0 |
| Judgement of Command dummy missed or immune        |    20 |       7 |   19 |     1 |   0 |
| no Judgement of Command (another seal's Judgement) |   348 |      25 |  346 |     2 |   0 |

A Judgement under another seal is no main-hand hit to the effect. 2 of its 348 casts show an event, where the same
window 1 s later holds one or more after 74. The missed dummy's 20 casts are too few to read. Swift Judgement (1310994)
has one isolated cast in these streams and is not read.

Scripts and output are in `requests/forever-two-hit-casts-1206` in the log parser's folder:

- `count.py` with `joc_iso_out.txt`.
- `judgement.py` with `judgement_out.txt`.

## Count of the 2026-11-13 to 2026-12-19 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003 and 3006), every report on disk whose gear
  snapshots show a wearer of Warblade of Caer Darrow; 90 reports
- Game build: 1.60.1.71139 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-01 to 2026-12-19
- Pull request: #1720

Run EV-0322 §Method for hits the wearer deals on Warblade of Caer Darrow's 1298499, with its window from 350 to 560 ms
after the hit. Its trigger 1298500 states a `ProcChance` of 100 and no rate.

- Main hand: 117,329 of 125,373 landed main-hand hits (93.6% [91.9, 95.1]) and 39,316 of 41,382 white swings (95.0%
  [94.0, 95.9]) have its damage, on 90 wearers.
- Targets: on 125 targets with 30 or more white swings at 90% or more, white swings read 96.5% (35,446 of 36,741).
- Killing blows: a killing blow logs none (0 of 341 white swings).
- Timing: the damage logs 400 to 440 ms after its hit on most hits.
- Auto Shots: none of 196 rolls it.
- Wearers: 83 warriors, 5 hunters and 3 paladins.

The scripts are `count.py` and `run_all.sh` in `requests/forever-nonfinal-1219/analysis/chance` in the log parser's
folder, and the output `out_13982.txt`.
