# EV-0250: Icy Chill's proc rate

- Claim: Enchant Weapon - Icy Chill 1894 casts Chilled 20005 at 1 proc per minute on a 1.8 s weapon, read as procs per
  minute on the weapon's base speed, with Seal of Fury's hits rolling it.
- Sources: one combat log of a group in Stratholme, logged with advanced combat logging: a level 60 Protection paladin
  in Seal of Fury, wearing Sageblade 22383 (1.8 s) with Icy Chill in the main hand and a shield
- Game build: 1.60.1 (the log's header gives no build number); hotfix not recorded
- Date: 2026-12-03, 11:28 to 13:31 on the logging machine's clock
- Pull request: #1359

One log and one wearer, with one weapon speed: at a single speed, procs per minute and a flat chance per hit read the
same, so the log cannot tell them apart. No count of public reports (Warcraft Logs) has checked this yet.

The method is EV-0228's. The rate is the procs over Σ(1.8 s ÷ 60) of the rolling hits: the paladin's landed main-hand
white swings (Reckoning's extra swings among them), Holy Strikes, Windfury Totem hits and Seal of Fury's hits, each one
roll. A proc is a Chilled event from the paladin: applied (124), refreshed on a target that still had it (17), or
resisted or immune (6). A killing blow is no roll, and a proc from 20 ms before one to 50 ms after it is dropped
(EV-0153): 56 killing blows and 1 proc. With Seal of Fury's hits left out of the rolls, the rate reads 1.69 [1.44,
1.98].

| Enchant               | Procs | Rolls (white, Seal of Fury, Holy Strike, Windfury) | PPM [95%]         | Rate |
| --------------------- | ----: | -------------------------------------------------- | ----------------- | ---: |
| Icy Chill 1894, 20005 |   147 | 4,869 (2,258, 1,969, 347, 295)                     | 1.01 [0.86, 1.18] |    1 |

Special attacks roll it: 9 procs land on a Holy Strike's target within 50 ms of the strike and 13 within 50 ms of a
Windfury Totem hit, with no other rolling hit between. A white swing and its Seal of Fury hit land in the same
millisecond, so the log does not say which of the two rolled a proc that follows them.
