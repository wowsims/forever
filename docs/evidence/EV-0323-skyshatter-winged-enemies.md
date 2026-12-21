# EV-0323: Skyshatter's Winged enemies are Beasts and Demons

- Claim: Skyshatter 1307696 deals 3 times as much damage to the Beasts Stormwraith 250071 and Howling Matriarch 265265,
  to the Demons Ravus 259905, Darlissa 259906 and Umbrinoth 259913, and to Valdrus Blackthorne 250079 in one of his
  forms, so Winged holds creatures of more than one mob type.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006). Skyshatter hits are in 39 reports:
  2RWmArPbxVfNBYtz, 2yanHZdDhTFkr4Mf, 4Dt1CKhjXJYTA7pm, 4dCWPVbtDLFGnfX1, 6k73Fja9ARJBvhwQ, 7NJ3wZcxzrVdFmg9,
  94ArvxZMwfgbTFm7, 9Fq8JtaQkMYCb6G4, 9PtGpQ2d1YNzwgBF, 9RFvTGQXVK324acD, BnHvW3ftK2DM7gzN, BqcJWhGZYyxbKnt3,
  C7fMkvLXWnZN3QTa, CcYQBHm3xTjPrRbk, FPnfg4DGVvtM1rkN, M1gJNvdYkX9nC64Z, MKv2dDzb96Qa1gyL, NGBj2vh9pkRanLW1,
  QGdt1WvT6VxnmkzM, TcRzCgyt6q1HbPr4, VJWdXpAfBxhF1zQN, VhpRxw8gNcLfH1C9, XPLYnz7rwFA8HxNp, YJ8xpXf9vhWPNyab,
  jdNPpHmXG8QnkaBz, kjP4gfLp2QdxFZwT, nkNByLGCp13fK78Q, pNY6gbcAV4x8Qzjw, pmqd9YCQJ1V6jTxZ, r6KTLdhcAPHMYGaw,
  rB47jqTNwFLdfA8V, rTKqHF9d73bRPMjv, rXzVyYag9DhZcd4C, w7TRg2VfmpWZ8HAb, wN92GQBH6Vdk8ZTn, x2FG6bAHnm4dQP7M,
  xXRCQDb71vZKtk82, xYCZ1XkLp2qPcj3W and yWBkMCPVQY8hAjqX. The type checks are in Nq4WytD8TaXnRzrY,
  qk7cX3zvZ1BDGyLr, RKFrhaVYP3Bv947D, VBqhc6Z2WaDHMNQv, zYDQcBnXVGWwbN2j, and the Exorcism reports named below.
  Umbrinoth's Skyshatter count is ericbtaylorjr's, posted on #1722
  (https://github.com/wowsims/forever/issues/1722#issuecomment-7914025643) without its report codes
- Game build: 1.60.1.71346 to 1.60.1.71542 by report start. The reports are other players', so the hotfix each player
  ran is not recorded
- Date: 2026-12-09 to 2026-12-20 UTC
- Pull request: #1724, #1744

Skyshatter's tooltip reads "Deals $s2 times as much damage to Dragonkin and Winged enemies", and `$s2` is 3. No creature
type in the game files is Winged.

## Method

1. Take every Skyshatter 1307696 damage event a wearer of Secare'alas, Edge of Shattering Skies 278461 deals. Keep
   non-critical hits above 0. Leave out a report that repeats another's upload: gfMV6cPkvjGLzFCD repeats
   rTKqHF9d73bRPMjv, and wQz1KrnJmq8RjZF6 repeats rXzVyYag9DhZcd4C.
2. Group the hits by the target's NPC id. Read each NPC's median against the median of all hits.
3. Count the hits of 150 or more on each NPC, which only a tripled hit reaches. If a boss takes the extra damage in one
   form only, its median hides it.
4. Find the mob type of each NPC that reads 3 times as much. Use the effects that a creature type gates:
    - Soothe Animal 9901 lands on Beasts only.
    - Hibernate 18658 passes Beasts and Dragonkin, immune results included.
    - Beast Lore 1462 lands on Beasts only.
    - Exorcism 879, 5614, 5615, 10312, 10313 and 10314 hits Demons and Undead only.

## Skyshatter hits

All 5,259 non-critical hits from 39 wearer-reports read a median of 67.

| Target              | NPC    | Hits  | Wearers | Median | Hits of 150 or more |
| ------------------- | ------ | ----- | ------- | ------ | ------------------- |
| Valdrus Blackthorne | 250079 | 3,523 | 29      | 68     | 649 (28 wearers)    |
| Onyxia              | 10184  | 130   | 6       | 191    | 129                 |
| Nythus              | 250078 | 62    | 4       | 206.5  | 62                  |
| Stormwraith         | 250071 | 39    | 5       | 198    | 39                  |
| Onyxian Whelp       | 11262  | 26    | 5       | 173    | 23                  |
| Onyxian Lair Guard  | 267197 | 22    | 4       | 192    | 22                  |
| Astraea             | 261790 | 16    | 5       | 203    | 16                  |
| Ravus               | 259905 | 16    | 2       | 206    | 16                  |
| Onyxian Warder      | 12129  | 11    | 2       | 166    | 7                   |
| Vaelorian           | 250081 | 11    | 5       | 66     | 0                   |
| Howling Matriarch   | 265265 | 7     | 3       | 195    | 7                   |
| Overlord Wyrmthalak | 9568   | 7     | 1       | 180    | 7                   |
| Darlissa            | 259906 | 2     | 1       | 183    | 2                   |

On every other target, 90% of hits read 52 to 76.

## Findings

- Stormwraith: Skyshatter reads 3 times as much in 4dCWPVbtDLFGnfX1 fight 33, 00:01:35.227 to 00:04:00.636. A hunter's
  Beast Lore lands on it in Nq4WytD8TaXnRzrY fight 26 at 00:01:45.056. Stormwraith is a Winged Beast.
- Howling Matriarch: Skyshatter reads 3 times as much in 4dCWPVbtDLFGnfX1 fights 30 and 31, 00:00:48.551 to
  00:01:05.837. A druid's Soothe Animal lands on it 7 times in qk7cX3zvZ1BDGyLr fight 186, from 00:00:00.249. Hibernate
  meets an immune result in RKFrhaVYP3Bv947D at 00:00:42.227, VBqhc6Z2WaDHMNQv at 00:00:14.761 and zYDQcBnXVGWwbN2j at
  00:00:34.046. Howling Matriarch is a Winged Beast.
- Ravus: Skyshatter reads 3 times as much in yWBkMCPVQY8hAjqX fight 8, 00:00:04.465 to 00:02:35.518. Exorcism hits him
  69 times in 12 reports, pnDMwL3d7bvX8PAt and vrF8WT6PVXRNAqwK among them. His tooltip makes him a Demon. Ravus is a
  Winged Demon.
- Darlissa: Skyshatter reads 210 and 156 in yWBkMCPVQY8hAjqX fight 8 at 00:02:58.691 and 00:03:02.107. Exorcism hits
  her 215 times in 20 reports, cBWLfMPXvkT3FDzJ and pnDMwL3d7bvX8PAt among them. Her tooltip makes her a Demon.
  Darlissa is a Winged Demon. This rests on 2 hits from 1 wearer.
- Umbrinoth: in ericbtaylorjr's count, all 577 Skyshatter hits from 6 wearers read 3 times as much. These 39 reports
  hold no Skyshatter hits on him. Exorcism hits him 769 times, from 10 of the 17 paladin-reports that cast it, and his
  tooltip makes him a Demon. Umbrinoth is a Winged Demon all fight.
- Valdrus Blackthorne, the Wild King: 649 of his 3,523 hits read 150 or more, from 28 of 29 wearers. None lands before
  00:00:23.558, and his median stays at 68. He is Winged in one of his forms. His tooltip makes him a Humanoid. His mob
  type in that form is not tested.
- Control: the 4dCWPVbtDLFGnfX1 wearer's Instant Poison 11337, also Nature, reads 135 on Stormwraith and 127 on Howling
  Matriarch, against 118 to 138 on the other targets. The yWBkMCPVQY8hAjqX wearer's Instant Poison reads 129.5 on Ravus (12 hits),
  against 109 to 134 on the other targets. None of them takes more Nature damage from another effect.
- Onyxia and the Onyxian Lair Guards, Whelps and Warders: Dragonkin, which the tooltip names.
- Astraea and Nythus: Dragonkin or Winged. Spearing Strike reads twice as much on both, which Dragonkin and mounted
  creatures take. Their tooltips make them Dragonkin.
- Overlord Wyrmthalak: reads 2.7 times the median from 1 wearer. His mob type is not tested.
- Vaelorian: 11 hits from 5 wearers read a median of 66, 1.0 times the median of all hits.
