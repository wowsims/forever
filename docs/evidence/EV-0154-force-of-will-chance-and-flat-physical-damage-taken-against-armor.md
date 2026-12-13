# EV-0154: Force of Will's chance and cooldown, and flat Physical damage taken against armor

- Claim: Force of Will (item 11810, equip aura 15594) rolls on each melee hit taken that deals damage, a white swing or
  a melee ability, at 6.2% once its 30 s cooldown is over; a hit that deals no damage, a miss, a dodge, a parry, a
  spell, a ranged shot and a periodic tick roll nothing. A flat Physical damage taken amount lands before the target's
  armor: its buff 15595 takes 51 times the share of a swing that gets through armor off the swing, and Gift of Arthas
  11374, Tenderized 1292008 and Lacerations 10370 add their amount times that share to a swing on the enemy that carries
  them. Stoneskin Totem's party aura (10403 to 10405) takes its amount off the same way. A flat reduction takes at most
  half of a normal white swing, and in the one fight with two reductions the second adds nothing once the first has
  reached its cap: under Force of Will a swing under 102 before armor lands at half of what it would without the buff,
  and Gold-plated 1291908 and Stoneform Shoulders 1298231 read the same on the hit they spend themselves on. A crit
  doubles the flat amount. A periodic Physical tick on an enemy takes none of Gift of Arthas or Lacerations: Gift of
  Arthas on ticks that ignore armor or meet all of it, Lacerations on ticks that ignore armor or meet all of it and on
  Deep Wound 412613. A mob's Physical tick on a player takes none of Force of Will or
  Stoneskin Totem (ranks I to III, and one rank VI tick; IV to VI otherwise too few), and Gold-plated and Stoneform Shoulders neither cut a tick
  nor spend on one. Force of Will's 51 comes off a mob's melee special and a mob's
  ranged hit before armor too, and takes at most half of a special; Stoneskin Totem takes its amount off before armor on both. Spikes
  14104, Shield Spike 12782 and Knockdown 11428 and 16790 take no flat reduction. On Era realms Gift of Arthas also adds its 8
  before armor to a swing, and adds it to a Deep Wounds 12721 tick.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the reports the Reports section lists; all fights. The
  Era comparison: vanilla.warcraftlogs.com, the 36 reports its section lists; the ticks a player takes and the specials
  and ranged hits, the reports their sections list.
- Game build: 1.60.1.70862, 1.60.1.70888, 1.60.1.70938 and 1.60.1.70959 for Force of Will, by event time against the
  time the CDN first listed each build; the Game builds section has the procs on each. The Tenderized and Gold-plated
  reports start on 1.60.1.70790, and the first Stoneskin Totem summon counted is on 2026-11-07 06:52 UTC, two hours
  after 1.60.1.70862 was listed. By report date the tick reports run on 1.60.1.70862 to 1.60.1.71139, Bloodrazor's and
  Barman Shanker's after the change of about 2026-11-25 22:01 UTC (EV-0194), and the special and ranged reports on
  1.60.1.70862 to 1.60.1.71091. The hotfix each player ran is not recorded. The Era reports' game builds are not
  recorded.
- Date: 2026-11-05 to 2026-11-19; the ticks 2026-11-10 to 2026-12-01; the specials and ranged hits 2026-11-10 09:46 to
  2026-11-25 08:41 UTC; the ticks a player takes 2026-11-13 20:13 to 2026-11-25 11:37 UTC; Era 2023-10-04 to
  2026-10-01
- Pull request: #1114; the single applications, Stoneskin Totem, the cap at half a hit and the crits in #1116; the ticks
  in #1229, Bloodrazor's and Barman Shanker's in #1343; Deep Wound, the ticks a player takes, the specials, the ranged
  hits and Era in #1230

## Method

Force of Will's wearers are the characters with an application of 15595. That is 277 characters in 370 reports, with
19,160 procs. A character is a name within a region. A wearer in one report is:

- A warrior 171 times.
- A paladin 152 times.
- A druid 77 times.
- A mage twice.
- Of a class the report does not give twice.

Count a fight logged in two reports once (105 dropped). A proc is an application of 15595 on the wearer. The buff lasts
10 s inside a 30 s cooldown and never logs a refresh.

The buff logs after the hit that procced it. The nearest hit on the wearer lies:

- 1 to 45 ms before the proc for 16,080 procs.
- At the proc's millisecond for 2,802.
- Up to 5 ms after the proc for 60.

Read the chance on isolated hits, since a tank takes several hits inside that window. An isolated hit has no other hit
on the wearer within 60 ms. It counts as a proc when the buff goes up within 45 ms after it. A hit is exposed when the
wearer's last proc is 30 s or more before it and a later proc follows in the report. That keeps the trinket worn on both
sides. It leaves out the stretch after a wearer's last proc. Counting that stretch up to the last snapshot that shows
the trinket adds 476 landed swings to the 224,164 and no proc. Past that snapshot a report does not say whether the
trinket stayed on, so do not count the rest.

A white swing is ability 1 from an NPC. Its hit types are the report's. A normal hit, a crit, a block, a crushing blow
and a glancing blow land. A miss, a dodge and a parry do not. An ability's kind is its `SpellCategories.DefenseType` in
the game files (1 magic, 2 melee, 3 ranged). Read the game files rows on 1.60.1.70959 at hotfix push 114196.

## Game builds

The CDN first listed these builds for product wowf (wago.tools' build history):

- 1.60.1.70862 on 2026-11-07 04:43 UTC.
- 70888 on 2026-11-10 15:10.
- 70938 on 2026-11-13 01:36.
- 70959 on 2026-11-17 15:19.

When each region's realms took a build is
not recorded, so the events after a listing ran on that build or the one before it. The reports come from the EU (180),
US (143), CN (44) and KR (3) regions. The first proc is on 2026-11-10 07:19 UTC and the last on 2026-11-19 08:12.

| Build window | Reports | Characters |  Procs | Procs on damaging white hits | Chance |
| ------------ | ------: | ---------: | -----: | ---------------------------: | -----: |
| 70862        |       2 |          1 |    163 |                  98 of 1,955 |  5.01% |
| 70888        |      11 |          7 |    604 |                 392 of 6,279 |  6.24% |
| 70938        |     205 |        152 | 10,899 |             6,592 of 105,360 |  6.26% |
| 70959        |     158 |        149 |  7,494 |              4,832 of 78,912 |  6.12% |

## Cooldown

Of the 18,756 gaps between a wearer's consecutive procs:

- 4 are under 30.0 s (6.8, 6.9, 18.8 and 29.3 s).
- 283 lie from 30.0 to 30.5 s.
- 1,939 lie from 30.5 to 35 s.

The row states 30 s (`ICDMs` 30000).

## Which hits roll, and the chance

Isolated exposed hits on the wearer:

| Hit                                           |  Procs |    Hits | Chance |
| --------------------------------------------- | -----: | ------: | -----: |
| White swing that lands and deals damage       | 11,914 | 192,506 |  6.19% |
| White swing that lands and deals none         |      0 |  31,658 |     0% |
| White swing missed, dodged or parried         |      1 |  85,746 |  0.00% |
| Melee ability that lands and deals damage     |    845 |  13,780 |  6.13% |
| Melee ability that lands and deals none       |      0 |   2,154 |     0% |
| Non-Physical melee swing that deals damage    |    549 |   8,712 |  6.30% |
| Magic spell that lands or is resisted in part |      0 |  33,480 |     0% |
| Ranged shot that lands                        |      0 |   3,684 |     0% |
| Periodic tick                                 |      0 |  20,908 |     0% |

The one proc beside an avoided swing, in x3njCmpkVYf7WDgh, logs at the millisecond of a dodge, 177 ms after a white
swing that dealt damage. The 95% interval of the first row is 6.08 to 6.30%. A swing that lands and deals no damage is
one blocked or absorbed in full. With those counted the chance reads 5.31% (11,914 of 224,164), blocked swings read
4.99% against 5.50% for unblocked ones, and paladins read below warriors. On damaging swings a paladin's blocked swings
read 6.09% (2,041 of 33,496) and its unblocked ones 6.12% (2,850 of 46,531). The non-Physical melee swings are the
report's ability ids -4, -16, -32 and -64, a mob's swing in a school of its own. 248 of their 549 procs are on swings
resisted in part.

The chance is flat per hit and no rate per minute. On every landed white swing, damaging or not, it reads 5.0 to
5.8% in each 5 s bin of time since the cooldown ended. By the attacker's own swing interval it reads:

| Attacker's swing interval | Procs |   Hits | Chance |
| ------------------------- | ----: | -----: | -----: |
| 0.5 s                     |   211 |  5,394 |  3.91% |
| 1.0 s                     |   801 | 14,903 |  5.37% |
| 1.5 s                     | 1,134 | 24,501 |  4.63% |
| 2.0 s                     | 4,090 | 78,248 |  5.23% |
| 2.5 s                     | 1,872 | 31,727 |  5.90% |
| 3.0 s                     |   289 |  4,710 |  6.14% |
| 3.5 s                     |   161 |  3,028 |  5.32% |
| 4.0 s                     |   267 |  5,124 |  5.21% |
| 4.5 s                     |    60 |  1,106 |  5.42% |

The override on 15594 is 6%, the whole percent nearest 6.19%, since the field takes whole percents.

## What the chance moves with, cause open

On damaging white swings the chance differs by attacker more than chance allows. The 221 attackers with 200 or more such
swings are 220 NPCs and the swings from no NPC as one group. Over them the chi-square against one pooled chance is 497
on 220 degrees of freedom. The four lowest and the four highest of the 58 NPCs with 1,000 or more such swings:

| NPC (id)                          | Procs |  Hits | Chance |
| --------------------------------- | ----: | ----: | -----: |
| Scholomance Student (10475)       |    36 | 1,054 |  3.42% |
| Splintered Skeleton (10478)       |    39 | 1,051 |  3.71% |
| Bloodaxe Worg (9696)              |    45 | 1,146 |  3.93% |
| Spire Spiderling (10375)          |    79 | 2,003 |  3.94% |
| Molten War Golem (8908)           |    78 | 1,036 |  7.53% |
| Smolderthorn Shadow Priest (9240) |    81 | 1,067 |  7.59% |
| Firebrand Grunt (9259)            |   162 | 1,871 |  8.66% |
| Gordok Brute (11441)              |   104 | 1,100 |  9.45% |

The 162 NPCs with 200 to 999 swings run wider:

- Cinder (261974) reads 2.99% (6 of 201).
- General Drakkisath (10363) reads 11.22% (56 of 499).
- Darkmaster Gandling (1853) reads 11.28% (30 of 266).

By dungeon, by the swing's size and by class the chance reads:

- Stratholme: 5.69% (1,083 of 19,032).
- Blackrock Spire: 6.07% (3,893 of 64,183).
- Scholomance: 6.10% (1,621 of 26,559).
- Blackrock Depths: 6.70% (1,995 of 29,794).
- Swings under 400 damage: 5.93 to 6.35%.
- The 12,560 swings of 400 or more: 7.17%.
- A druid's damaging swings taken: 5.96%.
- A paladin's damaging swings taken: 6.11%.
- A warrior's damaging swings taken: 6.39%.

A report carries no mob level and no wearer level, so whether a level
term sits behind these is not read here.

## The buff's 51 against armor

Compare unblocked white swings that are no crit and deal damage with 15595 up against down. A pair is one NPC on one
wearer in one report. The 1,147 such pairs with 20 or more swings on each side hold 58,639 swings with the buff up and
143,699 with it down. The swing's `unmitigatedAmount` is the same either way (1.5 apart), and its `amount` is 20.2 lower
with the buff up. The share is the swing's amount over its unmitigated amount with the buff down:

| Share that gets through | Swings in the smaller side |  Cut | 51 x the bin's middle |
| ----------------------- | -------------------------: | ---: | --------------------: |
| 0.3 to 0.4              |                     30,090 | 16.9 |                  17.9 |
| 0.4 to 0.5              |                     25,622 | 23.5 |                  23.0 |
| 0.5 to 0.6              |                      2,120 | 29.2 |                  28.1 |

A line through the origin fits the pairs at 51.6 times the share. A cut taken after armor would read 51 at every
share. With the NPC held fixed the cut still rises with the wearer's share (a slope of 71 inside the NPCs, 1,043
pairs). So it follows the wearer's armor and not the mob. A free line fits at 80.8 times the share less 11.7, steeper
than 51. The small swings bend it. The next section reads that bend one application at a time.

## Single applications of the buff, and its cap at half a swing

A window is one application of 15595 inside one fight and clear of the wearer's neighbouring applications. It holds
normal white swings from one NPC on the wearer:

- 3 or more in the 20 s before it.
- 3 or more under it.
- 3 or more in the 20 s after it.

Leave out swings within 100 ms of the buff going up or coming off, and swings that deal no damage. Keep a window only
when its swings with the buff down hold one amount over unmitigated amount to rounding. Pool the swings before and after
the buff for this test. That is a spread of at most 3 over the smallest unmitigated amount among them. It keeps the
wearer's armor fixed across the window. Their summed amount over their summed unmitigated amount is k. A swing under the
buff then lands at some share of k x unmitigatedAmount. The share is (U - 51) / U when the 51 comes off before armor, U
being its unmitigated amount. 259 windows in 82 reports (2026-11-11 to 2026-11-19) hold 1,122 swings under the buff and
2,741 with it down.

| Unmitigated amount | Swings | Wearers in a report | Amount / (k x U) | (U - 51) / U |  Cut | 51 x k |
| ------------------ | -----: | ------------------: | ---------------: | -----------: | ---: | -----: |
| Under 65           |      5 |                   2 |            0.504 |        0.038 |  9.8 |   20.6 |
| 65 to 74           |     62 |                   4 |            0.485 |        0.304 | 12.9 |   17.5 |
| 75 to 84           |     25 |                   6 |            0.479 |        0.332 | 14.6 |   18.7 |
| 85 to 101          |     32 |                  12 |            0.499 |        0.465 | 20.2 |   21.5 |
| 102 to 149         |    104 |                  26 |            0.602 |        0.598 | 21.9 |   22.1 |
| 150 and above      |    894 |                  77 |            0.843 |        0.846 | 22.3 |   21.9 |

A swing of 102 or more loses 51 x k: 22.3 on the 998 of them against 21.9. A free line through their 230 windows
fits at 46.6 times k plus 2.3. A swing under 102, twice the buff's amount, lands at half of k x unmitigatedAmount
whatever its size. The whole 51 would leave 0.04 to 0.47 of it. The buff takes at most half of a swing. That
cap bends a free line: the windows with a k under 0.35 are small swings, and they read 13.0 against 17.4.

The half is a cap and no smaller amount in a lower dungeon. Read on every swing under the buff, the 3,869 swings under
102 land at 0.490 of k x unmitigatedAmount (a median of 0.499). The 6,684 of 150 or more lose 56.0 times k (a median of
50.9). Take k from the NPC's swings with the buff down within 60 s of it. Require 5 or more of them that hold one ratio.
By fight name, for the names with 25 or more swings under 102:

| Fight                | Swings under 102 | Amount / (k x U) | (U - 51) / U | Swings of 150+ | Cut over k |
| -------------------- | ---------------: | ---------------: | -----------: | -------------: | ---------: |
| Krol'dok Stronghold  |            3,317 |            0.486 |        0.308 |            623 |       57.6 |
| Dire Maul - East     |              107 |            0.519 |        0.000 |             27 |       87.3 |
| Blackrock Spire      |               89 |            0.500 |        0.469 |          1,566 |       55.9 |
| Stratholme           |               62 |            0.505 |        0.327 |            759 |       53.0 |
| Blackmaw Hold        |               55 |            0.500 |        0.396 |            328 |       48.6 |
| Dire Maul            |               52 |            0.641 |        0.270 |            484 |       66.6 |
| Scholomance          |               37 |            0.509 |        0.194 |            861 |       57.7 |
| Blackrock Depths     |               28 |            0.463 |        0.180 |            941 |       53.5 |
| The Shaper's Terrace |               27 |            0.501 |        0.423 |            534 |       50.3 |
| Plagued Insect       |               27 |            0.493 |        0.000 |              0 |            |

This wider reading keeps the swings absorbed in part, which the windows show at 4 of 124 and which read the share low.
Dire Maul's 0.641 is not explained. Outside Krol'dok Stronghold the 552 swings under 102 land at 0.518, against 0.266
for the whole 51 off.

Two windows, by time into the fight:

