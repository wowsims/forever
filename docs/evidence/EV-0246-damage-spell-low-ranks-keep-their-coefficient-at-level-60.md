# EV-0246: How much spell power a low damage spell rank keeps at level 60

- Claim: A level 60 caster's low rank of a damage spell takes no level penalty on the spell power coefficient its game
  files row states: the ranks measured keep 0.94 to 1.08 of it, where the priest heals' formula (EV-0243) would leave
  0.10. Measured on the shaman's Earth Shock, Lightning Bolt, Flame Shock and Frost Shock, and on Wrath, Moonfire,
  Insect Swarm, Holy Fire, Holy Nova's damage, Shadow Word: Pain, Shadow Bolt, Corruption, Immolate, Searing Pain,
  Frost Nova and Arcane Explosion. The base damage is the row's own on the four ranks it was fitted on: Earth Shock 1,
  Lightning Bolt 1, Wrath 1 and Holy Fire 1. Chain Lightning was not measured.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every mage, warlock, priest, druid and shaman stream on
  disk on 2026-12-02: 1,953 reports hold the level 60 points counted here
- Game build: 1.60.1.70888 to 1.60.1.71139 by report date, with the date each build went live in EV-0243; a report of
  2026-11-10 may have run 1.60.1.70862, and the 10 points before 2026-11-13 are too few to read alone. The hotfix each
  player ran is not recorded. The reading is the same before and after 2026-11-21 (below)
- Date: 2026-11-10 to 2026-12-01
- Pull request: #1333

One group is one caster in one report at one level, one talent set and one gear set. A group's spell power is read off
the highest rank of the same spell it casts, when that rank's SpellLevel is 49 or higher: its median normal hit, less
the rank's base at level 60, over the rank's coefficient. A group with no such rank takes the median over the class's
other ranks of the same school with a SpellLevel of 54 or higher. A group needs 8 normal hits of the reference and
spell power of 150 or more. Each other rank with 8 normal hits gives one point: its median normal hit, less the rank's
base, over the rank's coefficient times the group's spell power. That ratio is the share of the coefficient the rank
keeps.

A hit counts at the caster's amount the log states, which is the amount before the target's debuffs, partial resists
and the crit multiplier. Flame Shock Rank 5's direct hit has no range in its row, and a group's hits of it sit on one value
within 1. Only normal hits count. Talents are divided out by their game files values, on direct hits or on ticks as
each talent states. Hits under a buff of 60 seconds or less that adds spell power or damage are left out, and longer
buffs on the caster are divided out. A point is left out when an equipped item or set bonus modifies its rank or its
reference rank. The low ranks are hardcasts: Lightning Bolt Rank 1 hits are 1 second or more apart and Earth Shock
Rank 1 hits mostly 6 seconds or more. Every coefficient is the game files row's own, and a low rank's row already
states a smaller one than the top rank's (Lightning Bolt Rank 1 0.429 against 0.714).

The count is 2,939 points at level 60, with spell power from 150 to 800 and mostly from 150 to 450. A share is the
median of the per-caster medians, with a 95% bootstrap interval over casters, which covers sampling error only.

## Shaman ranks at level 60

The last column is the share the priest heal formula of EV-0243 would give the rank,
clamp((32 + MaxLevel − 60) / 20, 0.1, 1).

