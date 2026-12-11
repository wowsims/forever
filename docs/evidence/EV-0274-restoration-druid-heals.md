# EV-0274: Restoration druid heals

- Claim: At level 60 a druid heal is its base plus its coefficient times healing power, times its talents multiplied
  together, with Regrowth Rank 5 at 0.651 of its coefficients, crits at 1.5 times, Wild Growth's ticks a fixed step
  apart, Bloom at the spirit of the expiry and Swiftmend consuming nothing.
- Sources: combat logs `WoWCombatLog-112426_085850` to `WoWCombatLog-120626_072032` with StatLedger, a High Order
  Skyborne druid at levels 57 to 60 in Restoration and Balance
- Game build: 1.60.1.71037, 1.60.1.71091 from the 2026-11-25 08:11 log on, 1.60.1.71139 from the 2026-11-26 08:49 log
  on to the 2026-12-05 14:53 login, then 1.60.1.71309 after that relog; hotfix state not recorded. No heal value moved
  across the builds
- Date: 2026-11-24 to 2026-12-06
- Pull request: #1452
- Later count: Swiftmend across 75 druids, §Swiftmend across druids, in #1462

## Method

Two sets of logs were counted:

- N: the 13 logs from 2026-11-24 08:58 to 2026-11-30 16:05.
- D: the 17 logs from `WoWCombatLog-113026_190926` (2026-11-30 19:09) to 2026-12-06 09:35.

Where both sets counted a rule, this file gives D's count, and N's only for what D lacks.

Read healing power, spirit, crit chance, haste and the talent list from the StatLedger line in force at each heal. H
is that healing power. Then:

- Leave out exact half amounts, which a healing-taken debuff on the target explains, and partial heals.
- Leave the StatLedger gap from 2026-11-27 14:15 to 23:08 out of every fit that reads H, spirit, crit or haste.
- Leave 2026-12-05 20:16 to 20:56 out of the Bloom fits. There the StatLedger's spirit flips between 265 and 305.
- Fit each tick or heal to (base + c × H) × the multipliers, with the game files' base and c. Then fit base and c
  freely. Leave out crits and ticks under 0.75 of the model.
- Count a HoT's ticks from its application to its removal. Call an expiry full when nothing refreshed or removed it.

The talent lists, read from the StatLedger:

- Restoration: Gift of Nature 5/5, Improved Rejuvenation 3/3, Improved Regrowth 5/5, Swiftmend, Nature's Swiftness,
  Bloom, Wild Growth, Living Spirit 3/3, Heart of the Wild 5/5, Reflection 3/3, Naturalist 5/5, Genesis 5/5, Nature's
  Majesty 2/2 and Nature's Splendor. Tranquil Spirit is not taken. In D the list also has Starlight Wrath at rank 4
  and Moonglow at rank 3.
- Balance with Genesis: Genesis 5/5 and Naturalist 5/5, without Gift of Nature.
- Balance before Genesis: N only, levels 57 to 60.

## Amounts

| Spell                              | Game files base, c | Logs fit                              | Count       | Set |
| ---------------------------------- | ------------------ | ------------------------------------- | ----------- | --- |
| Rejuvenation Rank 10 (9841), tick  | 161, 0.2           | 161.01 ± 0.12 + 0.1999 ± 0.0004 H     | 4,205 ticks | D   |
| Regrowth Rank 9 (9858), tick       | 142, 0.071         | 141.91 ± 0.09 + 0.0713 ± 0.0003 H     | 1,140 ticks | D   |
| Regrowth Rank 9 (9858), direct     | 965–1077, 0.286    | c 0.2853 ± 0.0052                     | 374 heals   | D   |
| Healing Touch Rank 10 (9889)       | 1788–2105, 1.0     | c 1.010 ± 0.037                       | 61 heals    | D   |
| Regrowth Rank 5 (8941), tick       | 52, 0.071          | 52.10 ± 0.06 + 0.0459 ± 0.0002 H      | 2,662 ticks | D   |
| Regrowth Rank 5 (8941), direct     | 390–439, 0.286     | c 0.1868 ± 0.0014                     | 932 heals   | D   |
| Tranquility Rank 4 (9863), tick    | 285, 0.067         | 337 on 34 ticks at H 318, model 336.9 | 85 ticks    | D   |
| Wild Growth Rank 3 (1238215), tick | 97, 0.066          | §Wild Growth                          | 6,744 ticks | D   |