- In tTRm37A4YwgM8nCG, fight 1, the buff is up from 1:55:05.6 to 1:55:15.6. A Bloodaxe Veteran's 14 swings on a druid at
  a k of 0.429 are cut by 21.4 to 22.6, against 21.9.
- In CxTmQRX2ytGcwA9r, fight 1, it is up from 1:13:55.4 to 1:14:05.4. A Redridge Prisoner's swings of 73 to 75 before
  armor land on a paladin for 25 or 26 with the buff down. They land for 13 under it. Taking 51 off before armor would
  leave 8.

## Stoneskin Totem

The totem's party aura (`A_MOD_DAMAGE_TAKEN` on Physical: 16, 22 and 30 off for 10403, 10404 and 10405, ranks IV to VI)
logs no event. So read its cover from the totem's summon (10406, 10407, 10408). Count a summon only when the report
holds no earlier summon of any Stoneskin Totem rank within 125 s. For one NPC on one player, k is the summed amount over
the summed unmitigated amount. Use the NPC's normal white swings in the 20 s before the summon. Take 3 or more that deal
damage, none blocked or absorbed in part, holding one ratio to rounding. Count only a k of 0.6 or less.

Each such swing from 2 s to 20 s after the summon leaves k x unmitigatedAmount - amount over. End the window at the
shaman's next earth totem or the totem's death. The amount left over is:

- Nothing where the player stands out of range.
- The rank's amount times k where it comes off before armor.
- The rank's amount where it comes off after.

A place is one summon, one player and one NPC with 4 or more swings after the summon. Read it by the median of those
swings over the rank's amount times k. Count a place logged in two reports once. 1,849 places in 760 reports (2026-11-07
to 2026-11-19) hold 10,779 swings after a summon.

| Rank | Row's amount | Places | Swings | Median place, quartiles | Mean k | After armor | Places at 0.9 to 1.1 | At the full amount | At none |
| ---- | -----------: | -----: | -----: | ----------------------- | -----: | ----------: | -------------------: | -----------------: | ------: |
| IV   |           16 |  1,272 |  7,460 | 1.00 (0.95 to 1.06)     |  0.503 |        1.99 |                  809 |                 27 |      32 |
| V    |           22 |    431 |  2,426 | 1.01 (0.95 to 1.19)     |  0.457 |        2.19 |                  218 |                 17 |       6 |
| VI   |           30 |    146 |    893 | 1.14 (0.99 to 1.86)     |  0.441 |        2.27 |                   48 |                 12 |       3 |

"After armor" is what a place would read with the whole amount off, 1 over the mean k. "At the full amount" counts the
places whose median swing loses the rank's amount to within a tenth. "At none" counts those within a tenth of the amount
times k of nothing. Rank VI runs wide, a quarter of its places above 1.86. What else moved those players' armor inside
the window is not read. Neither is Guardian Totems (16258), which raises the amount.

Seven rank VI places have 5 or more swings before the summon and 6 or more after it. Those swings are within 3 damage
of each other. The three of these seven with the most swings:

| Report, fight       | Summon  | NPC on                         | k     | Swings after | Left over           | 30 x k |
| ------------------- | ------- | ------------------------------ | ----- | -----------: | ------------------- | -----: |
| 4Xfp9L3bKh2aPYAn, 1 | 1:20:32 | Bloodaxe Veteran, a warrior    | 0.471 |           12 | 13.9 to 16.1 (15.1) |   14.1 |
| 1GBhzTR8CZwcJfFV, 1 | 0:07:33 | Alzzin the Wildshaper, a druid | 0.510 |            7 | 14.1 to 15.7 (14.7) |   15.3 |
| BkH7c8WTzJVCQqyZ, 1 | 0:43:19 | Anvilrage Officer, a druid     | 0.468 |            7 | 13.5 to 14.3 (13.9) |   14.0 |

The cap at half a swing shows here too, on few swings. Take the places that read the totem (0.8 to 1.3) or hold a swing
under 2.5 times the rank's amount:

- The 15 swings under 1.5 times the amount land at 0.45 to 0.49 of k x unmitigatedAmount. The amount off in full would
  leave 0 and 0.24 on average.
- The 90 swings from 1.5 to 2 times the amount land at 0.52 against 0.43.

## Flat Physical damage taken debuffs on an enemy

One enemy's life is its events chained while 30 s apart or less. Inside a life and for one attacker, the normal white
swings with the debuff off give the share that gets through armor. It is k = sum(amount) / sum(unmitigatedAmount) over
at least 3 swings. A swing with the debuff on then leaves amount - k x unmitigatedAmount over. That is the debuff's
amount if it lands after armor and k times it if it lands before. Leave out lives with an armor debuff event on the
enemy (a name holding Armor, Faerie Fire, Recklessness or Shatter). Leave out swings within 100 ms of the debuff's own
events too. Count a fight logged in two reports once.

| Debuff                    | Row's amount | Swings | Left over, 95% | Mean k | After armor | Before armor |
| ------------------------- | -----------: | -----: | -------------- | -----: | ----------: | -----------: |
| Gift of Arthas 11374      |            8 |    440 | 5.18 +- 0.06   |  0.648 |        8.00 |         5.18 |
| Tenderized 1292008        |            1 |  6,187 | 0.71 +- 0.02   |  0.738 |        1.00 |         0.74 |
| Lacerations 10370         |    1 a stack |    222 | 1.28 +- 0.14   |  0.641 |        1.99 |         1.27 |
| Gift of Arthas, Auto Shot |            8 |     21 | 4.28 +- 0.92   |  0.650 |        8.00 |         5.20 |

The left over follows k inside each debuff:

- Gift of Arthas leaves 5.11 over at a k of 0.6 to 0.7 (401 swings, 5.10 predicted before armor). It leaves 5.96 at 0.7
  and above (38 swings, 6.11).
- Tenderized leaves 0.38 at a k under 0.5 (56 swings, 0.31).
- Tenderized leaves 0.56 at 0.5 to 0.6 (60 swings, 0.54).
- Tenderized leaves 0.64 at 0.6 to 0.7 (374 swings, 0.65).
- Tenderized leaves 0.72 above that (5,697 swings, 0.75).
- Lacerations leaves these over at 1 to 5 stacks: 0.68, 1.27, 1.80, 2.62 and 3.19. Before armor they would read 0.65,
  1.29, 1.89, 2.58 and 2.97.

The Auto Shot row is ability 75 from one hunter in one report.

The swings come from:

- Gift of Arthas: 18 attackers in 8 reports (2026-11-11 to 2026-11-17).
- Tenderized: 473 attackers in 239 reports (2026-11-05 to 2026-11-19).
- Lacerations: 19 attackers in 8 reports (2026-11-11 to 2026-11-18).

Spell hits against a flat spell damage taken amount, and a flat ranged damage taken amount, were not measured.

## Ticks under a flat Physical damage taken debuff

Take every report indexed by 2026-11-25 with:

- Gift of Arthas 11374 beside a Physical bleed or item tick (10 reports).
- Tenderized or Lacerations, a tick and no Gift of Arthas (15 reports, of which 8 hold a tick under the debuff).

The other 7 of those 15 add nothing to the counts. From 2026-11-25 22:01 UTC on (EV-0194) the reports are 3. Gift of
Arthas shows in each beside one of the item bleeds EV-0194's later count holds. Of them, 2 add to the counts. No report
from then on shows Tenderized or Lacerations on an enemy beside one of them.

Per report, caster and tick spell, the ticks with every one of the three debuffs off give r. It is the median of amount
/ unmitigatedAmount over 5 or more ticks. A tick with the debuff on leaves amount - r x unmitigatedAmount over. A tick
that took the debuff's amount leaves the amount, or r times it before armor. Count only normal ticks (no crit, absorb or
overkill). Leave out a tick within 50 ms of an event of any of the three debuffs on its target too.

| Tick                               | Armor (EV-0194) | Gift of Arthas: on / off | Median left over | Lacerations: on / off | Median left over |
| ---------------------------------- | --------------- | -----------------------: | ---------------: | --------------------: | ---------------: |
| Rake 1824, 9904                    | none            |                223 / 539 |             0.00 |             115 / 166 |             0.00 |
| Rip 9752, 9896                     | none            |                 132 / 96 |             0.00 |               56 / 82 |             0.00 |
| Pounce Bleed 9007, 9824, 9826      | none            |                 48 / 120 |             0.00 |                       |                  |
| Garrote 11289, 11290               | none            |                101 / 373 |             0.00 |                       |                  |
| Rupture 11274                      | none            |                113 / 550 |             0.16 |                       |                  |
| Rend 11572 to 11574 (warrior)      | none            |                142 / 302 |             0.00 |             335 / 488 |             0.00 |
| Rend 17504 (Bloodrazor)            | none            |                  10 / 41 |             0.00 |                       |                  |
| Rend 1300787 (Barman Shanker)      | none            |                 14 / 146 |             0.00 |                       |                  |
| Wound 17407 (The Blackrock Slicer) | all             |                280 / 400 |             0.00 |                       |                  |
| Bigger Rock to the Face 1306816    | all             |                217 / 586 |            -0.31 |           182 / 1,581 |             0.00 |
| Rock to the Face 1309967           | all             |                  81 / 92 |             0.17 |                       |                  |
| Deep Wound 412613                  | none            |                          |                  |           545 / 1,136 |             0.00 |
| All                                |                 |            1,361 / 3,245 |       mean -0.88 |         1,233 / 3,453 |        mean 0.24 |

The All row gives the mean left over across every tick under the debuff, not a median.

Gift of Arthas adds 8 to a swing at a k near 0.65, so a tick that took it would leave 5 to 8 over. Lacerations leaves
0.65 to 3.2 on a swing at 1 to 5 stacks. On the ticks that meet all of the target's armor, unmitigatedAmount and amount
read the same with the debuff on and off: The Blackrock Slicer's Wound reads 13 before armor and 8 after it either way.
The same reports' normal white swings are the control: on the four Gift of Arthas reports fetched for them
(1TFWH4Yy38KhXMwx, 26KV1wfdJpnaZFhA, 2gZx9BrGYTNwXRk7, Gkc8Y1zZDNb7wWVg), 3,089 swings with the debuff on leave 5.15
over against 8 x 0.641 = 5.13 before armor, and 4,353 with it off leave 0.00. Tenderized shows on 5 Garrote ticks in
one report, 0.00 over at the median. No Barman Shanker tick is under Tenderized in these reports.

Deep Wound 412613 is the damage 412609's periodic dummy deals every 3 s and logs without the tick flag. Count it as a
tick here, as the sim's Deep Wounds dot does. Its amount equals its unmitigatedAmount off the debuffs. Its ticks under
Lacerations come from 4 of the Lacerations reports. No report holds a Deep Wound under Gift of Arthas.

## Ticks a player takes under a flat reduction

Take a mob's normal Physical ticks on players in 164 reports (2026-11-13 to 2026-11-25). Per report, mob game id, tick
spell and receiver, the ticks with every reduction off give r. It is the median of amount / unmitigatedAmount. A tick
with the reduction on leaves amount - r x unmitigatedAmount over. Expected is the mean left over had each tick taken the
reduction at r, capped at half the tick. Step pairs are consecutive ticks of one bleed on one player that cross the
reduction's edge. Stoneskin Totem's aura logs no event on the receiver. So count a tick as covered when the receiver's
own white swings within 3 s show the reduction.

| Reduction                                          | Ticks on (reports) | Left over, mean (95%)  | Expected | Step pairs: change (reduced) | Control on swings                       |
| -------------------------------------------------- | -----------------: | ---------------------- | -------: | ---------------------------- | --------------------------------------- |
| Force of Will 15595 (-51)                          |           369 (22) | -0.51 (-1.06 to -0.02) |    -26.4 | 130: -1.5 (-25.5)            | 6,485 swings -20.2 (expected -20.3)     |
| Stoneskin Totem, ranks I to III (one tick rank VI) |           277 (19) | -0.01 (-0.07 to 0.04)  |     -5.1 | 23: -0.26 (-4.60)            | 1,079 swings -7.3 (expected -7.9)       |
| Gold-plated 1291908 (-15)                          |             16 (6) | +0.13                  |     -8.2 | 8: -0.12 (-5.1)              | 91 spend swings -7.5 (expected -8.1)    |
| Stoneform Shoulders 1298231 (-60)                  |             12 (8) | +7.5 (4.0 to 11.2)     |    -43.3 | 14: +0.57 (-44)              | 296 spend swings -17.5 (expected -22.4) |

The median left over is 0.00 under Force of Will and Stoneskin Totem. Force of Will covers Rend 13445, 12054, 13443,
11977, 13738 and 16509, Puncture 15976, Rupture 15583 and Vicious Rend 14331. Each reads a median of 0.00 to 0.10 but
Rend 16509 (4 ticks, -6). Force of Will on minus off in the same reports reads -0.17 (-0.85 to 0.43). Its 49 ticks of
102 and over read -2.7 against -46.2. Its step pairs change by -1.5, the same as their unmitigatedAmount. The Stoneskin
Totem ticks are almost all Defias Inmate Rend 6547 at about 10 a tick under ranks of 4, 7 and 11. None of the 277 sits
within 0.75 of the reduced value. Of the 277, 216 sit within 0.75 of 0. With covered swings on both sides within 10 s,
208 ticks read -0.14 to +0.21. The 281 ticks no summon covers read +0.05 over, the same. One covered tick is rank VI (a
Rend 13738 of 100 before armor, 0.00 over). 14 more ticks under a rank IV to VI summon read 0.00, -0.47 and +0.33. 6 of
them are rank VI Puncture 15976 ticks of 185 to 274. Gold-plated and Stoneform Shoulders are never used by a tick. None
of 1,666 and 1,793 removals has a tick within 50 ms without a white swing there too. The buffs stay up through 39 and 25
ticks. The Shoulders mean of +7.5 comes from 12 large ticks whose r reads low, and its step pairs carry the reading.

Force of Will ticks on:

17ymZpJ6xFPf4Raj, 3P4tmnWR1j2GXKZa, Cqyp8kKM4jJHtn7f, FJdrDz9w1Vxaf2cT, M6qTRh8GfCBjWJ7p, MWr2C8PbD4GJ9Tmf,
Q2PbD38mAWa7TzCk, YvZ3CGFnzPk4rJhV, ZR7TAdcnfkgDz3b6, aYyJ9hdFwXKgDk16, bRXtBrFwDj7d4vHP, cav7VZrmPbNW3y29,
gz2wAdQKhM8C1FZY, kXHvcKN1nJWbRPqw, rtKVYnvZRFqD3N6J, tGmMYvxQADVcbJRK, vF3fwb7aQ9BgGmWt, vMZGmT81jqNf7HPV,
x9Jty6qTazhGHLKB, ybf3pCJXnTQD2V9G, yv8aMhH6kD7JrT2n, zPKMcn8JN9GkT7vh

Gold-plated ticks on:

4q3p1Vhb2N6Q7rFY, 6CbctYwZzTX9qyjJ, 8cXaMyhkGFZfCBgD, 8z4xqtkQ6jZaPm3f, j7tKNzr3YQXTVR6n, ngCkNVyZRPzM6hYX

Stoneform Shoulders ticks on:

3jARkacpG1LJgCTN, 4j2MDgraFp9zXyhx, C8WHXv24kqZgKb9t, FkHnDCK2NJrAjb3B, aYyJ9hdFwXKgDk16, gBvkpC7D8cRwF9yx,
nAZxV6PHfGpraBtv, zPKMcn8JN9GkT7vh

Stoneskin covered ticks:

3jARkacpG1LJgCTN, 4Xpzqmk1AZ8FTRLb, 7HP4GKrB9VDdJbt3, 87BwAPvWYCTnKJ6Q, 9bvQ2gKdAt1nFx8C, BzJTG7nxPmD13LbV,
FkbB7C9QGpjRq1gh, KTL7a4NXMC6yvVWg, PpvQ9WzNTKgnVckA, QZcRmKX4vMVh7f6j, ZJvwyXCfPpGRLk6d, c18vP69HxAyKBY4W,
dKDBW1hL4XjGMR9v, fNxBnX2JcPkY9mpK, j7tKNzr3YQXTVR6n, p4ndayz3TKkWfZbG, qnCwWrxJdFVgHtvp, wfZA3baBjy2KPJcv,
wrKpnNaxqj2ydFAM

## Specials and ranged hits under a flat reduction