| Rank             | SpellLevel | MaxLevel | Coefficient | Groups | Casters |   Hits | Share | 95% interval | Heal formula |
| ---------------- | ---------: | -------: | ----------: | -----: | ------: | -----: | ----: | ------------ | -----------: |
| Earth Shock 1    |          4 |        9 |       0.386 |    513 |     283 | 14,408 |  0.96 | 0.96 – 0.97  |         0.10 |
| Earth Shock 2    |          8 |       13 |       0.386 |      4 |       3 |     63 |  0.99 | 0.95 – 0.99  |         0.10 |
| Earth Shock 3    |         14 |       19 |       0.386 |      3 |       2 |     58 |  1.03 | 1.01 – 1.05  |         0.10 |
| Earth Shock 5    |         36 |       41 |       0.386 |     17 |       8 |    348 |  0.97 | 0.90 – 1.02  |         0.65 |
| Earth Shock 6    |         48 |       53 |       0.386 |    109 |      89 |  7,155 |  1.00 | 0.99 – 1.01  |         1.00 |
| Lightning Bolt 1 |          1 |        6 |       0.429 |    124 |      90 | 11,363 |  0.97 | 0.96 – 0.98  |         0.10 |
| Lightning Bolt 2 |          8 |       13 |       0.571 |     68 |      34 | 10,047 |  0.97 | 0.96 – 0.98  |         0.10 |
| Lightning Bolt 3 |         14 |       19 |       0.714 |      6 |       6 |    315 |  0.96 | 0.89 – 1.05  |         0.10 |
| Lightning Bolt 4 |         20 |       25 |       0.714 |     14 |       8 |    554 |  0.98 | 0.95 – 1.02  |         0.10 |
| Lightning Bolt 5 |         26 |       31 |       0.714 |      7 |       6 |    243 |  0.99 | 0.96 – 1.05  |         0.15 |
| Lightning Bolt 6 |         32 |       37 |       0.714 |     12 |       9 |  1,423 |  0.95 | 0.93 – 1.01  |         0.45 |
| Lightning Bolt 7 |         38 |       43 |       0.714 |      5 |       5 |    399 |  0.97 | 0.95 – 1.00  |         0.75 |
| Lightning Bolt 8 |         44 |       49 |       0.714 |     12 |      10 |    929 |  0.97 | 0.95 – 1.00  |         1.00 |

Read against Lightning Bolt Rank 10 as the reference, Flame Shock Rank 4 (MaxLevel 45) keeps 1.00 on its direct hit
(7 casters) and 0.99 on its ticks (10 casters), Earth Shock Rank 5 0.99 (6 casters), Frost Shock Rank 1 (MaxLevel 25)
0.99 (4 casters) and Frost Shock Rank 3 0.95 (4 casters). Flame Shock Ranks 1 to 3 have one caster each and read 0.93
to 1.03.

Lightning Bolt reads 3 to 5% under 1 from Rank 1 to Rank 8, where every formula gives 1, so its offset does not follow
the rank's level. Earth Shock Rank 1 reads 0.96 and Rank 6 1.00, and their intervals do not meet; the cause of that gap
and of Lightning Bolt's offset is not known. Earth Shock Rank 7 and Lightning Bolt Rank 10 give the same spell power at
0 and at 5 points of Concussion (median difference 6).

By report date, Earth Shock Rank 1 reads 0.97 from 2026-11-13 to 2026-11-21 (56 casters) and 0.96 from 2026-11-21 on
(240), and Lightning Bolt Rank 1 0.98 and 0.96.

## Other classes at level 60

