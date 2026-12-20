# EV-0323: Winged enemies Skyshatter reads are Beasts

- Claim: Skyshatter 1307696 deals its 3 times as much damage to Stormwraith 250071 and Howling Matriarch 265265, both
  Beasts, from 1 wearer in 1 report.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), 6,786 reports. Skyshatter hits are in
  21 of them: 2RWmArPbxVfNBYtz, 2yanHZdDhTFkr4Mf, 4Dt1CKhjXJYTA7pm, 4dCWPVbtDLFGnfX1, 6k73Fja9ARJBvhwQ,
  7NJ3wZcxzrVdFmg9, C7fMkvLXWnZN3QTa, CcYQBHm3xTjPrRbk, M1gJNvdYkX9nC64Z, MKv2dDzb96Qa1gyL, TcRzCgyt6q1HbPr4,
  VJWdXpAfBxhF1zQN, YJ8xpXf9vhWPNyab, jdNPpHmXG8QnkaBz, kjP4gfLp2QdxFZwT, pmqd9YCQJ1V6jTxZ, r6KTLdhcAPHMYGaw,
  rB47jqTNwFLdfA8V, wN92GQBH6Vdk8ZTn, x2FG6bAHnm4dQP7M and xYCZ1XkLp2qPcj3W. The type checks are in Nq4WytD8TaXnRzrY,
  qk7cX3zvZ1BDGyLr, RKFrhaVYP3Bv947D, VBqhc6Z2WaDHMNQv and zYDQcBnXVGWwbN2j
- Game build: 1.60.1.71346 to 1.60.1.71542 by report start. The reports are other players', so the hotfix each player
  ran is not recorded
- Date: 2026-12-09 to 2026-12-19
- Pull request: #1724

Skyshatter's tooltip reads "Deals $s2 times as much damage to Dragonkin and Winged enemies", and `$s2` is 3. No creature
type in the game files is Winged.

## Method

1. Take every Skyshatter 1307696 damage event a wearer of Secare'alas, Edge of Shattering Skies 278461 deals. Keep
   non-critical hits above 0.
2. Group the hits by the target's NPC id. Read each NPC's median against the median of all hits.
3. Find the mob type of each NPC that reads 3 times as much in the same reports. Use the casts that a creature type
   gates:
    - Soothe Animal 9901 lands on Beasts only.
    - Hibernate 18658 passes Beasts and Dragonkin, immune results included.
    - Beast Lore 1462 lands on Beasts only.

## Skyshatter hits

All 2,931 non-critical hits from 21 wearer-reports read a median of 68.

| Target              | NPC    | Hits  | Wearers | Median | Times the median |
| ------------------- | ------ | ----- | ------- | ------ | ---------------- |
| Stormwraith         | 250071 | 11    | 1       | 204    | 3.0              |
| Astraea             | 261790 | 2     | 1       | 199.5  | 2.9              |
| Howling Matriarch   | 265265 | 3     | 1       | 195    | 2.9              |
| Onyxian Lair Guard  | 267197 | 22    | 4       | 192    | 2.8              |
| Onyxia              | 10184  | 130   | 6       | 191    | 2.8              |
| Overlord Wyrmthalak | 9568   | 7     | 1       | 180    | 2.6              |
| Onyxian Whelp       | 11262  | 26    | 5       | 173    | 2.5              |
| Onyxian Warder      | 12129  | 11    | 2       | 166    | 2.4              |
| Valdrus Blackthorne | 250079 | 2,443 | 13      | 68     | 1.0              |

Every other target reads 54 to 78.

## Findings

- Stormwraith: Skyshatter reads 3 times as much in 4dCWPVbtDLFGnfX1 fight 33, 00:01:35.227 to 00:04:00.636. A hunter's
  Beast Lore lands on it in Nq4WytD8TaXnRzrY fight 26 at 00:01:45.056. Stormwraith is a Winged Beast.
- Howling Matriarch: Skyshatter reads 3 times as much in 4dCWPVbtDLFGnfX1 fights 30 and 31, 00:00:48.551 to
  00:01:05.837. A druid's Soothe Animal lands on it 7 times in qk7cX3zvZ1BDGyLr fight 186, from 00:00:00.249. Hibernate
  meets an immune result in RKFrhaVYP3Bv947D at 00:00:42.227, VBqhc6Z2WaDHMNQv at 00:00:14.761 and zYDQcBnXVGWwbN2j at
  00:00:34.046. Howling Matriarch is a Winged Beast.
- Control: the same wearer's Instant Poison 11337, also Nature, reads 135 on Stormwraith and 127 on Howling Matriarch,
  against 118 to 138 on the other targets. Neither takes more Nature damage from another effect.
- Onyxia and the Onyxian Lair Guards, Whelps and Warders: Dragonkin, which the tooltip names.
- Astraea: Dragonkin or Winged. Spearing Strike reads twice as much on her, which a mounted Winged creature also takes.
  Her mob type is not tested.
- Overlord Wyrmthalak: reads 2.6 times the median from 1 wearer. His mob type is not tested.
- Valdrus Blackthorne, the Wild King: 2,443 hits from 13 wearers read 1.0. He is not Winged.