Take the tanks of 331 runs in 318 reports, with a mob's Physical hits on them other than white swings. Here k is the
share through armor from the narrowest of 8, 15, 30 and 60 s windows that holds enough hits. The hits are the ability's
own hits off the reduction where they suffice, else the same mob's white swings. A hit with the reduction on is cut by R
x k before armor and by R after it. The table gives the cut over R x k. It reads 1 before armor and about 1/k, near 2.5,
after it. The buff's own events and Stoneskin Totem's summons give the windows. Count a Stoneskin Totem place only where
the tank's own white swings show the reduction.

| Reduction            | Hits                      | Hits on (tanks) | Cut over R x k, median |
| -------------------- | ------------------------- | --------------: | ---------------------: |
| Force of Will        | white swings (control)    |           6,944 |                   1.00 |
| Force of Will        | specials, the ability's k |        222 (53) |    1.00 (0.97 to 1.03) |
| Force of Will        | specials, white-swing k   |        382 (96) |                   1.00 |
| Force of Will        | ranged, the ability's k   |        159 (37) |                   1.00 |
| Force of Will        | ranged, white-swing k     |         78 (28) |                   0.99 |
| Stoneskin Totem V    | white swings              |             285 |                   1.01 |
| Stoneskin Totem VI   | white swings              |           1,066 |                   1.06 |
| Stoneskin Totem V/VI | specials                  |        about 90 |           1.00 to 1.16 |
| Stoneskin Totem V/VI | ranged                    |        about 90 |           0.98 to 1.20 |

Uncovered places read -0.04 to 0.05 on whites and specials but -6.6 on ranged hits, so the Stoneskin Totem ranged rows
are the weakest.

Each of these reads 0.97 to 1.03 under Force of Will:

- Strike (321 hits).
- Cleave (66).
- Hamstring (51).
- Sinister Strike (37).
- Snap Kick, Uppercut, Crusader Strike, Head Smash and Skull Crack.

The ranged hits are Shoot (214), Throw Wrench, Throw and Hooked Net 14030 (6 hits, 1.02). Force of Will leaves
unmitigatedAmount in place. It moves by -3.6 on whites, -3.8 on specials and -0.1 on ranged hits, against -51 if the
buff were inside it.

Under Force of Will, 101 specials under 102 before armor land at a median of 0.51 of k x unmitigatedAmount. With no cap
they would leave 0 to 0.36. By ability:

- Shield Bash 26 (0.51).
- Pummel 25 (0.49 and 0.52).
- Kick 31 (0.50 and 0.52).
- Gouge 19 (0.55).

Ten of the 101 take the ability's own k, 41 the white-swing k and 50 a looser k. That k is the median of the same mob's
white swings within 30 s. No mob ranged hit falls under 102. The smallest under the buff is 134 before armor, and the
smallest of 7,526 in any state is 131. So the cap on a ranged hit is not read. Stoneskin Totem holds 3 specials and no
ranged hit under twice its amount, and no tank wore Gold-plated. Stoneform Shoulders holds 25 white swings at 1.00 and
one ranged hit.

Three Physical mob abilities take no flat reduction:

- Spikes 14104 has no SpellCategories row and is a damage shield aura (94 hits, 14 tanks). It reads 0.903 of
  unmitigatedAmount with Force of Will on and off. A 31 before armor lands at 28, where the cut would leave 0 to 14.
- Shield Spike 12782 is a proc trigger aura (54 hits, 24 tanks). It reads 0.900 both ways.
- Knockdown 11428 has DefenseType 0 (32 hits, 18 tanks). It reads 0.861 and 0.863.

Mortal Strike 13737 (6 hits) and Maul 1242907 (3 hits) read none as well, on too few hits to settle. Sonic Burst
(DefenseType 1, Physical school, 11 hits) takes it before armor, so the DefenseType alone does not decide it.

The 318 reports of the specials and ranged hits:

1b7PdYR4HhDXBGT6, YJPVatA7TqpZjb6B, 9zxHaWbYT3gqDQvF, FVqQab31p7KXAJzt, h3VmpYZ4Gt6xNJC7, bF8hVwJNDT6HyRWt,
cb9gzXjCK3BfH7qM, Mxd3G1mcXFv4RfN2, Xy3tw1gBKbmqZjn9, CxTmQRX2ytGcwA9r, j7xyJdLXHZNA6PQg, FJdrDz9w1Vxaf2cT,
6xnwM2qCN43Tv8Af, DBzk8qw4yFWtb9rd, 1MA3qWLGa8v2hdXP, xfWNbt8yZKzcRPjC, 4ChPnBrVK2fJLMaX, RGDd1M9QCkjFpymY,
4vcn3WF1RxXf8VZt, Q2PbD38mAWa7TzCk, M71jtPDgcNR4fq9T, VJ7chPDkjLx4AN8m, CBGfNpnjv2ALw9Kz, gWpPrhyZ42qkJ8CR,
KHDZjxmTvG32bpJc, AwjKkm6rcg7bDYCW, B8L4cXdvATjqZRJn, Th61fCNHVRx7zgvY, DzGaRHQ89xL3Yfdk, G29y3QBWV7XDR6mj,
cYqkph6wnzQyLBJT, mwrDFNLdhgJxAvct, PrcWByj746kYq93v, mCn63gBZfLFHaWr9, hk4zpt9dA1DbP7Bq, fYTm9aRnj87Gv6kW,
p8YfLqgRByAaZrmc, qth9C7PrjnZX1V6Q, VvRNkLTq867HMwn3, QHqPwymAX4rLv6at, 6hDJQWTXwBr419AM, QbhWxjGRkF9Lmzq4,
c6NdqPkrLXG8KVTp, F9bgjZYDQ6fqPaLk, TjRnfNbzpXH8VwPD, ftqKjgaPmbNvM21n, XHCPnJGcKfZrhQYA, mawXHWz7JRkx9FZA,
ch87CPWVqaxZYfz3, jq2PK7vmkVBcQNxH, FC4wjyAZkdp2zvrT, KpcADW3GwYqXzgM2, tXzaMRZ9Fj7KcN1f, dfXzhvRb78AnyVxG,
vHp9QagZGFLBM7PC, kvCd8J41RrZ3zXNp, xc3Z2YnNwCgaG7Vr, q2ZdJ13LthwMmyDR, 18NRV7nL6xh9qA4H, z7dxgt4mMVGLThCf,
f6HGnWcxNgk7MZJa, RXy8HJ4g7KxzQj1C, qZKvkNVHDYg1xhFm, G6tcKk2rJvQnA3gP, DcyQ2gRV1P9dNrqW, 8Qp4nrZNKaFzy79G,
JZLXKHRYna3QMND7, 6ZxjBCRVMXWmF7wp, Kjk8dnN3y7BDhYAg, ykAzP8GnZ49mHvYM, DwY13bHMCJWQhaKB, 2jL7TrZMxAR3khbt,
81rnYqNT3djhJFRy, PxgRcqaK9bdWjTGQ, QZ3hRyAMbDrj9cHz, axADtf8Hv12YFwpK, tMVQfmwA6PkKXnxD, 9QKHCPLay1fMvtpc,
DznbBXTYqWkcRy9A, jGmXqwPCg6z2cAkN, MAcatzW7rKRgLP8H, qtVTQpLYmZRDxr3J, 8Gw9QFyDmaHVAJ6M, 3VfFmBYjzvhGH7py,
QXamf2TH1q43Arjw, bTNXKRBGcdQHVWaL, 28mKjfgQBGvJVnW1, QjX3NRAGPqJFxV4v, VdHgfKpqkFBQLPj8, gnBdKW9myaxzNP3b,
KRZ3XVd4C7QmW1hP, bNvV2YCTJxrdw9Gk, hw2DgmGaQpKByqj1, X138QNDngdVHkKWF, ZBfqYyPN1kwmJHDA, 4thjWV7Xbz2yrxBF,
qL7cBTb6vKjXtpWJ, MDk4wyGC1dbrY8cH, 2t1WgbHT8Kqdcj7R, tMv7DFn2H6Gwmb9a, kKBvcq826aYPX4W7, MP2rT3L8tYRJWZKj,
byKwCtXW8g1z2LDR, pnAt9zw3Nh8jQPy2, 1aM8GxnBfXmWDJkV, QFXMdZ81kjzA69KL, 89bLXH276MyragFP, Hb1MxFKkcJZwGLmP,
L7tdvhcYjgwHTrMz, 6CVPtAT4bdhB9jGR, HWDA2mGnCzL9bhpf, 3CXr8BZMjQV2P6zA, Bhm1dHcrJtR38MDL, v8tw1Hbd6MaWkjQK,
9TtNqcjaBvHFYQ61, JLt4PFa2qTYKh3XZ, 91wXZG6pN8CDanmR, hWYGMDpr1Bbc6Zzj, GFQKCHpt62M8rRdg, TXGK16YwMmcyj9Cd,
pBFcvGPyjmAXg41Q, LqRa728dk9CfhvtP, VPAaTzQjxp7F4fGH, YfxF7WykaNtd13wX, TmpqMftny1hV6akj, Yj6tzdvfwGD3XaMB,
yWVvp3q6f72Dkbth, xCX8YjaRrvKq6tfg, 6FbcqMymaBDk1dWx, 2Wd93tJTkAYDyVQb, Vxj68RbmkJh9TcZX, c2HF3NWbaGxjfD47,
36C2c1pDdkmbWVHT, TnktYFprB2WdvRgZ, jfbH9rNLaMV1y42v, pynMxHKC9LYGF7qg, VGhX29mL6ra38qd7, g7JdmafLXQZC1zW8,
VgmapW6THJ2hCrzY, xcpXMhYDnVKwB1N9, f6XP1Am8hvQrcNW7, gYnp4AZVXFLKJGRW, b9VpCT4QgYDqxNKH, xbhfCcYzBdqJAKDT,
BXDNYVpvMtACK93c, 8G6vKTPrMZyzWqRD, Zf2c1PF49rVDgjw8, HD7wtn1vG2bCAK3z, xt7BwRzWVvbKJTXp, G9NmY7ARvHKyb8Cn,
6wJQaGNDcmKCYpyB, HhwnDJtfLGZy9TcN, wCFPYVcykNZQKL2t, KbFM6aRp8ZPf92WX, bp8jCcfTa7g2P3xX, WLGy4qAtFxmcrfw1,
zNXHrnQMfWaZpy3B, jBahy1VdrZAtmPHz, nhv8xkLAa9FW2M3c, 1GzyVFrPntN4wqT3, 3GrqwxDX9BMnTR7H, PC1M9hHgNxzn7VjF,
QRyTnApLMDf71YqV, rCJPf73AF8HGXhzQ, BcC7YhHLnNxK8P16, 37F6q1AXnMx4CaZz, XV2KLGbtZpNPmMkB, BDHNLb4fyMVzgpmc,
Lj4GJnrxKt3mCHf2, h4JXmPQDqWL61Cyc, ZfXrLy2MdY6kzah8, vC4PN67gzQwqkRtG, cwfFGZmXJLktrW37, 6rLan1dBPqFhNYmJ,
H4nMT6FVBwXmJbP1, XVGLhJMyQgzbF4rH, kJA4yvz2xGN6bTmn, ZBXTKqHYa3QfkNxM, BXLbtpMR6j7fYyKq, bWRrmTpMycdvxhJa,
JGTVprQdtP7yC2M4, adwfGCJAYTmKV8Hh, VjFXGq16923cYgAw, XQmMHk8y1JxC7Kq3, kZ1ztTH2hxFcqDfp, 6YtRQVy7JH2LBwkx,
LbPgnwx637h8JypD, mGkNCyPt2cHbT8QF, tyLhZXn9DjMJrabm, FdKc7PYDwrNZAnpq, LP1BkVKvbCc4GJpa, 3vF64ZYwGDBthnc9,
M6rqJ3BzDhfwyVx7, B1WXm7QGV4hdHLbK, DbQwz3av89BpZYfn, hnWavgKQt3ZXLBdV, xwtp9MYN2yqAFTj8, Lk3rDaH67NXmgGcy,
TFdwYrLxDqKg4pGt, YfMyHA28Wq4h6Zmw, XgqtKv2zpLGCM36V, PjfKAXdcDav2V7Wx, TLj1tbDZBFngW46G, zcdXFhYfnRjLB2TA,
24aNAYJpqbw8BZg6, 8YKPtj9qzGfgxRwp, GPb9XzKHda2MNA8r, rRPZwL18VzmJvakH, q3Hr8jghPC4QvV9k, kLnmy6N81xJH3Ddc,
WwxPA8gJ1ZBrKFc9, nqBgxXGVPZD9rTk3, Zw9bfpN2KXgJGjLa, nZ6h32rb1FvCLMmN, YvZ3CGFnzPk4rJhV, 2kcMafz3ZdXnt86G,
nNprfgPw6V2HQhMA, 8VhQt4NWJ1mrMPRd, LTBg9F2myanCtpxK, QRGNbq3pH8ZKjJAB, 7rZ3cMdWXHwK2vn6, v9WLJyYfwqNVcMPR,
BYJQGhTZbc3fn4mM, tx6a7T4XqvJVjRMb, d4QwTBaVWJ61gMPY, X2BHzGg93h1vbdM7, 8frXZzVBdthKqmap, dt8pX4hq7RFzKYQJ,
L1HV6DZB8gYwKja4, 3acmGYqFhJRr2Qy9, p7n6YycZLtBGMx8N, J8YH1pCt7nWbcQha, kjGgzv6mnQxRw9WF, b43N6LhGa1FjXcfw,
bMVJtkRrhZpYfa8d, a9ncj2L8k7CVhN4b, pq7tYv6FGXhjzfxR, L6qnrh7wFf289NGv, 1kbMHJnC3cv4jhRA, 29tpHdVyKTgQAqCM,
Tq2Nt1p3cKJwn79R, NAK8CyqwtV2RbB97, BACYmQ13942MgZwk, hFbL7n82Ta4vzNZ3, cfrCmK2dZ8XMPR4Q, McV8Kq9P4rLQpZhF,
rhKbtwNGmfvBjY1a, ym9qPXgbpGBVCnrJ, chny18qLvaXZCGz4, Pn4VmwMyJBALQZTc, 2TvqNHmpnGhrBk7b, Jj3KHZW7wdFTyLgt,
bRXTDdAWxkn4hYzG, pWkGJH9gh7Rjw2DM, rTcFgPqB2RktaQbL, FrpBcP9M7mNYb2tf, t1yGxzP7L3Aa6CQr, AQw4CPMyqaNpzKfd,
rDCpd9J4jPFtqbWM, DBr1v4LafqKzAdQb, jBZ9mvHxCpGWDt2z, BqjcKyxXYp6f8bH3, jrzv4GRTAdfa9ZnH, 1ch386M7ZN9raCFv,
wRBLd8bjVnvMqKZ7, Vc1NqHTMg7kwrCZ9, B9LgbXrnjG4w78yt, pPqJfKV2k748Ldgb, R16PDpqXMHfF4c28, n34YABdDfXW9Rr12,
xNqdkFAXbJwyHhcp, RhpdPY6bLq8N3x7k, LRZNQ3HWCKwPbVqf, 3P4tmnWR1j2GXKZa, Hk2aWJDcB7zYAPC1, MpaBFLAfqTb7dzcY,
29PYjXLhFrMkwBvD, JC3waXhZjQG67c8g, D4fxcgARXZV9tNKW, N79wqY2BTbjHZytR, p62vxGtyAqhgB31a, jV8vf9akMC7Rrctg,
KW89wpQXb6gTPA4B, TkNDBGzgp8ArCfJa, ytrMnbRHNav1ZKgJ, F1CHQMfPJ9LaBR8Y, YMvcthDX8rFP7NBj, GcLFMVzHmqhYB1Q4,
3pfN2bLka4RyW6Dc, hHVqt8Wjv2wk4bmg, Ky82P4FT9rRjYVn7, QTL6MGmBbApZf12x, CFNBhYD2Ap6XbVqt, nzXW6jJTC12w4v7m,
21BPMAdjDtXwT6h7, VAZjF39JMBGDPnYr, 3XGCbk9TQDhA4Maq, C63APp1bwTy8g2Lc, NQMX3yWkpj1PBnaK, TadLyGCwYqxtfKh8,
YKFpWXL1Td7PGwmg, bM2knDj7VNvGYy1d, aDv4xZG3MXq6zcfJ, vdKqNBwafpHgW6LY, zYjf8K7Xvw2QhNAg, F3T8cfDCJbpHw9W4,
GWw12BZmXFV4ny6Y, yZ3xq9jPwTDNrVXM, R3JMNnkVWCDwxyda, QL2MaN1g3Htj6ZWF, 4ZX2AmrDnwGpd8WN, bqafJg6RZAL4P2hH,
aFkCTQyW6HxYtN7Z, ktNawFKnLcqDV1zf, AmTQR8PDqjFZ2kgH, Tg2zJMAW1Lrf4VQx, BpK2gjbGrtxnkNdc, WVj7gKrz2tT6yfwa

