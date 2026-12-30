# EV-0354: Bane of Havoc copies no damage the warlock deals to themself

- Claim: Bane of Havoc (1225228) copies the warlock's hits and ticks on enemies other than its target, and none of the
  damage the warlock deals to themself.
- Sources: 1,213 Warcraft Logs raid and dungeon reports of Forever in which one warlock deals damage with Bane of Havoc
  and with Demonic Rune, Dark Rune or Goblin Sapper Charge, among them ZVy6M9L7jWp4KNm1, TNqMDwgFva2mL1Pb,
  LXv81VbmC2FQnNRy and J6Vkj4vNGrLgYH29
- Game build: 1.60.1.71427 (218 reports), 1.60.1.71542 (344) and 1.60.1.71619 (651), by the reports' region and start
  time. The hotfix each player ran is not recorded
- Date: 2026-12-16 to 2026-12-30
- Pull request: #1877

## Hits with nothing else to copy

The copy logs as damage of spell 1243339 on the bane's target. Take a warlock's hits and ticks while their bane is up,
from 0.5 s after it lands to 0.7 s before it ends. Keep a hit on anyone but the bane's target if the warlock lands no
other such hit within 0.7 s. Count it as copied if a copy lands within 0.4 s.

| Damage on the warlock | Hits | Copied | Warlocks |
| --------------------- | ---: | -----: | -------: |
| Hellfire 11684, ticks |  859 |      1 |      300 |
| Demonic Rune 16666    |  348 |      0 |      234 |
| Dark Rune 27869       |  159 |      0 |       90 |

| Damage on another enemy |   Hits | Copied | Share |
| ----------------------- | -----: | -----: | ----: |
| Immolate 11668, ticks   | 50,867 | 43,647 | 85.8% |
| Incinerate 1293813      | 19,797 | 17,362 | 87.7% |
| Immolate 11668, hit     | 12,249 | 10,767 | 87.9% |
| Shadowburn 18871        | 10,123 |  8,820 | 87.1% |
| Conflagrate 18932       |  7,791 |  6,896 | 88.5% |

- Hits on other enemies: why 11 to 14% show no copy is not measured.

## Hellfire waves

A wave of Hellfire burns the warlock and hits the enemies around them. Count the enemies a wave hits other than the
bane's target, and the copies within 0.25 s of the burn. Leave out waves with another spell's hit in that time.

| Other enemies hit |  Waves | Copies on average | Waves with that many copies |
| ----------------: | -----: | ----------------: | --------------------------: |
|                 0 |    897 |              0.01 |                         894 |
|                 1 |  5,918 |              0.99 |                       5,720 |
|                 2 | 23,806 |              1.97 |                      23,268 |
|                 3 | 26,401 |              2.88 |                      25,074 |
|                 4 | 11,510 |              3.75 |                      10,569 |

- The burn: a wave makes one copy for each other enemy it hits and none for the burn on the warlock.
