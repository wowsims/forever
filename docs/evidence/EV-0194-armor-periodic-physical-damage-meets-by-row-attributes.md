# EV-0194: How much armor periodic physical damage meets, by the row's attributes

- Claim: The ticks of a spell whose row sets Attributes[6] 0x200000 ignore armor (Garrote, Rupture, Rip, Rake, Pounce
  Bleed and the warrior's Rend). The ticks of an item's bleed, a spell in no class family whose row sets Attributes[0]
  0x40000 without it, ignore armor too: the weapons' Rends (Barman Shanker's among them), Bloodmail and Devious Strike.
  The ticks of a class spell whose row sets only Attributes[0] 0x40000 meet a tenth of the target's armor (the hunter's
  Lacerate, which no count here measures), and the ticks of a spell whose row sets neither meet the whole armor (Wound, Bigger Rock to the Face, Rock
  to the Face). The bleed mechanic does not decide it: the Rocks are bleeds and meet the whole armor. No name of either
  bit says this, so the rule is a correlation across these spells, measured where the white swings lose up to 0.6 of a
  hit.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the player streams on disk: for the weapons, every
  stream of a player wielding one, from 2,265 reports; for the class spells, 2,500 of the 13,241 report stream files,
  drawn at random (the sorted file list shuffled with Python's `random.seed(1)`), of which 999 reports hold ticks of
  the class spells. The reports are too many to list here. For the weapons' Rends and Bloodmail, Blizzard's hotfix
  notes of 2026-12-01 (Items), which state that some item bleeds such as Barman Shanker's were wrongly flagged to meet
  part of the target's armor
- Game build: 1.60.1.70862 to 1.60.1.71091 by report date, the hotfix each player ran not recorded; the item bleeds'
  rule from 1.60.1.71139, after the 2026-12-01 hotfix
- Date: 2026-11-07 to 2026-11-25 03:31 UTC
- Pull request: #1214, #1343

## Method

Each periodic tick of the spell by the player that is not a crit and has no overkill, absorb or block is paired with the
mean share the same player's normal white swings on the same target lost within 1.5 s of it, and the pairs are grouped
by that share w to the nearest tenth. A tick's share lost is 1 minus its amount over its amount before mitigation. A
white-swing share w means armor A with A/K = x = w/(1 - w), so a tenth of the armor takes 0.1x/(1 + 0.1x) off and the
whole armor takes w. Cells with fewer than 20 pairs are left out, and the tables stop at 0.6.

A tick's amount before mitigation already holds the player's damage bonuses, so a share lost below zero is a bonus no
armor took back: Garrote's and Rupture's talents. No cell of the class spells' table reaches what a tenth of the armor
takes.

## Ticks that ignore armor

Share each spell's ticks lose, by white-swing share. The two rows below are the warrior's Rend pairs' own; the other
spells' pairs differ from them by 2 points at most.

| Spell            |  Pairs | w 0.1 | w 0.2 | w 0.3 | w 0.4 | w 0.5 | w 0.6 |
| ---------------- | -----: | ----: | ----: | ----: | ----: | ----: | ----: |
| Rend (warrior's) | 27,702 | -0.8% | -2.0% | -1.0% | -0.1% |  3.7% |  2.6% |
| Rake             | 17,743 | -0.6% | -0.4% |  0.0% |  0.2% |  5.6% |  7.6% |
| Garrote          | 13,918 | -2.6% | -2.9% | -3.7% | -3.6% |  0.0% |  1.4% |
| Rupture          |  9,135 | -8.8% | -7.0% | -8.7% | -6.8% | -5.7% |  4.9% |
| Rip              |  6,891 | -1.4% | -1.1% | -0.2% |  0.1% |  2.3% |       |
| Pounce Bleed     |    318 |       | -0.1% | -0.2% | -0.4% |       |       |
| A tenth of armor |        |  1.3% |  2.8% |  4.1% |  5.9% |  8.4% | 11.8% |
| The whole armor  |        | 11.2% | 22.1% | 29.9% | 38.4% | 47.7% | 57.2% |

## Item bleeds

Devious Strike 1292029, the Defias Leather set's bleed, sets Attributes[0] 0x40000 and not Attributes[6] 0x200000, and
its ticks lose nothing to armor: 1,064 pairs from 22 reports, and its mean tick is about 15 before and after mitigation
at every white-swing share. Each cell is the share the ticks lose, then what a tenth of the armor takes, in percent.

| Spell (item)                                | Pairs |     w 0.1 |     w 0.2 |     w 0.3 |     w 0.4 |
| ------------------------------------------- | ----: | --------: | --------: | --------: | --------: |
| Devious Strike 1292029 (Defias Leather set) | 1,064 | 0.0 / 1.0 | 0.0 / 2.8 | 0.3 / 4.0 | 3.2 / 6.2 |

The other item bleeds with the same bits ignore armor by the 2026-12-01 hotfix notes, and no count here has measured
them since: Rend 13318 (Blood Talon, Killmaim), 14118 (Drakefang Butcher), 16403 (Bleeding Crescent, Silithid
Ripper), 16406 (Hameya's Slayer), 17153 (Kang the Decapitator), 17504 (Bloodrazor), 18075 (Glutton's Cleaver), 18078
(Flesh Piercer), 18200 (Bloodspiller), 18202 (Bloodpike), 21949 (Gatorbite Axe), 1294426 (Gutwrencher), 1300787
(Barman Shanker) and 1320824 (Gargoyle Shredder Talons), and Bloodmail 1299739 (Bloodmail Regalia set).

## Ticks that meet the whole armor

Each cell is the share the ticks lose, then the white-swing share, which is what the whole armor takes, in percent. The
white-swing share is worked back from the tenth the count printed to three places, so it holds to half a point.

| Spell (item)                                                  |   Pairs |       w 0.1 |       w 0.2 |       w 0.3 |       w 0.4 |       w 0.5 |       w 0.6 |
| ------------------------------------------------------------- | ------: | ----------: | ----------: | ----------: | ----------: | ----------: | ----------: |
| Wound 17407 (The Blackrock Slicer)                            |  18,325 | 11.6 / 12.4 | 21.9 / 24.2 | 32.5 / 33.5 | 38.0 / 39.0 | 47.8 / 49.1 | 55.7 / 56.3 |
| Bigger Rock to the Face 1306816 (Bigger Rock on Bigger Stick) | 114,576 | 11.0 / 14.0 | 21.7 / 21.7 | 31.5 / 32.0 | 37.0 / 37.7 | 47.6 / 47.8 | 58.4 / 57.2 |
| Rock to the Face 1309967 (Rock on Stick)                      |  51,746 |  7.0 / 13.2 | 17.5 / 21.1 | 28.2 / 32.0 | 32.4 / 37.2 | 46.1 / 47.8 | 62.2 / 57.7 |

## Attributes

| Spells                                              | Attributes[0] 0x40000 | Attributes[6] 0x200000 | Class family | Mechanic                 | Armor     |
| --------------------------------------------------- | :-------------------: | :--------------------: | ------------ | ------------------------ | --------- |
| Garrote, Rupture, Rip, Rend (warrior's)             |          set          |          set           | yes          | bleed                    | none      |
| Pounce Bleed                                        |                       |          set           | yes          | bleed                    | none      |
| Rake                                                |          set          |          set           | yes          | bleed, on the tick alone | none      |
| The weapons' Rends above, Bloodmail, Devious Strike |          set          |                        | none         | bleed                    | none      |
| Lacerate (hunter's)                                 |          set          |                        | yes          | bleed                    | a tenth   |
| Wound                                               |                       |                        | none         | none                     | the whole |
| Bigger Rock to the Face, Rock to the Face           |                       |                        | none         | bleed                    | the whole |

The rule also reaches rows no count here measured: the hunter's Lacerate 24118 to 24120 and 1299332 (a tenth), Loose
Clearcutter Blade 1310167 (the whole armor), and Death Mark and Lacerating Strikes, whose payouts already met armor
and skip it.