## Gift of Arthas on Era realms

36 reports from vanilla.warcraftlogs.com:

- Dates: 2023-10-04 to 2026-10-01.
- Realms: EU and US Era realms, 3 Anniversary Hardcore reports and 2 on Chinese realms of unknown flavor.
- 367 fights after the fights logged twice are dropped.
- 324,708 white swings.

Armor debuffs land through a raid pull, so a k taken from other swings of the same attacker misses. Instead, take each
run of consecutive normal swings on one target in one debuff state. Fit amount = k x unmitigatedAmount + d to it. At
level 60 the attackers meet the same armor, so the fit separates k and d. The d is 8 after armor and 8 x k before it.
With the debuff off d reads 0.21 to 0.38 by k bin, 0.33 overall.

| k bin (mean k)  | Runs / swings on | d on, minus 0.33 | After armor | Before armor |
| --------------- | ---------------: | ---------------: | ----------: | -----------: |
| 0.6–0.7 (0.658) |           8 / 91 |   5.07 (SE 0.08) |           8 |         5.26 |
| 0.7–0.8 (0.755) |          8 / 109 |             6.00 |           8 |         6.04 |
| 0.8–0.9 (0.861) |         32 / 442 |             6.97 |           8 |         6.89 |
| 0.9–1.1 (0.967) |         65 / 733 |             7.86 |           8 |         7.74 |

42 of the 48 runs under a k of 0.9 sit nearer 8 x k than 8. Their median (d - 0.33) / k is 7.97. Era's
unmitigatedAmount holds no 8 either. Deep Wounds 12721 ticks (1,481 on, 6,397 off, k 1.000) leave 8.52 over on the
debuff (median 9.00) and 0.22 off it. Of 118 pairs of ticks that step from off to on, 76 rise by 8 and none stays the
same. Rend 11574 (4 ticks) and Rupture 11275 (38) tick only with the debuff on, each after a logged apply, so no off
tick gives k. Each tick's amount equals its unmitigatedAmount.

Era reports: bAqQZaKr8yJ2dXxw, GjZdnQtkFTfKNzax, GcVwANCP4Zt3bXqv, 7V9XTLwzv3chQKnH, PBGtV7qFzTNmrjv3, yKmhq1Lc7JQHaTA3,
mLHqtkYFb7fn9N6c, 1wtdrgBT6p2bPGCD, cLXmDpTVRjAYWCN3, gA2bLxmNkdpRqWX8, hVtPQZYA6fnyBzNc, pJMqz391bdT6PWHr,
VcHjhtn7Z1wyGvgK, jFVTN28C6rJ9YxfP, znt2NcXDABh8WdV3, MFKjywprZ7J198a6, 9jzxYAyNbvK7tJcm, YmPJ4qZcrbX7ykwV,
CjdaKzVDhmbgHfvQ, 8drHW19qYpK23Vhw, nTGdfAHbjZWVyqzR, 7TmXWC234xFqkRfY, D9vBqHfycPCmAFtw, bzpy1PTx783YtHmk,
qVvTAzjXDadZ7wtf, 2gMTqfwracy64PWt, HhM72aQk8GgPj9rW, KGMw3f1TZkQnxFBc, JqG4YtWXwApvL8TZ, 1XVpPD2hRntg3Q9c,
L1PTGAnMDqbv6RWZ, dx24jb9ZkVWyfTGr, NcmMnLb2hRDrJGfa, JjVR3KHAhrcTzGxY, zrbWMYdvahLn2AH7, KtLpz1jTPmadvFxq

## The cap on other flat reductions, on the amounts together and on a crit

None of the 124 window swings under 102 holds:

- A block.
- A second flat reduction that logs on the wearer.
- A Stoneskin Totem summon in the 125 s before it.

4 of them are absorbed in part. The game files hold 24 `A_MOD_DAMAGE_TAKEN` rows with a negative amount on Physical. 6
of them appear in the zone 3000 reports from 2026-10-08 to 2026-11-19.

Gold-plated (1291908) takes 15 and Stoneform Shoulders (1298231) 60 off the next Physical hit and then go. The swing
read is the one normal white swing within 30 ms of the buff's removal. It is alone on the player in those 30 ms and has
nothing blocked or absorbed. Here k is the summed amount over the summed unmitigated amount of the same NPC's such
swings with the buff down. Those swings fall within 60 s of the swing read. Take k from 3 or more of them, holding one
ratio to rounding. Count a swing logged in two reports once. Gold-plated's 2,597 swings come from 323 players in 322
reports (2026-11-05 to 2026-11-19). Stoneform Shoulders' 100 come from 25 players in 25 reports (2026-11-14 to
2026-11-19). U is the swing's unmitigated amount and F the buff's:

| Buff                | U over F    | Swings | Players | Amount / (k x U) | (U - F) / U |
| ------------------- | ----------- | -----: | ------: | ---------------: | ----------: |
| Gold-plated         | Under 0.5   |     45 |      40 |            0.545 |           0 |
| Gold-plated         | 0.5 to 1    |     94 |      62 |            0.564 |           0 |
| Gold-plated         | 1 to 2      |     31 |      21 |            0.537 |       0.378 |
| Gold-plated         | 2 to 3      |    307 |     166 |            0.604 |       0.588 |
| Gold-plated         | 3 to 6      |  1,725 |     295 |            0.790 |       0.776 |
| Gold-plated         | 6 and above |    395 |     166 |            0.878 |       0.864 |
| Stoneform Shoulders | Under 2     |      4 |       4 |            0.513 |       0.229 |
| Stoneform Shoulders | 2 to 3      |      6 |       6 |            0.571 |       0.554 |
| Stoneform Shoulders | 3 to 6      |     11 |       7 |            0.803 |       0.795 |
| Stoneform Shoulders | 6 and above |     79 |      23 |            0.926 |       0.903 |

A swing under twice the buff's amount keeps about half of itself, the 139 under Gold-plated's 15 among them. The
whole amount off would leave none of those. From twice the amount up both follow (U - F) / U, 0.01 to 0.02 above it.
That offset is not explained.

One fight reads two flat reductions together: mb8FgjhwVTLZ4q1d, fight 7. Xorothian Imps swing there for 55 to 99 before
armor at players under Black March Blessing. The Blessing is 23120, 100 off for every school, an area buff no unit
casts. It is down for 12 s with no Stoneskin Totem alive, which gives k for three players (17 to 22 swings each). With
it up a swing loses a share of itself before armor, neither 100 nor a half:

- The shaman: 0.24 (105 swings, a line at 0.250 x U - 0.8).
- The hunter: 0.24 (66 swings, 0.259 x U - 2.0).
- The druid: 0.22 to 0.30 (373 swings).

The shaman's rank VI Stoneskin Totem stands for the first 108 s of those swings and changes nothing. The shaman's swings
of 85 or more lose 0.242 of themselves with it (17 swings) and 0.241 without (36). The hunter's lose 0.238 with it (11)
and 0.236 without (18). Once the Blessing has taken its share a second flat reduction adds nothing. The fight cannot
tell one cap on the summed amounts from a rule where only the largest reduction counts. The totem's aura on these
players is not logged. No swing in the reports carries two flat reductions below the cap. So whether two amounts add
there is not read. Why that cap is a quarter under the Blessing is open. The imps' swings get through the druid's armor
at 0.267 where most of the report's other NPCs read 0.37 to 0.42.

A report's `unmitigatedAmount` holds no crit multiplier. On the Gift of Arthas enemies a player's white crit lands at
2.005 times k x unmitigatedAmount with the debuff off (111 crits). With it on a crit leaves 10.71 +- 0.23 over twice
k x unmitigatedAmount (102 crits, a mean k of 0.655). That compares with 10.48 for the 8 doubled and 5.24 for the 8
added once. So the crit doubles the flat amount. Under Force of Will 5 NPC crits land beside a steady k. Four of them,
157 to 410 before armor, land at 2 x (U - 51) / U of k x unmitigatedAmount to within 0.03. One of 499 lands at 0.72
against 1.80. All 5 are above twice the buff's amount, so whether the cap sits before the doubling is not read.

The wearers reach the cap on 10.9% of their 566,734 normal and critical white swings that deal damage. Those are the
swings under 102 before armor. That is 2.2% of the unmitigated damage. By fight the share of the swings is:

- 1.5% of the swings in Blackrock Spire.
- 1.9% in Blackrock Depths.
- 5.5% in Scholomance.
- 7.5% in Stratholme.
- 68.2% in Krol'dok Stronghold.

## Reports

Force of Will, the 370 reports with a proc:

