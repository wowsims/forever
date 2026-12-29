# EV-0347: What Libram of Divinity, Burst of Knowledge, Enamored Water Spirit and Totem of Sustaining do

- Claim: Libram of Divinity heals the party on every Judgement cast and on no Swift Judgement, Burst of Knowledge takes
  its 150 mana off a spell's base cost before the talents' percentages, Enamored Water Spirit is a water totem that
  Restorative Totems strengthens, and Totem of Sustaining lets Water Shield hold a fourth charge.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the reports each section names, boss fights only
- Game build: 1.60.1.71346 to 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-09 to 2026-12-24
- Pull request: #1854

## Method

1. Find the wearers in each fight's combatant info, which lists the gear worn at the pull.
2. Take every event the wearer is the source of in up to eight fights of a report.
3. Read each item as its section says.

## Libram of Divinity

Pair each Judgement cast (20271) and each Swift Judgement cast (1310994) with the heals of 1302540 in the 300 ms after
it.

| Report           | Fights                        | Judgements | Healed |
| ---------------- | ----------------------------- | ---------: | -----: |
| QtRyTH71xB4nZ6CG | 1 to 6, 12, 13                |         61 |     61 |
| 9kVPfLt7jyBmhGMZ | 70, 72, 73, 81 to 85          |         95 |     95 |
| 9kVPfLt7jyBmhGMZ | 70, 72, 73, 81 to 83          |         67 |     67 |
| YCLTrzxQ9nZPg3Hm | 23, 44                        |          3 |      3 |
| LZa72J6GrXwhyVxz | 3, 7, 15, 20, 30              |         81 |     81 |
| rBZCztYaVDf3Kd8A | 6, 13, 19, 28, 36, 37, 43, 44 |        158 |    158 |
| MVJqN4pCaL1YT26w | 1, 9, 10, 11, 15, 16          |         88 |     87 |

- Judgement: 552 of 553 casts healed. The row 9kVPfLt7jyBmhGMZ stands twice for its two wearers.
- An avoided Judgement: the target avoided the damage of 4 casts, and all 4 healed.
- Swift Judgement: 27 casts by 4 of the wearers, and none healed.
- Targets: a proc healed 1 to 6 units, 5 of them on 373 of 554 procs. The party's pets are among them. Two of the
  554 are not in the table: they healed 14 and 25 ms into a fight, too early for a
  Judgement cast after the pull.
- Amount: 2,583 heals, of which 452 crit. The normal heals run evenly from 23 to 27, and 34 are lower. The wearer's
  spell power adds nothing.

## Burst of Knowledge

The cost a cast event states is the spell's base cost with the buff and without it, so read the mana the caster has
before and after the cast instead. Compare the casts under 15646 with the same caster's other casts of the spell.

- Sources: FXDyKHPmYGaAfpqM (two wearers), zjJVyFYvKaW7Apf4, 24wjDRzWJTc9HNp3, rBZCztYaVDf3Kd8A, Z4zhqmkBDaCHy96L,
  WJX2ZwPyKhzmgjQN, LZa72J6GrXwhyVxz (three wearers), hjvRWQV4xC7XqM1d (two wearers), xY8pnD1jLCKf37rd

| Spell                     | Base cost | Paid without | Paid under it | 150 off the base first | 150 off last |
| ------------------------- | --------: | -----------: | ------------: | ---------------------: | -----------: |
| Flash Heal 10917          |       380 |          380 |    229 to 230 |                    230 |          230 |
| Greater Heal 10965        |       655 |          556 |           428 |                    429 |          406 |
| Prayer of Mending 1240827 |       390 |          332 |    203 to 204 |                    204 |          182 |
| Greater Heal 2060         |       370 |          313 |    186 to 187 |                    186 |          163 |
| Heal 6064                 |       305 |          259 |    125 to 132 |                    132 |          109 |
| Chain Heal 10623          |       405 |          363 |    225 to 230 |                    229 |          213 |
| Holy Shock 20930          |       325 |          292 |           158 |                    157 |          142 |
| Holy Light 10329          |       580 |          551 |    407 to 408 |                    409 |          401 |

- Reading error: a paid figure comes out low when the caster gains mana between the two readings, and never high. Without
  the buff too, the same spells often read 10 to 20 mana below their usual figure.
- Order: the two orders differ by 8 mana or more on 26 casts of the spells above and the three below. 23 of them paid more
  than 150 off last allows, so the 150 comes off the base cost first.
- The other three: Healing Wave 10396 paid 354 of 560 once, Prayer of Mending 1240827 paid 182 of 390 once, and Healing
  Wave 8005 paid 158 of 340 once. Each is the figure for 150 off last or within 2 of it. The first two spells have
  higher readings from the same casters, 365 and 203. The first order gives 171 for the third.
- Casts left out of the table: those two Healing Waves, and Seal of Wisdom 20357, which paid 38 of 200 where the first
  order gives 45 and the other 30.
- Duration: the buff lasts 9.98 to 10.02 s and no cast ends it.

## Enamored Water Spirit

Take each summon of 24854 and the mana that 24853 gives from it.

| Report           | Fights            | Uses | Mana a tick |
| ---------------- | ----------------- | ---: | ----------: |
| FXDyKHPmYGaAfpqM | 2, 16, 17, 22, 23 |    5 |    41 or 42 |
| CVX94DGKbBQ6MmRP | 5, 7, 19, 33      |    4 |    41 or 42 |
| y26a17nBAQ84PMqp | 2, 4              |    2 |          33 |
| rBZCztYaVDf3Kd8A | 28, 37            |    2 |    41 or 42 |
| MVJqN4pCaL1YT26w | 1, 11, 16, 17     |    4 |    41 or 42 |
| 27x9Vbv3jyYrt4GT | 15, 16, 24, 30    |    4 |    41 or 42 |
| TBFDaQz7MRtW9AnP | 53, 54, 55, 60    |    4 |    41 or 42 |

- Ticks: one every 2 s for 24 s, to the shaman and the party.
- Restorative Totems: 33 mana with the talent's 25% is 41.25. The log gives 41 on 634 ticks and 42 on 215, a mean of
  41.25. The sim rounds down to 41, as it does Mana Spring's.
- The water slot: on the 4 uses with another water totem placed before the 24 s were over, 8166 three times and 10497
  once, the ticks stopped there.
- Global cooldown: the shaman's next spell came 1.4 s or more after most uses. The shorter gaps are to Serenity
  1291103 and Restore Mana 17530, which state no global cooldown.
- Another shaman's Mana Spring: no party in the reports had one ticking together with the spirit, so whether the two add
  up is not known.

## Totem of Sustaining

Take the most Water Shield (408510) charges each fight shows, and the relic the shaman wore at the pull.

| Relic               | Shamans | Fights | Most charges |
| ------------------- | ------: | -----: | -----------: |
| Totem of Sustaining |       5 |     39 |            4 |
| Any other           |       7 |     48 |            3 |

- Sources, Totem of Sustaining: 9kVPfLt7jyBmhGMZ, y26a17nBAQ84PMqp, CVX94DGKbBQ6MmRP, N2ZXKf9Ypaw8Vczb and
  rBZCztYaVDf3Kd8A. Three of the 39 fights show fewer than 4.
- Sources, other relics: FXDyKHPmYGaAfpqM, y26a17nBAQ84PMqp, LZa72J6GrXwhyVxz, MVJqN4pCaL1YT26w, 27x9Vbv3jyYrt4GT,
  TBFDaQz7MRtW9AnP and pLNvRMqXt6hVz2Hr. All 48 fights show 3.