- Every heal: a tick or heal is (base + c × H) times the multipliers. The mean over many ticks is the exact value.
  Per build its residual to the model is −0.006 and −0.001 for Rejuvenation, and 0.000 for Regrowth Rank 9 ticks.
- Rejuvenation Ranks 8 and 9 (9839, 9840) and Regrowth Rank 8 (9857): their non-crit tick means fall within ±0.2 of the
  full-coefficient model (N).
- HoTs: a tick reads H when it lands. Of 12 ticks after an H change, 10 match the new H, 2 neither, and none the H at
  application (D).

## Talent multipliers

| Talent                         | Reaches                                                                             | Not                |
| ------------------------------ | ----------------------------------------------------------------------------------- | ------------------ |
| Gift of Nature 5/5, 10%        | Healing Touch, Regrowth's direct heal, Rejuvenation, Regrowth and Wild Growth ticks | Tranquility, Bloom |
| Genesis 5/5, 10%               | Rejuvenation, Regrowth, Wild Growth and Tranquility ticks                           | direct heals       |
| Improved Rejuvenation 3/3, 15% | Rejuvenation                                                                        |                    |
| Naturalist 5/5, 10% damage     |                                                                                     | every heal         |

- Rejuvenation: the multipliers multiply. In Restoration it takes 1.10 × 1.15 × 1.10 = 1.3915 and ticks 321.71 at H
  351, the model's 321.71 (D).
- Regrowth and Wild Growth ticks: × 1.21 in Restoration, × 1.10 in Balance with Genesis. In Balance with Genesis the
  residual is 0.000 for Rejuvenation (64 ticks) and −0.002 for Regrowth (93 ticks) (D).
- Balance before Genesis: Regrowth Rank 8 ticks 131.10 at H 255, the × 1.00 model's 131.10 (N).
- Regrowth's and Healing Touch's direct heals: × 1.10 in Restoration, × 1.0 in Balance with Genesis. With these, the
  non-crits land inside the spell's range after c × H. Regrowth Rank 9 lands inside on 113 of 116 in Restoration and 11 of 12 in
  Balance. Healing Touch lands inside on 51 of 53 and 38 of 39 (D).
- Tranquility ticks: × 1.10 in both lists. Restoration ticks 339 and 340 at H 351 (model 339.4), and Balance with
  Genesis 339 at H 348 (339.1) (D).

## Regrowth ranks

- Regrowth Rank 5 (8941) at level 60: both effects take 0.651 of the game files' coefficients. With the base fixed at 52,
  the ticks fit c 0.0462 (0.650 of 0.071). The direct heal fits c 0.1868, against 0.286 × 0.651 = 0.186.
- Regrowth Rank 5 by build: the direct heal fits c 0.1877 on 1.60.1.71139 and 0.1846 on 1.60.1.71309. The ticks fit
  c 0.0461 on 1.60.1.71309 alone.
- Regrowth Rank 5 direct heals: after 0.188 × H, the non-crits land inside 390 to 439 (D). They do on 233 of 233 on
  1.60.1.71139 and 87 of 88 on 1.60.1.71309.
- Regrowth ranks on one target: they do not stack. A Rank 9 replaces the druid's Rank 5, its removal and application in
  the same millisecond, 82 times. A Rank 5 cast on a target with the Rank 9 up lands its direct heal and no aura, 23 of
  23 (D).

## Crits

- Every heal: a crit heals 1.5 times. Tick crits over the model read 1.4998 to 1.5007 per spell and build, over 7,800
  crits. Tranquility (505 and 509), Swiftmend and Bloom crit for 1.5 times too (D).
- Every heal: the crit chance reads near the sheet's nature crit. On 1.60.1.71139 the Restoration heals other than
  Regrowth crit 15.5% [14.9, 16.2] against a sheet of 15.2% (D). On 1.60.1.71309 they read above the sheet (§Open).