kW9V4CMKfmBbtrRH, 1b7PdYR4HhDXBGT6, BYyqMbfxpZ8nFhJg, LQG6jWCnAP1gwvdt, Z9y8b6WCft3R1nzh, jT7NDMWFfhKk1bdz,
NPHc3azxL8bmgdpF, NRK61HZcDdJkrwXG, 27jZGhfHgp1LR8MB, HWC2c1Bq3kMXz6Ar, YJPVatA7TqpZjb6B, ZMBDHxvV68jPdQk7,
PRrfKLbYXQdqzDjv, 1hRZ2v8PwKWt7DkX, c6tMPWv4fG2Vb8HQ, Mg2ay1xDjkYpBqRX, FMzkb2KrnWCYt3dZ, F3BTZGrW48Mp6n2L,
VT81WfMQFg4z6Cyj, Hwq97xLh6gv8ZPrY, dfAPgkrq3mJNcVvt, rPpHYfq3tNnwJRMd, byvnpga9tMq3BfX6, 7XK1DyrJ2TfAQ48p,
8jzXTaqr732V9DxJ, 1TZvYG2tfR9wVPNH, M2RHxFDymYWLnpPh, bg169rGdXTzDhLnj, 4nkW7JDxV12waMfr, JArH1Ky9zdhVk8RN,
CWhG6LyXk3PBHdMQ, RTfqrCdVvLGYzj1A, tA13MXZ8pLDjqcxG, z9XbfMRh21Fg7QjN, x3njCmpkVYf7WDgh, 3R69PBjxZvcfbnX8,
QNwkdxbMvWmrqjAY, 4DmjXGdbBQTKP6zr, 9zxHaWbYT3gqDQvF, 9h3cXRZ7LfM6gPwb, FVqQab31p7KXAJzt, aFMwqH32y4DtGLTN,
HxNMb7JVw4pGP6dn, CVfpgcNPrMqXh68b, pdkwZJNqWKCarQx9, zCyk3LFp4XZwaQBd, nmwM719fpABxvjdz, K3FqtCdPbLYxBzM8,
PtmYHjkDrqhdR9MA, D463FZBX1C9maJ7b, KG62VXF3a97CxtAg, tCnKQrPVv9Z6qdGX, J38xbrFytgM9p1LT, 6G3gb8DwtJFXm4f1,
xqnmW3BDpFb28cJ1, VYBjgJx8aZtRhmpy, zmDY4LVX7N8vh9aR, RtZaGw26kvVcAjK8, BDFj9VNrfXhxwQT3, GZzaJH1QVjMKd8qA,
zrALwGH82WM6Jcbx, NXMZV9xjvWpB7GtP, 8GNt2hC7v1rWRXyc, h3VmpYZ4Gt6xNJC7, QAgrxLyh1CVwcf6k, vZqVmLYQa6jwP3A9,
QczFgrTbG4CPpB3n, 7mnVXCgpyxkbtZGq, 2wMznDRvmkpbtHxA, Z3qdRnrYyXtkhLPM, hZGvF2bkQ37gK4wL, hHZTNk2zgLjDBMx7,
xTdW6NpRYKrM1Lyb, MR8g1PhjbDN3tpkv, nJqw7xa3BHptg2hX, AdfMXDLW29k6pGy1, D39jWq2CaRgbh7Jv, TA3pLxKFXQ9Ckm41,
T79Cvazwp2V8GjQX, 38bwApgqTf2rh9Pc, 1a3Qn7JpLk8AH2hV, FTQ8g6cvbyZ1wB3m, X6Hp4gDwv7zftxMC, PdNq3JxntCKgavkm,
jTRbQzV4qyMvxp73, ZRHAwVNzx7MkyTtK, 7ChZtckBQRfp3KAD, bF8hVwJNDT6HyRWt, gcxh69fvXWGtbRaV, 17ymZpJ6xFPf4Raj,
bcp2G1PHy3KWNM9D, Wv4QYA6C7antxKXr, pwmkX48DKCGFZfvn, VjrAGFkTvNy2W98B, FkBxY9zn4faM7jWL, tFm4dXCGDwznQ61a,
8zGhrb1FcV2xnBQW, XQkavwVbDrLKmhJ9, j6XFRzHxTC1kvVpy, dvkzFtPH3WR9C4Km, Mxd3G1mcXFv4RfN2, Daj7G8xFX3bA2CmW,
4QJzfYwDkXFrbxgB, h9nNL4WmZfjHzvB6, 3mwdt9jJF6Tyb1q2, GbvNW3tAP68ZpmcY, yHRFJ8kn9vQA4YLr, GRnMHmK69BXfWVTj,
2VpbrfHatzjZFkGP, FHqYCNcKntvDAjxg, HKY8mdFptfNkDgwb, ZDWyQGqFBvagT7kA, YCbcQHW378fnMvXA, HMdLhWY3pNbnXPtF,
MC7jkfvrpcbyTQ4x, q9dHhDJMk1btXpg3, RVkGfcrbZ13MWqQ2, vGJMahXtgTzFRmCQ, X8PH2CG1hMkcfxYJ, v23ytJHDz6QkbXnN,
VK83G7MdBhLRFAfa, aHKFrZvJgBypW24m, gmKvNqHFJLZXfdnP, JavZtXcdp9WgLQ8x, CDKVcP6ghZJtv8AW, DW9YkdvyrjtMBQnf,
HkfzanMQcVptAB19, B3MA6RjphHCXKQmW, CqM4Vnh831tFgcYw, YVWgj6ra27PvmNnx, 1JLq46yg7wYNhan9, MB1yTdQ9xmRXPaK8,
nJDNV6Md3bqpXZT9, 1z6PXMGdQBDvrCqx, A2YGVnmxNFPqk7Ka, ARFXzbqHDpBLJdhy, 2Cg8R4ZMz7HV3rfN, M7cz2xknrqXVAKjD,
Xy3tw1gBKbmqZjn9, tGBMqP9JQDj1vCr3, DH3dT6tYLKmMrNz8, ZG367WYvCXqhr2ky, DNc6QALhxmGbCH3Y, jrPWFdYfQNz3xG6C,
CxTmQRX2ytGcwA9r, fNxhtGQYCBnPbzcp, BkH7c8WTzJVCQqyZ, QD8ypCXWJcv9Y2B3, gpXqDYBNbxKc1y7W, Zxvmb47dcjWCQAF6,
aqZnYb67BPjLD1mg, dCFnA2kaP9MVYNhc, 71aKdZW3xFHLCT8P, P6GLNM3n27dtcYJD, 2hG49JzynDkwMVCY, hamTvL4wFpx6nYNj,
pDKQwPRxqjzNkbc1, naJFzXZPWbR9QAgt, tTRm37A4YwgM8nCG, qprynNbXtRZV4DHP, xzhQVR3dHa7vWZ1y, jBwLZh7p8QVNkX2T,
tHzN3kKbaPpVW8TY, j7xyJdLXHZNA6PQg, zNTQ4WnfhpcYk9MH, gBK1ZQAP9aDTMhJ7, a6GB8AKFtcMLTrhP, hWJLtqnXbzwG1TMD,
N9PGBMt7faY6W2J8, tkPZYqTRgCyWG3jM, wqaZjCkvGPMDt28V, 8xjZmDw2LKv9bckh, 8rAWbkX93chqKjFG, FJdrDz9w1Vxaf2cT,
8bWVvtJRXFQNTAjc, zvjKa8hknGcLy7ZF, 1TBKn6pMtbQHfDdw, 4CVrTcXtBf2yAYH9, R1g7q2JAnwzdrPvc, WhPpmnzB6rR3gD4Z,
9GJNhYFB1QnKqzty, 3H1fvFaqxRL79PY8, C2xQXzmFg6P1Vaq7, pMkPWzaC7wf9XZNt, 4y6Qnzkw7GHKcVDb, 1VpHn3kYq6B8JMWw,
ykz7Bdp9avqbAjRV, Wy6TdamAk4ZxJ8MC, P3QtFzTLVp1aWBbA, CfdHgJAvtMRhXNGQ, WMy9axzfg3jKLhYc, wDGP2BrqpYvgQxRc,
rDYW2wpQ4bBncAy1, 26AYbFNQzMZCmfkh, q38PjpNH9WmL6zCd, KvQYAx8bW9FpVXdB, 4hQkw2BmKJGd1XZ3, ZKphvLAPfVxNCX6z,
rqjzTHacGgmF27Xx, 4pynYMkBdVgRDvKH, NphMF846ajqQWAZg, ht9mXk7AM24JdGRH, 2WkFQGcDVYwpTMJ9, 1Y4NWLka9pAJbB6G,
jkcbfRxrPgvWqwyM, 1GWa2FTw7BDnhA9v, DBzk8qw4yFWtb9rd, 1bgXr3HRqG2cTnjQ, p6mVRBzvWMqnQZFc, JQwbjnVYyGcP4rg8,
ZhbCF1LvkQ9gBAMy, ztby6Z2W3nJmT1NA, pLYdFf8zbqwGrcZK, p4waHBZgjkA9mDLn, pFH4amZPxkBhyTtV, R78CFp1D24jAatwZ,
ybf3pCJXnTQD2V9G, g4KqJfjzTN8AFQCr, nbLKdYfXHDam79R6, DmjBrYd7M9VZwCHF, B1qcTGpnHCrQ64Xa, 1MA3qWLGa8v2hdXP,
DyY2txcNwvGk4qpJ, 4ChPnBrVK2fJLMaX, xdFjKnGbC2caDhPJ, tmd2HZRwKyMFPQqz, kz4FVdBRqpJwj8nx, 16GhDNRmVn8KWjBT,
KcLtDQRdjbrxyqXJ, GHK2gB78FMVCmPfW, fqNBazArpjygDXhZ, 8mJtz4F6gTfpw1Wq, ZJgFdtvGTYQVCqyb, jKQDqkwmx46ZLBFg,
RGDd1M9QCkjFpymY, 7KZzkbdXjBHGWQJa, zwDb3yF98agvj1kA, HNtn34KXCMyDrQJj, pzBvhjtCD9VRf2mP, yCphrBFqdjgb8Nm9,
Mmp1crXk2BwRb97D, v19wAVhZBPacHQFL, k7j48fCpbzDKXwLc, F4kZ8RhXvzx1CQDG, wj7k1zy3QLmBNY2t, B4QqHnGXwzpRfaYW,
jfHwWDKtgdFxYznh, LQ9zMDqpmknBgAX8, dyNbRtmWjgT8xfMB, aYyJ9hdFwXKgDk16, pQWjBPM2XZ98CA3n, Rr1GThF93wHadWcx,
VJfPj3WbCzvLmQnA, 1Wc4yTf2MQPxwXDa, R2GxVLZnrkh1m6Hp, 4Tb63aXJykLnKWgN, aLwy1zjnrYFhvpDq, QXWcwaGZvCKjJFM4,
rf4VFwdKH2CjNPJh, 4vcn3WF1RxXf8VZt, 2fFYW3BmAjDRQxCg, 26j47DAXZCgwdxKB, fCB4wQt3NWm6k8M9, AKQPn8Ha7wG1XJVv,
LXPyfNtDC4mhVQ7R, zpw3WxckYDjXBJRy, 9R8rhcAwz6V17fpF, nAHx4Qv6ZaJ1VNz7, xWDkmwXKrRcdM7Jv, RJGVrNbKj1vXyF46,
tq89RC2Tv4jy1WcA, TzQa7YAycKWhrtCb, Xfbc1Pa24xzTBwnN, JcmNfbzKkq4prQg3, WYTNrpf3VQZt7Xqw, LYw76XG1CFHQNdJz,
J2tdqRB9HykWhGgn, hDJKcgjxvWQfHt9M, 1Tf47h2MvyczZbVK, qcWFJdjk3Mx6YK8B, tpKhjLGfwCzb6dA2, FHVZr9P48Wp1QjyL,
KtCPg2xhR416AvXN, 4D9aqWFLJVvn7bYx, RaTGbvyP3KxH8YwN, LvDw6BjHCVGgzJyb, HD8mBq62ZgkK1yRT, Wn8wHhaxy31MLzjp,
MgDw2bXrKTmWaLzY, Zz3YcQk69P7N8rAn, Q2PbD38mAWa7TzCk, Xn7WZbwdcp6jFP8B, PtKXrwfj8zBHm2Gy, f1WqtFkXGn4pBzT6,
8dxYbPNzVmFXvWjC, qbrGgBZfzLHFW12k, 8GFRaPBnKWf7Qrpb, dzgfcTtLA1v7jDZ9, aT2GjdRqgB9HtNL1, JnQNajVrBKq9tR17,
Ycq2twGVavTpMn13, 3aXTp97wjCWNxMhd, QwYrJ4VPjyBkRbft, vF3fwb7aQ9BgGmWt, Zvr84V1Y3Gpg6n9H, a2m7tvgYdbw3jVTq,
9RqNnvBcJp4fdX2h, 9tjaL4MdpWx6rmhT, M71jtPDgcNR4fq9T, tg9xyavcrR2GqhLz, CA9rN6hjpPHFdMvB, GcbndBCyf1N9m7YT,
vyQrDZN7RX82ApnP, a6t8yQpMdJRwDvhj, qJX72LBYW1fAx6DP, XM9mHgbhYAzWTjGy, VJ7chPDkjLx4AN8m, rKaNzcYX94fkTCmJ,
qTQYLaD9yjWG4Nnd, tJNYAnRT6pgv9xdz, wBZCxaXWn7TAyFGV, zFJ71HAQKYbv623V, rTDcQk4gGxfmjN1q, Pp4dVW6y1m7bfATF,
h67XZzf2CwTr4VNy, qbtZdThvBCXVcfAW, MWTNLc6jZdC7AXRH, ZDkaQjxTVm2dMgpW, Zb9vrBGFf2a8zgPd, 6hf8JKg9dzxcWL3q,
x9Jty6qTazhGHLKB, xcGfXYvTD6bpg3qt, MtWFJv1bPL26KTdx, g3zGbn4VD2fPycNv, Y74hG9vfj8MbcyCQ, DCWdZLkm2cPJbfz9,
RJXQC67jbzATWdx1, 3jARkacpG1LJgCTN, k1taHbwL76Cnxv4m, fvKDkG9td3jzXT2L, 8YGwk2vfrBpZDx4V, TtnNvmqR7GwpZaPM,
KfcWYGqM8hykpN12, HDmZ4zdFK6xgPCT8, ZRnjHLXNgyMFqpmW, T92NqcgBXaZrKvCm, NAnmwq6MHRdFQ1t9, tw8ZP2krfqXvAB4Y,
CBGfNpnjv2ALw9Kz, Xqkcn3CgZY2ryG1w, 82F6RVYwhapt4zLP, GM97YvP1hdgx8akn, f6Q2vmDkJ7YhAy9H, 3Ra7Dtjhc9AXLCzJ,
rajyY8pFtKfd9QDn, yfN361HMZk4vp2hm, QFqKVZgc6vAJfbrW, Z6Xm92K3zgfrqM84, RHgby76wQXp2nrxj, VKfYJ82cMTktxQzL,
cav7VZrmPbNW3y29, rfvtaC13gNqRx4Az, 7Lk3abCgNpVZjM41, 4zHJh1aptbByGFnj, 6CbKfDBm78nhyLjJ, n7hQW3NYzJwmDaG4,
qKtgYkmZMVjnLBfr, qkctgyRMaFxXVnmz, dK9TAcBfjVmD2n1J, gWpPrhyZ42qkJ8CR

Gift of Arthas:

ZXJDkzHTvMCpFbV1, hDGL1wmpV4WjxbHP, Mz7B1TyjCDahQY9x, Gkc8Y1zZDNb7wWVg, yqFPH1MKv746dQhB, xg7f81w2qvXGL6Fm,
7qPHR6cLn3zGptvN, tcBRkNWrqp29PzJj

Lacerations:

AnPHcV64wg8DThzZ, q62VRcw1m8fyHN4T, t38h6AJQWzRCHwZy, Xa2MfbLKQCPYH6nr, nPLWN2VDTZMz7Qk6, nP4N7AqTvChFQ2GY,
D1dxzYbNMKcpZAa2, 6Y2mMtCzb7ZvQKWD

Ticks under Gift of Arthas:

1TFWH4Yy38KhXMwx, 26KV1wfdJpnaZFhA, 2Dv3WbJrMTCFPVgH, 2gZx9BrGYTNwXRk7, 3HcptdFNTYarJ9wD, C8pJQGXhK6cxgtT2,
Gkc8Y1zZDNb7wWVg, WmAYZ9MVRPqncTBJ, dYwmDcAyqTBGW61g, hwBvpVCGWtH7gKXf, vX6Rpkaj7ZdPA2NM, yqFPH1MKv746dQhB

Ticks under Lacerations:

6Y2mMtCzb7ZvQKWD, 7RaLcAJVWH2nZPrj, BXhNKykZL7MDat8c, D1dxzYbNMKcpZAa2, Kdp4ArYMTxCZWHcX, nPLWN2VDTZMz7Qk6,
vtbdYWr47pPFKQ3m

Ticks under Tenderized: xMRpbWkrzv2AZTN3

Tenderized:

7dHJyYKgf6WB9TpD, pxMq28ANjCrWvcgw, jZhb8VYzvndpKPaJ, zFAVYtjCwbvRdyZn, 2aPGztJXAh974Fbm, 67yMCKbB91fdQtHw,
G6MdmNQW8YqaCZf4, 2qcmHx7QGDz1w8r9, BywJca3vKQPAM7L9, 86t7zaDPNxpRGrcT, Zy3P1DpzhALvR2Gq, KGnL8PNF7Hptzgm3,
B9dxNyPrnGTvDh2t, xmbNFzkq7cPAXJB3, vZ3x7bWPjfwHCgXh, tfX7HL9PmDdwkGja, JncG9jpRwQHhK7tb, 62bNYTtAkfDhZwzc,
HncmhA9J68wYv3gP, T6bnQy7fZrGVMcJv, zr6QacY1HTKLMWBJ, pMHYBm1VPADtKvg2, WNa6pZmGhrMtf19Q, VRvFB8wYK6Qg2myr,
qzvkgcVfWrm9npBy, h9jfxHpG2cynzCD8, GJbzHkj7yWhZ286x, Rbt46n8XhJaWFHkQ, rT3NBYyK1PFc62ax, fhRQALy7dFKwbznN,
YWdVfcBnjRQ9G3gz, 4fTZ768GxtrPNqzC, b3KV8BNhZv7cgjFz, zBxk3a4g1hmM68WD, 4jDvrdmYytRHZKqg, y2YcmB4qXnKCg18Q,
JZPaGbYCX26N4tgm, 8ZzhKBxdkVqjpXtr, J8YZxmQ6GB14yMr9, cTDB8RavNHbCK1Ln, fywxP7rCh6tGnBWa, g3kLNqK82twBy1nC,
A3vDFHYbw1KdNWpq, LNDkVQWKAgHhw6qB, 7nDYbQBv2RcP9Xpw, WcVwazXJKH9gCvpY, zQRvXaZ4ftdMbDq8, A7trQ8ZRvKDz3pgF,
f297FtyjGHmRVqYw, Py6HN97KpFYZQTD1, kvDKAcPqCgr8jn7F, HNAz6LWFJkY9nR8b, Zb6PGx7kaJHAyT1p, L2qKn81pm7jYkT9t,
jHXpwZ3hCRTNGt1F, hmc4Q9jtrgybfx68, Q827z1cwdtMnC9Dm, yjwLb3N497AVkRZf, H9VbtcRZJdaKM4QD, jxpN7FbH3Vz69QyW,
9L4hGr1bwmqAMnWf, bFVtHL9wGnxDKk87, KaVy7MjgvAYkBqFr, CKMFxqyLv9Gz731g, 6JKtQY2rRh3Nnjxg, mcATkq7RYvrP623t,
4MFWJ1gva3p7CjZ6, bhHyGVrP7MkJvtf6, rQMWqbxzVcp2Gn9Y, jtgZTL92cpQV7Kam, VAZk1B4wn2M9bDPg, KJ3xfRDvHLdtYcPG,
YkCwMAadhF48yzQD, 9Mw8TfWtvDNm4jF2, YVPX8gDCpb7B9QF4, 6JPk2WaZ9mcdvxYq, bq3XHZ2YJzGxhRLQ, ycDwGZPHhgQkYFd2,
X2BHnWa94wz7gcfP, MvAcd78yhXC4HYRb, ckxfJYL4DbGRz6hN, 8vC1fQH4cdYZqwhn, MQgJ13WZ64HahkDn, Wb1FC9Km7z3wdaTv,
KWZqJv6cCwhXBAkQ, g9mx7bNwpJPGWLk2, CyVnkj2p1tLAFrH8, pVNAk71xnYgDwqRF, 7ZDxRNanGAMz43cC, AmLpq9xyPrQYNagC,
Vk2BXyHrQZ3tjTJz, BPgkwpnQVfmvr78c, HpFdqkTJYLGNW1KR, Tp3CbBzgPWjKh7x4, jkKx8tW69wg3VXh1, 8GL31HwqngaC4fzM,
3wK4c7n9avYdykVT, JF4x6wzCgGbpjvKA, jHxJyDKtz4vdgXZR, h4n18FVZftmMTKRG, kg2BK6YhJHwNPAQW, Md7V9kmZxBNgr8KQ,
6L43dhP8DbTYrWK1, PMBZjgXqpFQVrb6t, pnmZ8qDtdar9b1KH, p6MKRN74X21z9CHW, fpj6NVGQ94BkqMdm, aVXmGbxtLp3F8BPR,
B9C8TVwHJZk6G4F7, B2D9zYahGJLKbVHx, q4ZYmVXk817FcGfa, yN3Rd1gPvFXkhjBG, BMPxQwDt4NhpnLZ1, NmgTp6h9djVQvq2K,
1YKV2DhvtmbFfHLM, 76P9n4jkJtfpB1Gv, tMZQk8gya1NPhwzG, AxhZmXMvQTdfnDNF, c6YD2PNAJ3pWq1Fk, KMynaR6bF2kzhxZW,
ZH8xt94FYMLWJqbc, BTP4tm9cynVGvLXq, gY6ZhQxm27aHTk9C, dhfTFcVNnGHvamk2, B69h7FP4HTRbWmaV, 68QFLTtpACX2v9ym,
HkfprWKGjZx4LR2F, Jx4GFqzVNn823ybt, T1YnWkgc7VLGdPJD, MkgT6r2q7ZvPdVnj, 174v6wGxA3bBCTzj, xjvgTAhdzmJQNK1k,
aMwchZFXtBdfz6Pg, 63qChvr8Py1WjZM9, zh71R8wP2HaJnjLx, db2awx9Wtym6PYBk, L1VXxcMARG9KD2dh, j6d1mRwzMp4HVArW,
Df7nRMWzaJAbFrZd, Vbmnq8CgAFK1M2t6, yLDtWzQq8NaJRbnM, 4fgDAM8PL2wpG6XY, 27Fr3MJTRdhNBHDt, nf369aFPXxVmcYWy,
Td4GCmfzFJckjZrN, nYwjhN643XFRykKW, DWjBLyVrC12hAmYq, HN9rfJtaAZLGmVT8, j1ZJ2xbYV9d7qh3A, aTktVmBCM4g8vdYx,
QhfFH38GWPJ6y2Yc, kzN31TQBth4L7cvx, gkPw6VGdWYFxqpK4, 8y4nDX7NHvQV6qKZ, CN4FVyDKvYkQHaX6, 1HcD8PyWkFbawzCJ,
b74wA3g92NxtPvKH, mbM7QABp49cfwhaP, Z2RmbDLxXGHgNFJY, Mx8Az2XhNR9PjJQ4, FrH3b8XJZQjLDfG9, wVA1zYmrNKCpvQn8,
CFZ7bqQcWTXLA6fj, Anp2WTCjHa4YLBKd, 4LYCmjDGAbF9dHQ3, hdL9NZfJzB1yjkvx, yDY2brPG3jQH9Kv4, FXQynRhmqdpGJrcH,
nQd4V2KTCfMLrmRt, 2whN8nQCX9PH6VGz, zQydq3xRAZnkh9JN, z2qnbhTND4wctxAK, xv19R2gVDqrpNXzf, AQ7X1kcHrNzDwKhj,
kHVMLR2dtwrjxWD7, pMwG8ZDbJ9AFW7nT, 7gZq4n2M8YXGPfjh, B8AKvLZ6bQpaXktV, xDbJdz2KatXqfNpM, MLkQWdC6hNcm34gz,
Q1TkNaDV8BXf39dK, zFrnw4yAmMxLkZ61, yx9ta7bcdv8Yjw1H, NfK46gDLj8wrJz39, Bm4ZTvKwQWtaD7nd, FqVQN1ca6x7Z4tmk,
3z2aQRWk86GmtDLK, pzhdrVck7vGj8BCN, GLgDZY82zW9Mha16, m9A2MvGDfPFRCWj6, vRPQ237fWm1tFYDV, LdcVztBw6pFjNahM,
2PWL9DB1k47p8MRd, Mv73gTFaNhbGWLy9, rgXGC8LkTYVKMfAD, RbDfMjcTwdCBQKWJ, pJac1fgd8jQk9BbT, pzvJ72fcan6gkKNb,
yCFgNJHXdZqDPKMz, tJAFnvQby9TXc8jf, xPhaCzTjybrZ48gV, rmL73jwRtzQ6HdyP, 2xWwaBRLgQ9D46FM, qDKRc3AxpVkgCWwf,
tdMgqKCmfLPJ8bX7, 3BH2d16wtD9F78QY, r6fZjG2Hx314KJTq, ZTJqNPfRLb3c8Bav, vYbjafXydK2z8chx, DMZPzKB91HJAqLQy,
tH8kRGA3bph7V9vN, cYazq49fdRZQv1bH, FHz1nBG8rhgMqaxW, AXqW386NctdMmQK4, MaXHVZ2nWDJ8z6Cd, Zv6fc3GgWpkX9Bqa,
TFnvh6k2P8zL4DCQ, 3BYFMvdKPgLc4xDn, 8VBhYx6tdm7GMvHK, WjnNbmcqYtkpK3TL, wtzQKj8GP4cJ2W6H, 8RWqvN4tjFHXz1DY,
FWHahtQvqjL3wNdV, ahRLFQNzAYfwT7jH, 1xXd2kGF3BQfAzJV, rWpDA8fghB1n4Xqx, KWFdXvCfR6rVYLcj, qRQfj9HCFYp2MrDT,
6J4ANdTDcpPK18M9, 2kFjvxn3MzRLQWTD, zKmW1p8PgRQtY6jq, GDWLqtcJgbrz1P89, xJRQt2TN3AFmPr6C, 8TKryAhdPfpW7t4V,
adj7kHPW3ypMKrNL, AVFatXcx7yBzN3hZ, ycK8T6mJWr43PpNd, fKGFtND74VBpCXbR, tZADbm8zqr9jVgJK

