# EV-0237: Ice Lance Ranks 1 and 2 spell power coefficients

- Claim: Ice Lance Rank 1 (1312002) adds 0.095 of the caster's spell power to its damage, and Rank 2 (400640) adds 0.113.
- Sources: combat logs of two mages on the beta, character levels not recorded, on low-level kobolds with no
  resistance: Rank 2 from `WoWCombatLog-100726_125137` and `WoWCombatLog-100826_172616`, Rank 1 from
  `WoWCombatLog-100926_004135`
- Game build: not recorded, on the beta; hotfix not recorded
- Date: 2026-10-07 to 2026-10-09
- Pull request: #1309

## Method

Each set pairs casts at 0 spell power with casts at a higher spell power, taken back to back. Spell power is the
caster's on the cast line. Only hits on targets that are not frozen count, and crits are left out. The first Rank 2 log
ran with Piercing Ice at rank 3, so its hits are divided by 1.06; the second Rank 2 log and the Rank 1 log ran without
it. The base damage and the coefficient are fitted together by likelihood over the rounded hits, with the base rolled
and the spell power share added on top.

## Counts

| Rank | Log                           | Spell power | Hits | Damage per hit (hits)                                |
| ---- | ----------------------------- | ----------: | ---: | ---------------------------------------------------- |
| 2    | `100726_125137`, Piercing Ice |           0 |   26 | 35:1, 36:2, 37:7, 38:6, 39:3, 41:5, 42:2             |
| 2    | `100726_125137`, Piercing Ice |          58 |   37 | 43:8, 44:5, 45:7, 46:7, 47:3, 48:4, 49:3             |
| 2    | `100826_172616`               |           0 |   41 | 34:6, 35:5, 36:13, 37:5, 38:5, 39:6, 40:1            |
| 2    | `100826_172616`               |          71 |  111 | 41:2, 42:16, 43:19, 44:14, 45:17, 46:25, 47:13, 48:5 |
| 1    | `100926_004135`               |           0 |   54 | 28:4, 29:16, 30:9, 31:11, 32:11, 33:3                |
| 1    | `100926_004135`               |         100 |   25 | 38:6, 39:5, 40:6, 41:5, 42:3                         |

| Rank | Coefficient | 95% interval  | Base fit             |
| ---- | ----------: | ------------- | -------------------- |
| 1    |       0.095 | 0.089 – 0.100 | 30.4 (30.10 – 30.75) |
| 2    |       0.113 | 0.109 – 0.118 | 36.6 (36.35 – 36.85) |

Rank 1's base fits its game files damage at its level cap, 30.1. Rank 2's fits 36.6 where its game files damage is 36,
which the counts leave unexplained. 1/7 falls outside Rank 2's interval.
