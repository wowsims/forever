# EV-0333: Bane of Agony keeps the Blood Fury it landed with

- Claim: Bane of Agony (rank 6, 11713) reads spell power as each tick lands, gear, trinkets and potions included, but
  its share from Blood Fury (20572) is the one the Bane landed with: Blood Fury gained while the Bane runs adds
  nothing, and Blood Fury that fades while it runs takes nothing away. Corruption, Immolate and Siphon Life take Blood
  Fury at each tick.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every caster event table on disk with a Blood Fury
  event (4,387 reports), and every warlock stream on disk with a Bane of Agony tick (416 reports); a combat log with
  advanced logging attached to issue #1668, an orc warlock at level 60 against Ice Thistle Yetis (2026-12-17 12:28
  local time, UTC-7). The report codes and fights are not listed here.
- Game build: the event tables 1.60.1.71139 in 2,425 reports, 71309 in 1,832 and 71346 in 130; the streams 71139 in 4,
  71309 in 29, 71346 in 156, 71427 in 86 and 71542 in 141; the combat log 71427. Builds are dated as EV-0136 §Count of
  the 2026-11-05 to 2026-12-20 reports dates them (71139 from 2026-11-25 19:14 UTC, 71309 from 2026-12-05 00:57 UTC,
  71346 from 2026-12-09 00:58 UTC, 71427 from 2026-12-14 18:41 UTC, 71542 from 2026-12-18 00:58 UTC). The logs are
  other players', so the hotfix each player ran is not recorded.
- Date: 2026-11-30 to 2026-12-23
- Pull request: #1798

## Method

Pair two consecutive non-crit ticks of one dot on one target, 0.3 to 3.6 s apart, when they differ by at most 12%, so
that no ramp step or recast falls between them. Sort each pair by the caster's buff changes between the two ticks:

- none, the control
- exactly one Blood Fury gain or loss
- in the streams, exactly one change of another buff, with no Bane recast and no Wrack change between the ticks

Count whether the second tick is higher, the same or lower. A buff whose spell power a running dot reads moves the
second tick in its direction. The event tables carry no debuff events, so their pairs do not leave out
recasts or other buff changes. The controls of Corruption, Immolate and Siphon Life move about a third of the time
because their ticks alternate between two adjacent integers: 3,141 of 5,745 windows of four Corruption ticks within one
point of each other hold both.

For the share Blood Fury leaves at landing, take the streams' Banes that ran without Wrack. Group each owner's middle
third ticks (the 5th to the 8th) by the owner's buffs at the tick, Blood Fury left out, and by 3-minute window. Where a
group holds at least two ticks of Banes landed inside Blood Fury and two of Banes landed outside it, compare the two
medians.

## Counts

Blood Fury between two ticks, event tables:

| Dot         | Change            | Pairs     | Up    | Same  | Down  |
| ----------- | ----------------- | --------- | ----- | ----- | ----- |
| Agony       | none              | 1,224,652 | 1.4%  | 97.8% | 0.8%  |
| Agony       | Blood Fury gained | 9,687     | 7.7%  | 91.6% | 0.7%  |
| Agony       | Blood Fury lost   | 10,874    | 1.1%  | 97.6% | 1.4%  |
| Corruption  | none              | 754,725   | 17.4% | 65.4% | 17.2% |
| Corruption  | Blood Fury gained | 6,732     | 99.0% | 0.4%  | 0.5%  |
| Corruption  | Blood Fury lost   | 9,948     | 0.9%  | 1.0%  | 98.1% |
| Immolate    | none              | 88,116    | 18.0% | 64.4% | 17.6% |
| Immolate    | Blood Fury gained | 1,156     | 99.0% | 0.5%  | 0.4%  |
| Immolate    | Blood Fury lost   | 2,049     | 1.5%  | 2.3%  | 96.2% |
| Siphon Life | none              | 395,135   | 17.3% | 65.7% | 17.1% |
| Siphon Life | Blood Fury gained | 2,463     | 98.3% | 1.4%  | 0.3%  |
| Siphon Life | Blood Fury lost   | 6,451     | 0.7%  | 0.8%  | 98.6% |

Other buffs between two Agony ticks, streams:

| Change                                    | Pairs   | Up    | Same  | Down  |
| ----------------------------------------- | ------- | ----- | ----- | ----- |
| none                                      | 290,943 | 1.0%  | 98.8% | 0.2%  |
| Draconic Infused Emblem (1318930) gained  | 709     | 97.2% | 2.8%  | 0.0%  |
| Draconic Infused Emblem lost              | 1,494   | 2.9%  | 3.3%  | 93.8% |
| Major Spellblasting Potion (1251932) lost | 400     | 10.0% | 1.0%  | 89.0% |
| Blood Fury gained                         | 192     | 3.1%  | 96.4% | 0.5%  |
| Blood Fury lost                           | 661     | 0.3%  | 99.5% | 0.2%  |

Banes landed inside Blood Fury against Banes landed outside it, under the same other buffs: 72 groups, 46 higher, 6
the same and 20 lower, median +5.8%. 30 groups read +3.5% to +12%, 24 of them +5.3% to +7.1%. 10% more spell power
on the share moves a level 60 tick by about that much.

The combat log, non-crit ticks by third, with no other spell power buff:

| Bane                                       | First, middle and last third |
| ------------------------------------------ | ---------------------------- |
| Blood Fury gained 6.8 s after it landed    | 90, 118, 145                 |
| landed inside Blood Fury, which then fades | 96, 124, 152                 |

## Findings

- Bane of Agony: gear, trinket and potion spell power gained or lost while the Bane runs moves the next tick.
- Bane of Agony: Blood Fury gained or lost while the Bane runs moves no tick, and a Bane landed inside Blood Fury keeps
  its higher share after Blood Fury fades.
- Corruption, Immolate and Siphon Life: Blood Fury gained or lost while the dot runs moves the next tick.
- Not counted: whether a Bane landed inside Blood Fury keeps a fixed amount or 10% on spell power gained later. The sim
  keeps the multiplier.