Stoneskin Totem, the 760 reports with a counted place:

NkcR19TQmhVLH4X8, Nx8YWHnr9hkqdwTJ, Djdh7LRMJZrTVgF9, F1rwvAXMKnWHqZgG, CdxGnj8Y7qrFyPRw, pFARQ4YtJqCP1aBk,
yQxCj74ztA21bnvw, 4CmQf7RxZTWXGP6y, D6dFkhMbm7tw1LCV, y3PRBMXYt9NfZDK6, 6Vcr8QYKH7hwAyDg, bD7WtNgT46PHQBkp,
zMn1jgVfJYxdXkLp, pJRYTAHMthmqLVBb, rkwG2zKFTY6ZMRd9, Wv12xNmaRkFypMCL, KQwZBprnckJ8bm3N, jkwWNBH9G3zyL8Ag,
V6AZd24WzYQPcxqb, dATmngxQrHfKpqhk, dzrKbhYRBa2Wy4mq, AV7JMpN3xL9Ywtrz, 43aHMAFCTwZbjnqm, Dw7PCT1RcqkJnvzY,
4DBhRn8Zzfdm3vT6, AxwDMvThyCmZzjgQ, PZACvYfMTyQa2FDn, RG8zj432mg6ZxTPf, AR9JMy8WBZDPXFqQ, 32TLH9vVcxNwzFQn,
2mr8jH3G7tCWLB14, JmaXQTGL9CVBrkD4, hC348bx7WkApLZJ6, BPhLF8yY2mJKtj3r, JCAj374pdrnqmhaM, 8AmJqPgwR2XM1kpz,
yxhmCYJ6dTbjF9Xg, Qcrwht1Xf3pjmYNJ, PDj4Xg1MWHFfnyrY, acPDKzvVdfxgwhTL, 1DcCdn4kfwJQpH7P, nBXvM31hf7FLWwGg,
ZcmAVRWMHXN6Ga1L, 7Az4bMNxJp2nRvfY, cqrAK8pgHNtz1mR7, mrFNg9RJBMtvhZKc, xDj6rh4Z12CMbLd7, YxFymKjwbNhLrMXJ,
wNQXy68CckKd9tRf, 1GBhzTR8CZwcJfFV, 6kCDd8zJKx1Ta4yZ, b19HGfTxL7R8Wp3V, 7mL3K8JcyCnTvX2h, bqkXHJ6K3NV8WM1v,
LY7gpHKAGchdjaZ1, cTgGLZ2fnYb9rpXF, nt1xXQpYyvGDqm8N, ftjDWaN8vT1XywZF, HXap1w9JYLqDAz2n, XMtL6zgdykpHGAT9,
xLYrjawpvF8yfd7Z, HgphfaTGdF8j6b9x, AGmXnhdJ9CcH8kzb, WbGCLXt8YxcwH2AB, HCvdbR2faypALKBw, 3k9rjMtPc4HTKpzm,
1Yj2ac7FMWQyH436, b1Yw7ckBhVja9FpN, Gqrc9N7MYbCyV6PQ, W38GAMfDbQhPLmN4, tNv61dYPCRFDnMm2, DAqYGd2WxZHVX3yb,
DdvXZH9nhaNByGjR, JWPgHQwmVXd3v2xt, kaMGJPmQLqByntjw, pLg6WDkjbzJaKh79, cfTk3YGvLwMrn8jg, kj1cNYTqGprDWRXJ,
WfxC2VYZHp6zkwh3, FAw1mt7b9MnCpNxa, TYmCntqj4MKG68Dc, zHZ4TX7Fnj9NKGtx, 2xCA4Qg31KV6bDyG, L9GjQd8AfHyRMZpq,
PzDfCG8mR4L3vtX1, T3ZGKnD7PcqdxkYW, 18rtPFkmAYq47Gag, ADznCRyQvmB4LqrW, Brtq69yb7cFXT8av, M1r2cNFGKBdVwghT,
v64Kcwk9bfXhQHRL, bjC8vZfh1c9M3JTk, CKYDdkHp2cnZL3AB, Mdn6xPJfHYh2RKW9, fhPzxX9QkDRAGC83, MdH67VBcJQgFTA2j,
WBXpDkcmynvC1hZK, 4TCPNvYm8MJXZp3w, pQvBYR1Z8LMXkg49, VLxFaKfQdC9mTqwD, WXM1hdLA4KbaYJHj, XfRDZr1MdNqJm6Gk,
RKmpPJhjZkf1VwcC, Nxp8wvcm7YTjRD2a, NPm3bZFztkBhLp9V, awT31rkNjQ7gtZB2, FMcQw7KgbLjhy3CN, 8WF4rmqzDpQgdPML,
GThRYwvzx26gNqF7, YZ1hKgH9b8DFzJWf, yPh1bAn6BapDkYW7, fNxCDkFjbqwh1Ldt, qa3hCjJ1w9yzgZYc, AfWn6NgLxbJ9P4XR,
aB7NcvpT9XQyrDjd, Yq7Anf3Fc1k46yaN, BNtHF4P19prM8Gxd, 8vZWVpdfD9AQcRHP, tBLbzrxyJ2C8ma7D, jhMTxHAnzWkPvd47,
JQVb4DAg3G1BK8Nm, ptKhnx9LrXJdANqg, 68b2wQyB3MRrHNgx, RM8t3VJF2BqG194X, K9fRd1Dwn48QX36H, RKQta7wZBJbv4fCY,
WjrY1pxNv38Fa6XZ, HpWmwnhGNFCk2jYd, Xv2kmKwxAZ3nYJgj, fQBxrTyqt26zX9Gw, 9FTaGAmpDYV6QqdK, q1rnP6YwMWD72dfQ,
rZP8qwmMQvDf2gjX, 42APtmwhNfaKx8nX, 4mgGvb2ZkNc79Pdw, FPLqKbdva4pY2gJ7, mjqgn2BXQbKLHzw6, AG1dKyakc9CvnfxJ,
bvZ6KTY3pGyjdmCA, f4LTA9BGkpR7YVxQ, raQxDgvCRXzGc3kN, b4YAPhmQk17Czn3q, qzpjJZY3ta1yBcf7, a8RcNxjmfVdyXp2w,
VAwGT2HLXmZNbhfQ, 8qj6wKcWbY4TX7Lf, GTVtNYz1bBAkJMQw, zjcabD2A6TtWHXC8, 8WQtqLj6wgfGmYny, VwyW3ZP1H6RTpdmf,
kh6JqDXxy9PRAHBb, rQ1D8PR6TnFYHydh, K9Fwn7CH81vbzkfM, 9JfHCPQVzyWxT734, qzbd2fW16PgpRcMQ, tpTvcBfJH6Cdz8Fj,
1pxF73a4nXqrHR9K, nYa7vm6rP3j4HLJK, ATygp8Gnq3hjYPCK, 3aG6Pf4pzDtJL9dT, 9jzZXJVwp6PQ148v, Nk6X4DhZAMxbKFym,
8PwLADkCTZYVHq4J, YPmbL2Ggfn1648HR, 2WH41MTLznPKRmvw, KT8XZkCD6nFdAgcm, MpFc4tj8Yhvnqx76, kw8a9C23KrDRj6XP,
QzPkRNnWT71rG2mg, 9KvzgHJqNMrAfhGp, VfZY7kQLwTpPXgKa, 6cJAVCrZ3FLT9zph, d479W2JqB68cQPzx, FMzkb2KrnWCYt3dZ,
4N8MrczThbGA6YXw, AP87dMpLm4axKyQG, ATwqPbhkavQCx2fz, vMJD9yVb2k3F6mXg, Hxdm7TKZqDJQFXzy, aDzbqXNJgCVBAy8c,
jRxQ32n6WNtGb4ZP, 4nNkF36BXh1GQzVC, 4X6VQynHdkDBF1K3, Lkz7TfZDtj1nmYMy, dptMfQHnJDxGAab8, 8FkLHnc1ZBgJd43v,
P4Nv9AfZa8j1DdGr, yJn9hAkMrQPYzDvK, jMbQaJ8mXkqPDGrF, xCnXPbMp3q4jagG7, BCx3qWw6dTA4ygcN, q8vTLWa9Bgpwz7KP,
wTAhM4aG9yYxLfq8, 8G3K1TCaq4fLXhHz, t2CLVPKwb6GrQhZ1, 8xP6yC7rLVHtdZfb, Fz2kv4hVDQ6cdWpG, FxcpZfaP2LYvGH4N,
jxZBAyvc8MmLqWC4, NbcV1BMRdY2k7Ja9, rPGVHTDmaK1kZ2dC, vpkbzJjPZhWMfYnC, YFDa7yhx8HbANTCv, rtQwP64YL7GqR1Hf,
btHDxFPjAgCyzLc7, NXMZV9xjvWpB7GtP, JtrVj2cqL3znKNXh, WXvYrG7p1Nw6Zgbd, PMgzmNcF8QXZdwjW, RxLjmanQC9XJyBvZ,
LXNz7Ym8rvwqcHax, 61VcxvhfQF2DRAGd, 7cpTkjaFB3mz6VgM, DQG8gWd1YvBPf2rh, 1YZn9rFqkLz3xVDb, ctAnYvNLQK6F38PD,
4LrMDtG6T8AVRJzQ, r1tJ39Xp7M8byN64, Z1VhLWGHNvQgD9z7, Tby1rLwFvkgRtxpn, 2mTBkH6At4qfc1v7, dnXbDqMcL3pT1mr6,
4ymYb9TKzHaDprhR, VYBjgJx8aZtRhmpy, q2bavD6kJPFMjcNA, tJTjwYNRHzPrW6Q4, LAQdRxqNBwKk3J8z, mWzXqK2kR9npr68t,
Lxy1kqgVvFc24aPr, RQ9C72kFLVNPdpMW, gVvTtLAWfj6mRHrZ, xYL9vR7wpmaMty2z, 7F6CMz3c4pqWbQ9R, DMLvZrTNa1xV4AX6,
nGt1RLYbdxTmFKwh, xk9bWKnJ1Zc3rydm, 3g24PkCNcApvHnh7, ACJ4XDNLKgkZdtjc, zP9LaH1dvGTKCFwr, XhAKfRr4GZYyzkT1,
aAcjGPbyZXNTzR1K, hJHTtV3YMK28NAPv, J2XL6AyZqgpjx8QK, ZpgM4C1DbqVQ3WHX, ra3pYvDdLKwFGB14, pKn8wBZcQ62PyJH7,
RhjnDZTwdGqxbgr8, 18Nf9mQz4RW2aYc6, rAFM4QTbC8jHypZL, BMJxG63gcbQX8tWh, Hdnh1GJgD4TbQkXL, bnfTwVz6BZvPxd1G,
aW6mC48kV1LxY7fh, 7Xx9fnkNvba2RHP1, JArH1Ky9zdhVk8RN, nzTN2Mc96KDtyqHY, KJgwjb9zDrnWBRH8, 28AhM3VGnvFcJ4rD,
q6tyF4ngNfMWTYZB, zA1GprYM7fPaKFH2, jy7Qk8vCNABT6m3Y, QvdrG4Vw8LBXAfN2, YF1tVDkdpBQaXvZL, Wfn9Lg6TGJPcaxK2,
Cqkfvy2Lrdtc47zJ, tgXLJCypHzh8cZd6, JKPwHm7fnCp3L14c, jZ2wqpGyv4zWT9xA, MC2GmHchpfVkNqwD, mZfvChVJXxKpB28W,
zNWxq9r8mPkTGMaB, nfH1DVpR3mvgjhW4, gAm7d3xLQYC1RGFp, yGhgd9Zp6WQMaKkf, Z3qdRnrYyXtkhLPM, Xwp1ybvGjJHVadkZ,
3wdx94CkMQVGmayv, NaDp8bGmJZgKf63y, A8TBJgd39akVwMmz, CzB8WTAZn36bgapQ, JVjbr91Zd7xnv62N, ZvQPn4LthVbAYw6T,
rTZYqFdvcCPyxWAR, 8PyaKJ2qHX4R6jkt, tpX42G3kzFZNHJBd, ZfbY6RgWjx9hmpGz, J9QrvLzMfB36Hagq, dXxjkL84WzNfw7CV,
FVwAz46LYh3nH9N8, qZFxvTQXVBWMJaCf, 9cQz2ymYMgfL7TwK, yKv4LMV1XwNFQj7b, JG9PjfzvTYADhqx1, ZLjg1tQ47a26W8fd,
PxR4q1fAHQp8wzYG, 6xz4k73CtjgrZATF, CxbcdQWmzMrt1qnf, mbTrtRa8JDhNMCkK, KFLjdptc3gqCGByx, qjy3rnkxZbN2tDvW,
tpWza62JNFrTm9hH, Td6bLPxyCFMgNKHX, KZzq7NTcBXj4Ln9r, D4rYVqW7ByaJLdmX, ntaAc893bkmBd1Cg, QFGbjqMxd1zfWAPV,
MT3fCDnYLRKXBJNA, FKmHWv9g17kphxQq, dYzgZkCNJFQAXtBP, dDKQgLW3MFPatynJ, xbJBZj14NWCXrhAm, 4RcnAhpLZ96KfNDP,
Ymk1av3chXyn7BJb, q1ytzBDkYgd6jZMH, PXdvLTcJwhzy78HM, CbG9THJkRBjDmPX4, d8tKg4mbQvkZhJnH, dzBLDHJTfc13yAWQ,
LjA2HFg3PTpZ84ND, hbnaypTcAWmqDMt6, gn7Wva1FKAm8HhGZ, zpDLH83PKwqxVfv7, 2VAWrb67G8KMzgj9, pnfQJ1tMhkwcRyxD,
tmVg9WB2hv3DT8AL, 7dWytj1K24G6ckJ9, nPLWN2VDTZMz7Qk6, k28NjXqp96v1HYAc, VRM3KtXTh2W7kzJx, a2ZkBR4b6HcFf7dW,
BLXHnFRfrhPGYa76, tvkf26qxyBNmJGPZ, Z4w7HKFPvcrTWd3M, PCW1JNXVx2B8nDyh, vatW8VJnyX3GmMKC, vfQr1GhC8HjdNZ7L,
grjxzfTdLQKbnBwZ, XznCM8awybq7xVr3, KLqzx6wJBdWHPZ4m, QTrc1HJj2d69hNMw, 6VJxcqnYa4wdBWQv, 1kdV2TvAWpBL7tqr,
fNwPCVrkyRZM6qFd, HgDdVqRj1YnBPw39, mb8FgjhwVTLZ4q1d, 4bZrDMz8cQqfp9P6, AdGxYrRMvywzb9pj, cJ3GnK21bC7tzj69,
FMaAjHcwCQLkpV32, YAjn4Ltv6KQdh2kp, FarzJZ1mH2ydBWxh, A3LXQbGck8Tpmgnx, yQapY1wXhDmMcZV2, wza3mdhrbgvLJjZf,
aKwXBJkG2bW6tVNY, LDj642vGyaF9wtZq, BCJvdpWVx7tK4Mcm, BCqWn73YfAmZPVN9, AVRZPtK3gJCrzwMj, xVLgCnjDvAkwJmhW,
KGQHdbFCZpt1YX23, rwxQgM38abAcmRVv, xQ6W8rHmCn7AcTwz, DNfvpnLRcPJyMKQA, YHXAcJxWG89pMFgf, 2AzZR61XcPdKgQrB,
KWmCxdQb18knPALV, 8mXaYLBcvgk6FnT9, BwAGFRkxhKpjWqnY, wnzh48QdvRMmYkq1, DpVmH4WRxL72nGwd, VJP9mHdj3YTWBkQa,
GhCgFan8yrxRATfJ, 2mTXwF9n1HW3LZpC, G4m9fBZrjt8gCdpW, dPmTc8p9vKMgtJkw, 8YHfcN1BTDCVvGgM, GZpcK3DfRvTX9dam,
rJb3LkQVwa2CGNDW, 8T9bVwnFLKxtYgRk, wM1d6qj9bGJn8Nhz, QADVqHgcjLyvBWP6, XmpdVHMF9W3aY8BZ, PWzVQpmK7Y28ZjqH,
bBKYFRrH1TnPVgcL, qKAn94haMcgjCwv1, VJZ4Q2KLGNqTx3PY, hx8gnMQ2waXVpLmB, gVZkC8ym74aRKHBj, 2gXTmYzt3dJ4PMwc,
MzXy2mnjLYqtcRa7, AtP7R1aN3vM4xjQq, mt43jMk97ZG2vyVW, 6tgdWjGnDL3N8mKq, 26CZDjqdH93v4bfA, zBr1JQc8KxVW9kRy,
Kr9cw3zjkApXbRyg, dZLYFXpjD4z231mk, dWHFMYj1zfRJAgLb, Jf9LwyAvhnp2KrVb, Vkxt7qH6fmDc9RCQ, Bg2HDytFChpKNP1V,
YMdVyaNtRLxkbPh8, 8frHF64GzAhBxDyb, mVNW7wGbzhMZ2vfd, gHL7ZnNBF4kyzd1f, tApFjznhLvCcg39T, Jk2Mjwf6K1Lpnyh4,
Tfp1v6KhDwJntrRd, vaBd6KrZx8HyGLRJ, 6VDthbQzAJxqpn7d, QnDdj3rkpTfBcmGz, 2aG3Ld8KVARCzrh1, TAyP1xXHrQRYFWLc,
FQnMCW8kRqVv4mT2, 12A94BJt3KCFZrY8, Qb1yWxa8vHCGL7Yr, 24fAZdgMD6K9qx8k, N2m8nPTGJQrj1DhH, YNLAyVFpwtcTWdrk,
2mTdHJaVjC4FYbhX, k7gmfZ69awYr3Dct, MfvNa4CQbRdJVAGW, BhyQMbdx1jcNpVP2, R7NLgmcVzbaZpktd, ByRxHQmnzfhbvtcV,
8r2XyARV6kcZaTFf, h9FNKMfq24Lp6JZv, VkJBAaKPFGwvq8CM, xTkKNdCZMbnXpmDh, 27qdfNjnPDKJT6W3, 97FVRX1WLHqDmjAQ,
h7aMpHbvcydmAPxN, hNLGm91wvzHKq43f, DLR1JAvjKnk7cVba, gqQTZC17pdHhBmAP, v8Zp2QF7An4d9xMj, q3KVJz9bZ6HmBtTg,
kAKR8fMtYHmp2Wg1, yD7rpdFXzxJgNHv1, TCztb2yhFq9mRZ4M, MwVH1KQmak73NPd8, hg8LCKr4cGp7nYkb, NcRqzah1TQjMr3nF,
w82TFzBGQyVHrNqc, 2XZNpQAPCcxYhtkH, AY4Kj1cmvGNq2d7z, wCvhA1WtFnVLB3mX, GMBKTFzhbpgDy3rN, PGXN8fK9FphR1n4v,
vTzn9cX2Nr3HCGkK, 1p8LXjBWrPtVazMQ, xKzXFQwq4LpBvD6h, TP91AFYK68WDgNVh, AdnrVKZNqHc2D3Ya, tKTFGHXcPBy1zbVg,
b8A3MkKZzj6N2PYG, wqtGCvbVByjRXmzp, gPxMKcJ7jBFtnGk9, 2f8Jc1ATWKqV3nFG, qGVkTWva8bcm7gr2, 2ypxfTd6vaMPFZj8,
2Whj4TMzbndBN8mR, zjxyZAgPDBMGndRK, JQaWFbjRfK8Mz46G, JPft9V7kQpaYnyMC, 8rkpCDc9hzKYVGnH, acw6RHFChKXdk1QP,
wLBjrZpV7v3CMFzt, XRJrztAfDK16HYFc, v9yDH6cFXwgAqbzZ, hc9VBMm83TdrRfWK, RkD1F2YMK36hGXBN, 8Ax6VHb3CMypWztX,
MPgTz8CHZKDjwcBq, CDKVcP6ghZJtv8AW, mzZNwpb3TjMFXGgH, dn62GTvrBYFQbWfV, CHxJrQMgPfynDGBp, ycjXJnNkC8pGWH1Z,
BhzZbxyKdrf4tGRM, xRK37aCvtVfj26kL, 6ZpTdQLxYNMF4fv8, qNWpaHdZLBRr6cxY, 4KWV2rZDJMqNLRmT, HqwQhrTj28a19Dfx,
8kjdAQ7mCrPBN9K2, jTYbp6KV9fnBD2mA, ynVw7ZgMx4tjF3fQ, PFGvpDf9WZgcY6Rk, HnGBKJvafjc6tQdp, BD8YvRFrymx4h61M,
tLAcdRaN8x1hrjKb, Pn7j3yhC1vFDKcNM, 7c21XafhWTAdqNGY, tpNByDzWPvrVwYx6, rj4pA3Cw1aNvMFfy, Aqjav1gfrDdXZwYW,
BkH7c8WTzJVCQqyZ, dfD1PZmkLayrtXB8, cQy3BzYNrFbZL8Pw, YFtvD87kznr1CThg, DBQHpyFz7chZRM6j, qcrKJGPvkfhAtdjQ,
2WH4jLt3FADy8fnh, 6wkfxZYRz4gHrGtA, LPQd7pfbjDkYZyRz, pqfK2AgHZ7DnhvPF, HtXh2PYD1VvwK84J, 4Xfp9L3bKh2aPYAn,
1tkBDhXngK4J23xL, zNTQ4WnfhpcYk9MH, Jcqz8grLfdPF9NDx, bvTaYKXPFQJqnB2V, mJZWhHDAt19gaKdw, FPTH8kbn6zvRgaKw,
GJhqzbPxTjRBCrVN, Cz7TcZ9D4x8tQMvy, DJCRPcry8mjpb1nH, rzvB21j7yD9hpaVF, 1h89JnyWjpZxfXdk, F67yxgT4hK8ZnCvp,
WY14kbF3Zqa7Gmnh, bpCg1YmBtKJvA7rT, Jm98RzHKFx3pdvWt, kz9YWBCb4vr6x7jc, hLxABfWVavkM8HGT, QhYmjJ4bHZXcgfk1,
6fvmrHP9dzy4Cp7b, tTRm37A4YwgM8nCG, 9v23hzNwDpWM67Xy, prCfHbFPmDAgqd3V, crtFfPbdavN6QHnX, 6nazf3JNH7DXtbBh,
bM67z9YCKwpJkQdj, JRHWTDakx4mdNtfg, axbF8PtgpH47v9wf, v8thQxgGN7ZFLXCW, wmCW7JvhcP6taxjT, j7xyJdLXHZNA6PQg,
zwT6Yyc9FN7WnhZx, T9aDyGtM6ZKA1Xcd, aWJqbmTz6fcB8HVx, d8T7NmC1tvFbZBVy, NW7A8vwpDybJkKX6, NwHAYtWgyXf7DRCp,
Wv46zL3F1Qc8Jayp, xGbBAMyFKq31648f, 9DVZT4NFcvaxrP2X, MwRP9LF4QNZ63dhY, 9MmXqYP3xz4vgZWH, KAfmrqFHXh7TzdL1,
AhxGmJv3nYDzTW9q, CFRzVcmKkYLpbdnh, mBRL3hY1zjaKqkX4, aBq2rjyJHQY3WvCL, L6h2Q3kMftCpjgVn, qfjNhkrtgabVCJpx,
DyC3KYB7wAZHz4f6, kCfXyg8GB3VADqpY, aL2ZJnf9pCgv6T1V, c8NL6YVXRvhgfkFB, faz6MxnBmhAtbdrZ, fDtYaBcQMK2dgn7N,
4zYkPVvpb9KXLxA7, PhB2bV6gv9mp4n1a, NkXjqd43AFVYpzGK, jad9HMkGz8cTCYwW, VyQ3pt7Hga1XbMjL, Lvh7GRfHXNAYnpV3,
2BHVPMfv94cKNqY3, 1wCQrckqDhYJvb49, nCDZQNWKX3twHhyY, mdbQ1GfTNZka4Jny, mnPXjHcWNFKBhDCq, TBA9wg8R1z7XWFMJ,
cCLTqrRHM4Pdk17g, RD6bnVNTgPhGYCvy, nRv1VCkBbY4APFMh, carnwgjTZ8V7bBJ2, 1mHkTJgX8G4NDMPx, L3yHtpv6hcTYFQfW,
6zmV2XcbfAT41Myn, ypQ9d13tMFJPNfvw, wPy3CjTdg49vKxmq, TNW9rHBt3MD1X8Ag, gDLz1ZAwkX2YPNK6, LwDfTRCWc691Maxd,
FRcWVytAbz3rBkK9, mbgjLf9CYp47RVrc, McP6DGYbrFh7zkjT, a9mp46BWQbwYvNLt, madL1Art92nRQFTC, QCRFhVqmHWMK4Gv7,
f7JajNKbQYLRZHpW, F4HWfxYQ7atgkJ81, H4C2q7tFvm96DJQc, 39NYyDpaM6LFX7nv, 1RVnhHGv2bwDW9Yr, 8TXMxn1VfPvdZtmq,
36h91AnYPjTkbxcM, jFvXRqgmH4QwWBNP, P3JYyjrc1FWgfN6q, jNz3BGqrmJfD9YbW, WJbgywhZnxzGNv7k, YAdaWntLCNyRVgDq,
cCBghykdHNAY8QFG, TnLAmyRdXvz1cBhC, pLtJjx8DCPbHRacv, wdYZbrDagm7cjpK3, Hk1mCnrfZ98hJq3w, AMRnwhKV6JvFQYpr,
a187rMQYxPBNAtvD, PqBvJ94Nhb7ax1Vz, vkG2m6pNJ8PWrQh1, KcLtDQRdjbrxyqXJ, XTfyZvKL9V1wCApr, 1J6j9t2qDYdKMwLp,
tHvCxwP9pDJByTzk, tk86znZXxMCdwBKb, 9bd6VQvJR2ZqGW3k, F4kZ8RhXvzx1CQDG, khtFfa9C6BnZGjrK, q46r2DwHaXmYdBAx,
RNtGgj9b8nm16ZHa, Kd6zWnZ9PFwbjMT1, YwNk3frmpRa4PbZB, 7mXHDLv4Yg9xKwp3, JgMKXYkv816Z7ABL, QNkVRHBbaXJYn6wC,
pzBvhjtCD9VRf2mP, 9HNMajzfDYLvxdt2, DC7kHQVWpayr1KTb, 6WnymAQYb7TJtdHr, rNqXQT1CwWgz7Lbd, pdNRGK6j9rkbyaV4,
VPgxZKWRAFDntLrQ, LKkr1pxAtT7CvcZN, Ax6CMHq9gNcVfnzp, wvbng2zVTYRrc9Zd, pQWjBPM2XZ98CA3n, GCTbWRf9mrHqxAX6,
8QHg7CqdNkJa4xGc, hAqC23VKb6JQkzRt, Azq6hMZn2RyWwagv, LcN7nmgBMF4CTHp9, LQDB9akd6rhc7bTz, RnaGBjV4xNkJTfZr,
Jk9bRtfDCmrhwAv7, 3XhFaCnrmKABQZHw, JZDFdhkvn3NP6xLm, fjZNTcyGxKQL4BhA, FAL4Hv1D7nWf8VNh, ZCRLWJqmb7v3gjaN,
bahZczXqfLk3pQR2, jYfTtdqGJ13CcW4X, HyzNBTmx9KqgAJ1h, B1jMTK283G4gtb6d, 87yxQDJMZfwgqrF3, DrnNChtLJb8pmAVd,
RfcDWKCHXvFZBy1x, ftTngaZr73hXKHLq, d9nFfyRzgZqcvBWx, X3bnZG1MkRT4xDAL, dPg8aMp21ckD9TCH, NqKayk8Q9rwWvjpz,
mCJFDgKxk9NfRGtL, gvTtPzKkmXnGCQyh, cbfAWCMDvQXj8LJP, 89yPg6z4AjZGfWRm, FVv7P3a2KqJrdG4g, 4ntRLypA6zd8YBQm,
QxT9aDgwJMcp3F4R, 9DtFQvLG6TzgnJH1, zmgHQXYjpcnC8MrK, rZG7RAbXYLQdD9nz, qTFxWz8QmJjwBdgy, GyaHhzDfZRJpwjWL,
WwV6DmHbYB7X8Fh3, cxgRYMkV9vZQaPWJ, thvrYzLKGB97kQZC, G7X1CkT8z6PrfjWM, WdXQa13P796xGF4k, y1pZvGw2HKBcfRTQ,
VnczrWJL6YKZ2DXP, AmQvw4LWKfCN71VX, hPAzHcMYGZ3w6mva, MgDw2bXrKTmWaLzY, Pbf124y7QWT6dGhr, jXxvrGqCFaJ8NAPh,
zfaGW68H1jp9LRVm, 3tRNmGkZB2Jhnv6b, 3jARkacpG1LJgCTN, n4KWZTbvRfXw3HPc, H84JRbhBNZTaLVQ3, dhG3xvZJTkRDycAr,
6kQyNWXpP8mTbR9x, NZXhmPJaAzCDBb4d, PkQBHzRa4YyCKTfb, JnQNajVrBKq9tR17, MKmntyr82Q4v7jDh, 6Y2mMtCzb7ZvQKWD,
KGbxV6BjrZ3QkdDL, PDjxyrdVvWHCtRMX, yp7wgNfmFRYdqjBc, qbtZdThvBCXVcfAW, krjVCfv19TbQgJH2, NdntYGabAvy6LM1g,
wKNnB9JDtv3RPVxW, Bmkht6z4cjAKa2WT, d4LFCkmQYhPRDx2y, Y1tBfF2c9yvRZWxN, 2AH37tCbvQfwJV8p, F68TMBPYkLwX7C3v,
ZDYjbLwfJTaV4GHq, WayYc9LQVPKmwAX1, XTZRWgGDrwYJvxM4, V47pD16qPCb9QJjM, Yb83B2kvHA9gRLGn, XaF63gxRH2v1TVBw,
BPf6K932MFQAxZkL, 4CNvhR7ZMrkxPwbQ, 1c2nhjYPARfVZBdv, vyzbt6kgRhTq4fdr, DRv3TVCwrAPJ9zK8, znj2Y79BCdbQgTJ1,
vYNVgrT9BQnyD1Hk, PwMavYLXV8GztqFd, 7gPtBMrHwGyjWKRc, Qx8JpNFC1hy7Rcrv, b461jPtVcmwyGAqN, BKLwZFjpybz984PN,
mzgDjAhkWY8bdnxr, rtbzWXcByFwk7G8n, Y479CJ6Hb3Zt2zPk, H4NThcMa2dfR8gGr, Ragx4ZHt98MG6qkr, gk2jJvTHhW4zNDKB,
4PCDJtkXhry9MW13, NDCn7Zy4dBzTPYGg, g1kdNFQh2c7DmAqt, Hr2k6NDLjKZA8xQg, qCgr4VRyj8HcaznF, rajyY8pFtKfd9QDn,
kBaRfmcVqbYypN4G, hBT4R7JfKgG6pNnt, LH4aGRZt7wVhkpcD, Pjkc2mBbhdYnQ9ZK, TJxaKCntRkGX3Dj2, 4AYDzX3qhLF86mbW,
6Ab23vqJ9z1pRmH8, RGa4ZVtzjbh3YQ6x, c9pH1QPFxA3mGtvd, nqDL2hKfQB4yvjgJ, cmqRf34jdgzTxWp1, B6xYXRgnPWaMJFK8,
bvfzYR3PaZ9HdynM, hAT34VWRB8aXjvk7, Ccvk1yDbBzFZAVqG, dMX79JcWz1FKPm6f