| Restoration, D            | 1.60.1.71139       | 1.60.1.71309       |
| ------------------------- | ------------------ | ------------------ |
| Sheet, heals but Regrowth | 15.2%              | 14.6%              |
| Wild Growth               | 15.2%              | 15.8%              |
| Rejuvenation              | 16.3% [15.2, 17.6] | 15.3%              |
| Bloom                     | 14.7%              | 16.4%              |
| Swiftmend                 | 14.8%              | 20.3% [14.2, 28.3] |
| Sheet + 50, Regrowth      | 65.3%              | 64.7%              |
| Regrowth direct           | 66.5%              | 67.7%              |
| Regrowth ticks            | 65.5% [64.4, 66.5] | 65.3% [63.6, 66.9] |

- Improved Regrowth: its +50% crit reaches Regrowth's ticks as well as its direct heal. Balance with Genesis, without
  the talent, crits 15.5% on Regrowth ticks (D).
- HoT ticks: each tick rolls its crit apart. Crits per application match the binomial (D):

| Crits per application, observed / expected | 0         | 1         | 2         | 3       | 4       |
| ------------------------------------------ | --------- | --------- | --------- | ------- | ------- |
| Rejuvenation                               | 414 / 414 | 391 / 398 | 165 / 153 | 25 / 29 | 2 / 3   |
| Wild Growth                                | 360 / 353 | 448 / 449 | 227 / 245 | 85 / 74 | 17 / 14 |

- Rejuvenation: the first tick crits 15.8%, the later ticks 16.2% (D).
- Regrowth: its ticks crit 65.5% after a direct crit and 65.2% after a direct non-crit (D).

## Durations and ticks

| Spell                        | Ticks | Period | Full expiries with that many ticks |
| ---------------------------- | ----: | -----: | ---------------------------------- |
| Rejuvenation Rank 10 (9841)  |     5 |    3 s | 1,011                              |
| Regrowth Rank 5 (8941)       |     9 |    3 s | 787                                |
| Regrowth Rank 9 (9858)       |     9 |    3 s | 362                                |
| Wild Growth Rank 3 (1238215) |     7 |    1 s | 1,137                              |
| Tranquility Rank 4 (9863)    |     5 |    2 s | 3 full channels of 6               |

- Rejuvenation and Regrowth: the durations are with Nature's Splendor in the Restoration list.
- HoTs: haste changes neither the period nor the tick count. The period reads 3.000 s at 17.3% haste (430 ticks) and at
  2.0% (276 ticks) (N).
- HoTs: the druid's recast on the druid's own HoT restarts its duration and tick grid, and the tick in progress is lost.
  The first tick comes 3.00 s (2.98 to 3.02) after the refresh. Rejuvenation 11 of 11 and Regrowth Rank 9 22 of 22 then
  tick 5 and 9 times (D).

## Wild Growth

- Wild Growth: its ticks step down by a fixed amount, 97 × 1.21 / 7 = 16.77 in Restoration. Tick k (1 to 7) is
  (97 + 0.066 × H) × 1.21 + (4 − k) × 16.77.
- Wild Growth's step: it reads 16.70 to 16.77 at every H from 268 to 404, and 16.76 on 1.60.1.71309. A step in
  proportion to the tick would run from 16.8 to 18.1 over that range.
- Wild Growth: the fixed-step model lands within 3 on 4,760 of 4,770 non-crit ticks (1.60.1.71139) and 1,968 of 1,974
  (1.60.1.71309).
- Wild Growth's targets: it heals the druid's party, pets included. Of 219 casts, 73 reached 6 targets, 122 reached 5, 22
  reached 4 and 2 reached 2 (D).

## Swiftmend

- Swiftmend: it consumes nothing. On 1 of 406 casts an aura left the target within 50 ms after the cast. That was a
  Rejuvenation at its own expiry, 15.0 s after it was applied (D).
- Swiftmend: it heals one full-duration total of the druid's Rejuvenation (5 ticks) or Regrowth (9 ticks) on the target,
  each with that HoT's own multipliers. With both up, it takes the larger total.
