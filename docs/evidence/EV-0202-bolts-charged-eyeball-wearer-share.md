# EV-0202: About a quarter of Bolt's Charged Eyeball's shocks hit the wearer

- Claim: Of the shocks Bolt's Charged Eyeball (item 280032) casts (1315996), a quarter hit the wearer and the rest
  hit the target when the hit that rolled it struck another unit and killed nothing; each proc casts one shock, never
  one on each. After a killing blow more than half hit the wearer, and after a hit the wearer's own Hellfire dealt to
  the wearer nearly all do.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every player whose gear lists item 280032 or who
  deals 1315996: 1,205 players in 1,088 reports, 1,104 of them with a shock. The report codes are in the scripts'
  inputs and are not listed here.
- Game build: 1.60.1.70862 to 1.60.1.71139 by each report's region and event time, against the time the CDN first
  listed each build (EV-0226 lists them); the reports by build at their start: 2, 13, 135, 117, 280, 134 and 407. No
  raidbots hotfix cache up to 71139's push 114448 holds a record of 1311505 or 1315996 (EV-0226). The hotfix each
  player ran is not recorded.
- Date: 2026-11-10 to 2026-11-28
- Pull request: PRNUM

## Method

Every damage line of 1315996 the wearer sources, a fight another report holds for the same character counted once.
A line counts for the wearer when the wearer is also its target, and for the target otherwise; the target's lines
include its misses and immune lines. No millisecond holds a shock on the wearer and one on another unit together.
The hit before a shock is the wearer's own damage within the 75 ms before it, other than a shock.

## Counts

| Build | On the wearer | On the target | Wearer share |
| ----- | ------------- | ------------- | ------------ |
| 70862 | 113           | 276           | 29.0%        |
| 70888 | 705           | 2,012         | 25.9%        |
| 70938 | 5,550         | 16,048        | 25.7%        |
| 70959 | 4,083         | 11,799        | 25.7%        |
| 71037 | 10,809        | 31,209        | 25.7%        |
| 71091 | 3,051         | 8,626         | 26.1%        |
| 71139 | 13,565        | 39,723        | 25.5%        |
| All   | 37,876        | 109,693       | 25.7%        |

By the hit before the shock, warlocks apart:

| Hit before the shock                        | Players  | On the wearer | Shocks  | Wearer share |
| ------------------------------------------- | -------- | ------------- | ------- | ------------ |
| On another unit, killing nothing            | others   | 35,305        | 140,682 | 25.1%        |
| On another unit, killing nothing            | warlocks | 958           | 3,927   | 24.4%        |
| A killing blow                              | all      | 951           | 1,627   | 58.5%        |
| On the wearer (Hellfire)                    | warlocks | 327           | 346     | 94.5%        |
| On the wearer (Thorncurse, Curse of Thorns) | others   | 97            | 364     | 26.6%        |
| None within 75 ms                           | all      | 238           | 623     | 38.2%        |

The pooled share's binomial 95% range is 25.4% to 25.9%, and the first row's 24.9% to 25.3%. Over the 795 wearers with
50 shocks or more the share runs from 21.2% at the tenth percentile to 30.6% at the ninetieth, with a median of 25.5%.
By class: priest 25.0%, druid 25.4%, hunter 25.3%, paladin 25.3%, rogue 25.5%, mage 25.8%, shaman 25.9%, warrior 26.4%
and warlock 30.2%, whose Hellfire hits on themselves account for the gap.

Of the 1,627 shocks after a killing blow, 951 hit the wearer, 330 the unit that died and 346 another unit.