Gold-plated, the 322 reports with a counted swing:

7dHJyYKgf6WB9TpD, Wa2JYTq7tk9LjhRA, j342aPRr8Vg96mxv, FKY7R8vj3xTAMrHp, 8DgRxkGfPHCYQXnN, ZQvC4F7mPHxftAb3,
bX29KarfQRWkGB4y, 6ZkgW4DwMP8RdbBG, 4xdA1HG6ykcTbvPB, DBd1HZM3YQ7h8zpb, DPGXCjVdmvhyL2fn, 8hgcQY1RkB6MwFAa,
hvzCx1FQ8Bq6Zn3V, zQX4tA3FRYr1Kmwj, FfVHgkQpy4Y8KZ6n, 8fGaJA1zMHZFyWN3, 8rW9vbYx27AXf6nk, zXkwGd4jQfYNR9gJ,
3jRP9wApBrXxCyav, nwacBPXR3ZJqYQdv, 2qcmHx7QGDz1w8r9, Zy3P1DpzhALvR2Gq, wHbyf7XFxLRkCpAW, MHjhartn3AxwBpXL,
W2TRnwfz9cLFr7gv, Tm63MLtxhwpncqdN, xv6qP7Z4zkgyJdT2, 62qMKV9TgbvXzAfw, jbf2HXtNRzdArYpB, bAf9WdKnGpyY2aRB,
GNhPk8tby6wC3Vnd, tapwDKg13nmTXWPy, 2WDqG6H8hac17PZK, aQqpwnMrNmkyBZYH, 821Lbp3wRQrHmKNP, mH7LaXAzcrKk3Ffq,
bVmZBjTX68Nga9CG, qCr3MjH1LRwzTdWF, dRkYncbyFh27jr3t, kcLdxbB7aqXmjKTh, Zvkty2FVxwzCMbXd, 6Wna7r19qQKDP4yV,
ZqHf41jvV9GM7Bnz, J8YZxmQ6GB14yMr9, 9DJGKCWqvZf3apkX, F67dNtKPnmQb9fvw, tWp4w8b7TnxhJHfP, hPYpkxrVKRZJ6D7j,
Zq2GzC4Fvy3hbDnN, Y1NQrLjC6AZnkKVp, kyHYDjaT7F2zmQtA, XmtN7TFqRp1wykLZ, vdKwWbcHPFzh62a9, H6hMXfDybRFVApkG,
gnfPKV9DLC3qXmy8, d9gct8wCB3VGmrK6, 3WCzBtTFZKH9y7mb, 8Mv36mpFnJ4G2btY, Lphqk4fPn1BVKbW3, Dm4Cxkb1f8rAWM7v,
LHmG7FykZfA4tg6h, Jy7x384jfrgVQAMY, 1qa6bp8FvwZ7GRhD, 4A6VDmtjhcpB2YrL, QjrgXcZWRTqnMAFV, 83KD4dYAtWjrg9xn,
TnVQ3YHbqMDRrxv9, GQxCXNjrYbTBJ8K1, AjWpMQrnk681gTta, 7dcWCq6AKzrb92nN, FMapyHhwz7qPG3KB, dbKR72zmgNcLy1TB,
6vwYGgdFNXTrCfD8, Dkp9M2gHWXvfPFJK, gkNVCqXjhQt7DZB1, XwMvZqJ3Hm6NVDWh, YJN48Fh2QqRLkwaB, 1twaKYGX6FZnWV3y,
DJBnfy6d1Wz8KRqH, 9L4hGr1bwmqAMnWf, Kf3BgWCLjMr29QpA, FX3KrvQ2Dag8ZPbT, WJPkYxQhTZw1LXrd, CY9BNHhZ4D27Xc6T,
yZ39dLJ8McXgtTPw, pDCXzdPGY28WKagL, Hhv4QZCMDRyKPF6d, VacF6CqyjLRHp34m, NaMJGgXB6trWwyPb, bhHyGVrP7MkJvtf6,
KJ3xfRDvHLdtYcPG, MFtRpDVkZjWTHJwz, jtgZTL92cpQV7Kam, Gbrm19NqXQ2a8ndV, Z9jPDJvKRWVtHpCf, jcHC6LMPw4DpvkXY,
9vKbDJgYwkntAprm, C9jZwX2kJYBDW1xm, RMkDbFj7wnQJV3vT, D9Ljta1QzGAV8p3r, XA8gMNrqQJakKCFB, wxmvFq7dWj9KyBTD,
A2yDHYB18fKr6FJx, ktdh9VjHNp1R4P6B, FBVvjf1bLmGMDh6A, 4AHmGnP78vgdTFrf, fvVc2qzapFBGn6Jx, pmvLh8dcMFXTgfDN,
TCk49NrjMJ28GWpV, hk6yL9KjQBfgnAFJ, mZ8whFNxzBDWP1y2, rTKxLH3FyAgmNaXG, 3CAgGDrWfKF8PVBk, VC8hRDpv7gNrZabf,
kzBmJ1T3KA6nLvZQ, mpwZ68XKaAhBn1FH, DWjgPMmLFrZ4RacV, dwakQVz3YLNmftKj, XvwRpVFxgPNG3LbW, kDLC6Km3f4ghPwyX,
xcp2w7DCma3vN1Mg, Tp3CbBzgPWjKh7x4, fqMQK9daJZ47WLwz, VB6h49wfknpLjJZa, mBt3bGv8jX69dwpP, 9XwqjatdDGBMT8Wk,
2dMA1wpLcCG8fVkz, Qb4kRc6yKBT2f1XC, fn4jGwgdJCRTFr6D, M1GaftLbY38xTmRw, 3wK4c7n9avYdykVT, 2Jkcq3LjCKXB9MG6,
J6FCMqv7khrL3bpP, wPagd9YpZz72GWFJ, 91TVk6pJG2Afw7mC, DtFRCdLhjTVZ31Py, cQR2JVmj9b1n4L7p, bZXRqLpg6fxH9KkC,
thg4dwFG98qMTHNy, bNyvF1M2XC9gG3BD, 8gwWdRT1NDpBhVcJ, tVDRKYQapH9AkxwX, B9C8TVwHJZk6G4F7, hNtMzKGBkfvZXqRg,
L1YZF2PynCdbXzx3, PBkXcr2JGgx4NR9Q, HVqzTcj2aLgJPmB7, 8hTP3mzRM9XVbawW, a42r7kCB9p81DPvn, pNAzkK7MY4RvcVyQ,
KzYBRnrkaX3gCFbA, TFMYA6Cz3N9HKxX7, YAyD8grNcbFH7Zvm, BT416hmrQPtqx79a, Mx6A1bjq3dy7fmc2, dLX3JtnFRNymYZ9C,
7mxjzt4DfGMZ6TgX, ZG4W7AFmfzqKLhYC, B69h7FP4HTRbWmaV, nak6GtNdqJw3mcrj, ZgM4pwAFDjm8x9R7, pnAvmYVz7jw84fGR,
Y1Wqcg6w7BymQh2L, gTZdj4GM1yQvRYtN, dgaxVBLNyGKb7TQr, BRyNGMPY96zrnT8F, b6fYJmdBAHrxwvqW, aMwchZFXtBdfz6Pg,
9Vjt3BZw4cYD8zmd, R7fw48zhb9ACYtVq, 2vQcF8YKdHnLCrBN, HQC93xvpFwnrmyNV, A1M83b4jXrWRK6gz, m3rVcFxPgJDTRd9y,
BycYP1qn6bw7HCrV, 9Z2yTWHBMvatDKxb, QwH69ngLG7yfTkzr, 1VfBdPt6JDZQ3wX7, nhtA6zwvkQjqFKMm, zYmZ4ArjnWtvCqHP,
bdcvwjJrQmLVY9fP, g3yqM4DtzwkW7FGK, TGqpwnN7vQPdWcbV, mzcQ9vbkR4nTB7LH, x2WKajR61wQ4BdvF, ZKG3k4Lnhdmgr8j1,
tgzN739wYnGfW8rQ, 84W9MpqLQkDT3fJH, Trj4wqJR1BCk2tMH, bDMQn7pV28BP4HKL, YvBZ9Mc4ztyLFbR1, BnvaZrdQ3ygkhf9x,
MTgVc6w94AtKLQpk, aTktVmBCM4g8vdYx, JcNHWGxnTh9mwvBD, cjTv8ACq3y4XdxQa, 9nbzya6gFtvcTZPh, hdxJkZnMzvQ3KbtA,
Qm6RtXMDGBPvhxC8, qnpPwbNYBZMf491d, ptwbJA3achHmQxqB, MTwXJg3v8RdLNpY9, DhzvT6fPQjc4ygbk, Mx8Az2XhNR9PjJQ4,
jC3PWRVfTNQpLdaJ, nbDwkWVNhcpBGfXM, 2wg3NaAh4Qt8bJcr, RAgjxHhDLWVTJ2mv, jtZvgmBzfqXwdxM8, 6vWPz9xgLHr3Tpb7,
41Fxfz6Vc3ZJgXjY, hN9wYPyq7HbTdBVF, bgwMVyYd4LAZQvXh, HZTBKCW8RfYQxNDn, QxaZ3wVBvgpfr6MC, rF8yVmHXcQZb4tGA,
ntbCK7RZ8BLdvW1h, HbD6y7PaVKBLW2Cz, Dgmd4crXnyfapVNq, nN9XQhjfT7FxLtyB, xRAMwrk7GgdNqL19, NbwPAnvLaBZ8Trkf,
nWbRZ8GdptYkCjvK, KMNXJn3gfxPb6hcG, CMYR2Z4kXaPJFBG7, LcBTWAwMNvjq3Qda, 4mtapjhwPdZ9LWAn, kKqtP1XZT8YGbj6g,
1GtfnPp2k98Kv64F, RGpw8tJ7cgaj6bzf, ZqFcJdfa2VKzyvmW, pyY6Kg9bPRkQfMHL, XjLK4b67frpFnh1m, JVWykrTQB6PZzxHj,
n8d1pHcjXzrZTM7x, agztmnCXVNRGqwvx, ZtPATcqmdFxKvaBR, HBXA4RjC91yxbNQV, pVdmf31ztah8cNj6, Nc8VmvRdjKWhgDwQ,
LDpn3MJfr6v9my2F, nKNgy3VrZXkcdjBT, trgpWwRhD2GjVcK4, txD6pv3aBKVkHQGC, bVxfq4YPLFGpkT9X, QnbwKFxGraygkpAv,
aMF1JcGxkDpjnYH9, C4dnZJb7yYfARQGN, DmVkKqcQyvx7FRaN, T9dcWVK4kayGtnHY, qkAc48TbvKmJaLY2, VCaB6hMPrxA8bYKJ,
XnQjTd4bh6z7kPDB, bhY6kGNWtn7amcBJ, zf26hjagkZbFV1rJ, rcFvTxgkVp49jDCG, ARC6jdMJG4zNTtBV, DPZBhwmV4cHkyfab,
fxNam3ZBVbdJ4Hp6, t7bRZVYApzMGgJW8, 6RvQJGgkZqyW9Pm7, VGXx3tCWpNAFTrMh, KZ1DBj6kfmt4xLpX, 28fkDyHTm76YAgVL,
awxJTVtfzGC1hvD8, qrfRBgWAP76y8JFv, BfzWYwLADh1HnPk4, B6jfw4mcnPxWCKYD, aVqbfWYCMP8zrwFZ, 9yNQP3FWHgcVvYDq,
X7T93BGj2DcvNkLt, N3MXVw9xrJqdcyQt, MQzcrtmPn8pYJ4WF, qCpQc6T9FVDARfNg, xPhaCzTjybrZ48gV, bWfZPBHG17dxgv6y,
gGM6bHhJwTXm718W, zZvPT8KkQR4qftyj, 9TVG1QyMjZrhtPWY, xFCGzPZBL1MwaW8h, 9ZcCphv6nQ3wkd1P, 1HKqNrgGJpt6Tvnx,
zdv2nL6XxaBm1Z8A, mvLQz21GRrKnWfPd, rfGhbTRZKtjBxzvX, xPC78Y6JRpgLDWwq, j7tKNzr3YQXTVR6n, 9LBdTqpzGHyXWanm,
Phj961FCXx2KZWwk, 8z4xqtkQ6jZaPm3f, gGLmCaHknFdjTtJ9, 1h9P4rYzWDvtHRxb, nyWj34DhL9w1YFAP, PKRdnV4qapxMH1Gt,
GNp7bXWgfjr3yAcm, QD8ypCXWJcv9Y2B3, BYFrZ4jf1zJbVkvd, ngCkNVyZRPzM6hYX, 94j2QJYfxcR1gvdD, b6C24Jd3V8WwpFx7,
hjkVZTFrGbRv7cH8, 7vwKQyRBMt4kD3Td, bcqT8k3XQpKBCfJv, ACvNpyX4DafTgcZw, M6A1N8acHRJ29hVG, rFXNJymAgGtMh9bL,
4q3p1Vhb2N6Q7rFY, 2kFjvxn3MzRLQWTD, DMKd8QbWqYGyanV2, DGcAwmbJY2TpdB83, 1PhWaJAyYQRFHcVB, RBPX86Fg9CxqhTD4,
pxyvdRAQ4kZ2zLYa, FqVXJryknZYWTvKH, 6yfhjmC8tJYNk7Zd, 6CbctYwZzTX9qyjJ, Dcfmnp2VTQR7t8xw, LZVpRYxDC6aygfMF,
Qh6PtMBaFcR194fb, rWX7GbVdjg6vTfFY, AZLYpdc6r7P2CMRm, 1mJ9QRpLy68NkPfw

Stoneform Shoulders, the 25 reports with a counted swing:

FVqQab31p7KXAJzt, jN7MvwCfz164kYyZ, NXMZV9xjvWpB7GtP, zmDY4LVX7N8vh9aR, B9gTmLcFW3R7GAHt, vFQhXgw42KmfjT8W,
ZDWyQGqFBvagT7kA, dBNfgVDLMmnc8h4v, NrpM7DJQBKWqbzVF, v9CxPFNqVjnbkZM8, m43B9RfZpPMC21xr, N9PGBMt7faY6W2J8,
3GYRdvqbPFr8yp9K, 81LcPyjXVbm2xGa3, aYyJ9hdFwXKgDk16, mbpQYGL8jaqgdrAz, XbDfcTpMyZ986arw, 4Tb63aXJykLnKWgN,
QkVRc329w8nLTzKp, hDJKcgjxvWQfHt9M, Ck2vbA1pfqnKDgYV, 3jARkacpG1LJgCTN, Tnv3yPNtFKXQhgH9, cav7VZrmPbNW3y29,
wrzB6GtjPaqCKJZW

The Gift of Arthas crits come from the reports of its swings and zbpHhqxwNAZcj2Wa.