- Swiftmend's amount: 392 of 406 match the larger total within 2.5. Of the rest, 11 are half values and 1 reads 0.25
  times. The last 2 matched a Rejuvenation while a Rank 9 landed in the same millisecond over a Rank 5 (D).
- Swiftmend's choice: with Rejuvenation and Regrowth Rank 5 up it takes Rejuvenation's total, 162 of 162. With
  Rejuvenation and Regrowth Rank 9 up it takes Rank 9's, 125 of 125 (D).
- Swiftmend on Regrowth Rank 5: it uses the whole coefficient 0.071, 9 × (52 + 0.071 × H) × 1.21. 5 of 5 (D).

## Swiftmend across druids

- Sources: 34 local combat logs with Swiftmend casts, recorded by one player: druids seen in dungeons and raids, 75
  druids with a comparable Swiftmend. No Warcraft Logs report.
- Game build: 1.60.1 (the log header gives no build number); hotfix state not recorded
- Date: 2026-11-13 to 2026-12-11
- Pull request: #1462

Take every non-crit, unabsorbed Swiftmend (18562) `SPELL_HEAL` whose target has a Rejuvenation or Regrowth of the same
caster up, at any rank: 862 heals. For each HoT up, take the last non-crit, unabsorbed tick of that HoT from that caster
on that target. Take the HoT's tick count as the most ticks any of the caster's applications of it ran from application
to removal, counting only tick counts seen at least 3 times. That is the caster's full duration, which Nature's Splendor
sets. Leave out the 21 heals with no such count.

Two readings predict the heal:

