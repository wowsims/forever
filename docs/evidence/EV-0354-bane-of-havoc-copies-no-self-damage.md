# EV-0354: Bane of Havoc copies no damage the warlock deals to themself

- Claim: Bane of Havoc (1225228) copies the warlock's hits and ticks on enemies other than its target, and none of the
  damage the warlock deals to themself.
- Sources: 1,213 Warcraft Logs raid and dungeon reports of Forever in which one warlock deals damage with Bane of Havoc
  and with Demonic Rune, Dark Rune or Goblin Sapper Charge. The counted hits come from 872 of them, among them
  ZVy6M9L7jWp4KNm1, TNqMDwgFva2mL1Pb, LXv81VbmC2FQnNRy and J6Vkj4vNGrLgYH29
- Game build: 1.60.1.71427 (162 of the 872 reports), 1.60.1.71542 (246) and 1.60.1.71619 (464), by the reports' region
  and start time. The hotfix each player ran is not recorded
- Date: 2026-12-16 to 2026-12-30
- Pull request: #1877

## Hits with nothing else to copy

The copy logs as damage of spell 1243339 on the bane's target. Take a warlock's landed hits and ticks of 100 or more
while their bane is up. Leave out the first 0.5 s and the last 0.7 s of the bane, and a bane whose end is not logged.
Keep a hit on anyone but the bane's target if the warlock lands no other such hit within 0.7 s. Count it as copied if a
copy lands within 0.4 s. Count a hit that several reports hold once.

| Damage on the warlock      | Hits | Copied | Warlocks |
| -------------------------- | ---: | -----: | -------: |
| Hellfire 11684, ticks      |  524 |      1 |      147 |
| Power Overwhelming 1293537 |  224 |      0 |       25 |
| Demonic Rune 16666         |  189 |      0 |       94 |
| Dark Rune 27869            |   75 |      0 |       37 |

The most common hits on other enemies:

| Damage on another enemy    |   Hits | Copied | Share |
| -------------------------- | -----: | -----: | ----: |
| Immolate 11668, ticks      | 31,212 | 26,504 | 84.9% |
| Incinerate 1293813         | 12,197 | 10,633 | 87.2% |
| Bane of Agony 11713, ticks |  9,982 |  7,740 | 77.5% |
| Immolate 11668, hit        |  7,574 |  6,579 | 86.9% |
| Shadowburn 18871           |  6,317 |  5,461 | 86.4% |
| Corruption 11672, ticks    |  6,022 |  4,690 | 77.9% |
| Conflagrate 18932          |  4,741 |  4,181 | 88.2% |
| all spells                 | 81,400 | 68,435 | 84.1% |

- Runes: 152 of the 264 hits have a copied hit on another enemy within 10 s, and none of the 152 is copied.
- Other damage on the warlock: 94 hits of other spells, 2 of them copied. Both are ticks of Assimilation 1269532,
  which has 3 in all. That is too few to read.
- Goblin Sapper Charge 13241: not counted alone, since a use nearly always hits enemies as well.
- Hits on other enemies with no copy: the cause is not measured.

## Hellfire waves

A wave of Hellfire burns the warlock and hits the enemies around them. Count the enemies a wave hits other than the
bane's target, and the copies within 0.25 s of the burn. Leave out waves with another spell's hit on anyone but the
bane's target in that time. The 15,724 waves that hit five or more other enemies are not in the table.

| Other enemies hit |  Waves | Copies on average | Waves with that many copies | Waves with one more |
| ----------------: | -----: | ----------------: | --------------------------: | ------------------: |
|                 0 |    531 |              0.01 |                         528 |                   2 |
|                 1 |  3,608 |              0.98 |                       3,476 |                  28 |
|                 2 | 13,548 |              1.96 |                      13,169 |                  61 |
|                 3 | 14,755 |              2.86 |                      13,903 |                  57 |
|                 4 |  5,969 |              3.70 |                       5,396 |                  50 |

- The burn: a wave makes one copy for each other enemy it hits and none for the burn on the warlock.