| Rank                 | SpellLevel | MaxLevel | Coefficient | Groups | Casters |   Hits | Share | 95% interval | Heal formula |
| -------------------- | ---------: | -------: | ----------: | -----: | ------: | -----: | ----: | ------------ | -----------: |
| Wrath 1              |          1 |        5 |       0.429 |     92 |      62 | 13,125 |  1.00 | 0.99 – 1.01  |         0.10 |
| Moonfire 1, hit      |          4 |        9 |       0.150 |     43 |      32 |  1,485 |  0.95 | 0.92 – 0.98  |         0.10 |
| Moonfire 1, tick     |          4 |        9 |       0.130 |     82 |      46 |  4,835 |  0.99 | 0.97 – 0.99  |         0.10 |
| Moonfire 7, tick     |         40 |       45 |       0.130 |      7 |       4 |  1,121 |  0.97 | 0.87 – 1.04  |         0.85 |
| Insect Swarm 1, tick |         20 |     none |       0.158 |    118 |      58 | 25,318 |  1.00 | 0.99 – 1.00  |              |
| Holy Fire 1, hit     |         20 |       24 |       0.750 |    208 |      99 | 13,489 |  0.99 | 0.97 – 0.99  |         0.10 |
| Holy Fire 1, tick    |         20 |       24 |       0.050 |    228 |     108 | 50,111 |  0.96 | 0.96 – 0.98  |         0.10 |
| Holy Nova 1, damage  |         20 |       26 |       0.107 |    250 |     134 | 43,049 |  0.98 | 0.96 – 0.99  |         0.10 |
| Shadow Word: Pain 1  |          4 |     none |       0.200 |     26 |      20 |    941 |  0.97 | 0.87 – 1.00  |              |
| Shadow Word: Pain 6  |         42 |     none |       0.200 |      7 |       6 |  2,032 |  0.96 | 0.90 – 1.00  |              |
| Shadow Bolt 1        |          1 |        5 |       0.486 |     99 |      57 |  7,780 |  0.94 | 0.93 – 0.97  |         0.10 |
| Corruption 5, tick   |         44 |       49 |       0.200 |     28 |      18 | 19,790 |  0.99 | 0.96 – 1.02  |         1.00 |
| Immolate 5, hit      |         40 |       45 |       0.200 |      4 |       2 |    223 |  1.01 | 0.99 – 1.03  |         0.85 |
| Searing Pain 1       |         18 |       24 |       0.429 |     19 |      10 |  3,277 |  0.96 | 0.84 – 1.00  |         0.10 |
| Frostbolt 1          |          4 |        8 |       0.407 |    122 |     107 |  3,498 |  1.08 | 1.06 – 1.10  |         0.10 |
| Frost Nova 1         |         10 |       15 |       0.029 |    198 |     139 |  3,974 |  0.99 | 0.96 – 1.03  |         0.10 |
| Arcane Explosion 1   |         14 |       19 |       0.143 |     26 |      22 |    877 |  0.98 | 0.95 – 1.04  |         0.10 |

Frostbolt Rank 1, Shadow Bolt Rank 1 and Holy Nova Rank 1 do not sit on one base and one coefficient: their share
falls as spell power rises (Frostbolt Rank 1 from 1.15 to 0.86, Holy Nova Rank 1 from 1.02 to 0.92, Shadow Bolt Rank 1
0.90 above 500 spell power), which the counts leave unexplained. None of their spell power bins reads below 0.55. A form
or Demonic Sacrifice that was up before the log started is not divided out, which lowers a share by about its size.

The base is the row's own on Earth Shock Rank 1, Lightning Bolt Rank 1, Wrath Rank 1 and Holy Fire Rank 1, where a
free fit of base and share lands within 5 of the row's base at level 60.

## The formulas against each other

Residual in damage over the 2,939 points, root mean square, of the median hit against the base plus the formula's share
of the coefficient times spell power:

| Share of the coefficient                                                 | Residual |
| ------------------------------------------------------------------------ | -------: |
| 1, the whole coefficient                                                 |     14.4 |
| clamp((32 + MaxLevel − level) / 20, 0.1, 1), the priest heals' (EV-0243) |     85.2 |
| clamp(1 − 0.05 × (level − SpellLevel − 17), 0.1, 1)                      |     85.7 |
| 1 − 0.0375 per level the rank's SpellLevel is under 20                   |     48.4 |
| min(1, (SpellLevel + 11) / level)                                        |     64.1 |
| the under-20 share × min(1, (SpellLevel + 6) / level)                    |     79.0 |

Read at each group's 25th percentile hit, the whole coefficient leaves 13.3 and the heal formula 81.3.

Below level 60 the points are thin, 3 to 69 for each difference between the caster's level and the rank's MaxLevel.
Every difference from 2 to 54 reads 0.85 to 1.08.

## Not measured

- Chain Lightning: each jump is logged at 0.7 of the one before, and the first target's hit is not reliably the first
  in time, so no rank's first hit can be told apart.
- Blizzard, Rain of Fire, Hurricane and Arcane Missiles: their damage comes through a triggered spell with another id.
- Ranks with two casters or fewer, or an interval too wide to read: Fireball 2, Shadowburn 5, Corruption 4,
  Flamestrike 3, Scorch 2 and Mind Flay 1.