- The HoT's own total: its tick count times its tick, which carries the HoT's multipliers (Gift of Nature's periodic
  effect, Genesis's first effect and Improved Rejuvenation on Rejuvenation) and its duration.
- Swiftmend's own: the HoT's total without its multipliers, under the modifiers whose class flags name Swiftmend (Gift
  of Nature's direct effect and Genesis's second effect). The two match on Regrowth. On Rejuvenation this reading
  heals 1/1.15, 1/1.10 or 1/1.05 of the first for a druid with Improved Rejuvenation at 3, 2 or 1. Adding Swiftmend's
  own modifiers to the first reading heals 1.21 times it at 5/5 Gift of Nature and Genesis.

Compare each heal with the larger prediction of the first reading. Count a heal as a match when it is within 0.5%.

| HoT read, its full duration | Heals | Druids | Match the HoT's total | Half (healing taken) | Other |
| --------------------------- | ----: | -----: | --------------------: | -------------------: | ----: |
| Rejuvenation, 5 ticks       |   492 |     63 |                   431 |                    6 |    55 |
| Rejuvenation, 4 ticks       |    89 |     12 |                    67 |                    0 |    22 |
| Regrowth, 9 ticks           |   219 |     34 |                   195 |                    6 |    18 |
| Regrowth, 7 ticks           |    41 |      6 |                    27 |                    0 |    14 |

- Swiftmend's amount: it is the HoT's tick count times its tick. Druids whose Rejuvenation runs 4 ticks are healed
  4 ticks' worth, and those whose Rejuvenation runs 5 ticks get 5. Regrowth reads 7 and 9 ticks the same way.
- Swiftmend's multipliers: they are the HoT's. No Rejuvenation-read heal lands within 0.5% of 1/1.15, 1/1.10 or 1/1.05
  of the HoT's total, and no heal lands at 1.21 times it.
- The Other column: those heals stay in the counts. A tick and a Swiftmend at different healing power, a healing-taken
  effect or a tick older than the HoT's last refresh moves the ratio. None of them falls on another reading's ratio.
- The druids: talent lists are not in these logs. The 75 druids are not one build, as the 4-tick and 7-tick groups
  show.

## Bloom

- Bloom: it heals 100% of the druid's spirit, Living Spirit included, when a Rejuvenation or Regrowth expires. No talent
  multiplies it.
- Bloom's amount: it matches spirit within 1 on 1,502 of 1,508 (1.60.1.71139) and 487 of 490 (1.60.1.71309) (D).
- Bloom's spirit: it reads spirit at the expiry. Where spirit changed between application and expiry, Bloom took the
  expiry value 32 of 32 times (D).
- Bloom's trigger: it heals on 2,132 of 2,134 expiries, 4 of 110 early removals and 0 of 75 refreshes (D).
- Bloom in the log: its heal may log 0 to 1 ms before the HoT's removal (N).

## Cast times

| Spell         | Cast time         | Logged at 2.0% haste (model)                       | Logged at 17.3% haste (model), N |
| ------------- | ----------------- | -------------------------------------------------- | -------------------------------- |
| Regrowth      | 2.0 s             | 1.965 (1.961), 1,228 casts                         | 1.710 (1.705), 534 casts         |
| Healing Touch | 3.5 − 0.5 = 3.0 s | Restoration 2.944 and 2.947, Balance 2.939 (2.941) | 2.559 to 2.567 (2.558), 9 casts  |
| Wild Growth   | 3.0 − 0.5 = 2.5 s | 2.457 and 2.458 (2.451)                            | 2.138 (2.131)                    |
| Rebirth       | 2.0 s             | 1.965 (1.961), 2 casts                             |                                  |
| Revive        | 10 s              | 9.812 (9.804), 27 casts                            |                                  |

- Every cast time: it is the spell's cast time after talents, divided by 1 + haste.
- Naturalist 5/5: it takes 0.5 s off Healing Touch and Wild Growth in both talent lists.
- Regrowth Rank 5: one cast under a 24.4% slow took 2.651 s (model 2.647) (D).

## Costs

- Every heal: the mana taken is the spell's whole cost. Moonglow at rank 3 cuts none of them. The rest read 1 to 7
  under, where an energize landed in the same moment (D):

| Spell           | Mana taken | Casts that match |
| --------------- | ---------: | ---------------- |
| Regrowth Rank 5 |        250 | 229 of 242       |
| Regrowth Rank 9 |        525 | 90 of 102        |
| Rejuvenation    |        335 | 14 of 14         |
| Wild Growth     |      1,050 | 33 of 36         |
| Healing Touch   |        755 | 8 of 10          |
| Swiftmend       |        249 | 7 of 7           |

- Swiftmend's cost: 249 is 20% of the druid's base mana of 1,244.
- Moonglow: it cut Thorns from 320 to 240 and Nature's Grasp from 125 to 94, one cast each (D).
- Clearcasting: it makes every heal free, and the heal uses it. Regrowth 125, Wild Growth 69, Healing Touch 13,
  Rejuvenation 9, Swiftmend 9 and Tranquility 1 (D).
- The Quick and the Dead (1262307): it makes helpful spells free while it is up, and entering combat ends it.
  Regrowth 18, Rejuvenation 10, Healing Touch 7 and Wild Growth 5 were free under it (D). 44 of 44 heals with it up were
  free (N).

## Nature's Swiftness

- Nature's Swiftness: it makes the next spell its class flags name instant, and that spell uses it. Healing Touch 14,
  Regrowth 11, Wild Growth 1 and Wrath 1 used it, and 1 went unused (D).
- Nature's Swiftness's cooldown: recasts came at least 192.5 s apart, against its 180 s (D).

## Open

- Regrowth Rank 5's 0.651: the priest rule of EV-0243, clamp((32 + MaxLevel − level) / 20), gives 0.65 for Rank 5's
  MaxLevel of 41. Two ranks pin no druid rule, so this fit is a lead only.
- Crit chance on 1.60.1.71309: the heals other than Regrowth crit 15.8% [14.8, 16.9] and Wild Growth 15.8% [14.4,
  17.4], both above the sheet's 14.6% (D).
- Swiftmend: the larger total and the higher spell level pick the same HoT on every pairing in these logs.
- Tranquility: its crits read 16 of 150 over N and D, 10.7% [6.7, 16.6], against a sheet of 14% to 16%.
- Bloom on a dispel: 7 half values were not split into dispels and healing-taken debuffs.
- Direct heals' roll: the non-crits put 3 heals just past the range edge, against 9.8 if the base and the spell power
  part rolled apart.
