# EV-0235: Last Stand's fade takes its health away

- Claim: when a raise of maximum health fades (Last Stand, 12976 from 12975), current health drops by the raise, down
  to 1 at the lowest; it is not only capped at the lower maximum
- Sources: combat log, 54 local advanced combat logs of 2026-11-05 to 2026-11-29, 32 of them with a fade of 12976 on a
  player; 139 fades over 27 warriors
- Game build: 1.60.1, 1.60.1.70888 to 1.60.1.71139 by log date (70938 from 2026-11-13, 70959 from 2026-11-17, 71037
  from 2026-11-20, 71091 from 2026-11-24, 71139 from 2026-11-25); the hotfix each log ran on is not recorded
- Date: 2026-11-08 to 2026-11-29
- Pull request: #655

## Method

The fade (`SPELL_AURA_REMOVED`) carries no health. The warrior's health comes from the advanced block of the events
around it whose unit is the warrior. The readings are the last one before the fade and the first after it, both within
3 s. The logged maximum can trail the fade by about 2 s while current health has already dropped. So the raise is the
drop in maximum health, read from the first maximum below the one before the fade within 6 s. Each fade is sorted by
which prediction the reading after it sits nearer. The predictions are current health minus the raise (the loss) and
current health capped at the lower maximum (the cap). A pair is clean when no damage or heal lands on the warrior
between the two readings. It is strictly clean when neither reading is itself one.

## Counts

| Fades                    | Count | Nearer the loss | Nearer the cap | Tie |
| ------------------------ | ----: | --------------: | -------------: | --: |
| Both readings within 3 s |    77 |              74 |              1 |   2 |
| Clean                    |    56 |              53 |              1 |   2 |
| Strictly clean           |    38 |              35 |              0 |   1 |

- 34 of the 77 match the loss to the point, 33 of the clean 56 and 26 of the strictly clean 38. No fade with health
  below the maximum ends at the cap.
- The one fade nearer the cap runs the loss below 1. Health was 251 under a raise of 578. The next hit is 10 with 9
  overkill (health 1 before it), and the warrior dies.
- A loss that would take health below 1 leaves 1: 422 of 3264 under a raise of 753 reads 1 of 3264 after the fade.
- One tie is a warrior at full health, where the loss and the cap agree. The other reads after a heal halfway between
  the two.

| Before the fade |                      After the fade | Raise |
| --------------: | ----------------------------------: | ----: |
|    1800 of 1957 |                        1332 of 1489 |   468 |
|    1141 of 2169 |                         641 of 1669 |   500 |
|    1845 of 2194 | 1339 of 2194, the maximum then 1688 |   506 |
|    1312 of 1943 |                         864 of 1495 |   448 |
|    1032 of 2432 |                         471 of 1871 |   561 |
|    2652 of 3079 |                        1942 of 2369 |   710 |
