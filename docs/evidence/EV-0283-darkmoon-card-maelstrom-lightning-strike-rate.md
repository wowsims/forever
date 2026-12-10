# EV-0283: Darkmoon Card: Maelstrom's Lightning Strike rate

- Claim: Darkmoon Card: Maelstrom (19289) casts Lightning Strike (23687) at 1 PPM on landed melee hits, each priced on
  its own weapon's speed, and never on spell hits; the rate is measured.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3002), 148 Hyjal Summit boss kills of 92 wearers in 64
  reports, listed below
- Game build: 1.60.1.71346, by the reports' dates. The logs ran on the live hotfix state of 2026-12-09.
- Date: 2026-12-09
- Pull request: not recorded

Lightning Strike lands about 30 ms after the hit that procs it, never more than 75 ms.

## Method

Take the kills where the wearer has the card in a trinket slot. Leave out hunters and druids in Cat or Bear Form.

- Count every Lightning Strike 23687 as a proc, missed or resisted ones included.
- Count every landed melee hit as one roll: white swings, Windfury Totem and Windfury Weapon hits, melee specials and
  Judgement of Command. Count a hit on each target of Whirlwind or Cleave as its own roll.
- Price a special on the speed of the weapon it strikes with. Shank and the off-hand hits of Mutilate and Whirlwind
  strike with the off hand.
- Price a white swing on the main hand's speed, or for a dual wielder on 2 / (1 / main-hand speed + 1 / off-hand
  speed).
- Read the rate as procs divided by the sum of speed / 60 over all rolls.
- Draw the interval from 2,000 bootstrap draws of whole wearers.
- For the lone hits, take hits with no other event of the wearer from 150 ms before to 100 ms after.

## Rates

| Group                  | Wearers | Procs |  Rolls |  PPM | 95%          | Procs per fight minute |
| ---------------------- | ------: | ----: | -----: | ---: | ------------ | ---------------------: |
| All                    |      92 | 1,346 | 36,307 | 0.98 | [0.94, 1.03] |                   2.82 |
| Rogues                 |      45 |   738 | 22,011 | 1.03 | [0.96, 1.10] |                   2.93 |
| Warriors               |      19 |   311 |  8,502 | 0.91 | [0.85, 0.98] |                   3.50 |
| Shamans                |      20 |   212 |  4,088 | 0.93 | [0.79, 1.09] |                   2.13 |
| Paladins               |       8 |    85 |  1,706 | 0.88 | [0.78, 1.11] |                   2.28 |
| Two-hand or one weapon |      28 |   297 |  5,794 | 0.92 | [0.83, 1.04] |                   2.17 |
| Dual wield             |      64 | 1,049 | 30,513 | 0.99 | [0.94, 1.03] |                   3.08 |

## Lone hits

| Hit                     | Procs | Lone hits |  PPM |
| ----------------------- | ----: | --------: | ---: |
| White swing, dual wield |   312 |     9,784 | 1.02 |
| White swing, two-hand   |    68 |     1,125 | 1.11 |
| Hemorrhage              |    39 |     1,086 | 0.83 |
| Shank                   |    18 |       654 | 1.14 |
| Sinister Strike         |    15 |       290 | 1.11 |
| Heroic Strike           |    16 |       289 | 1.21 |
| Stormstrike             |    19 |       287 | 1.18 |
| Bloodthirst             |    13 |       280 | 1.02 |
| All lone rolls          |   535 |    14,630 | 1.02 |

Spell hits gave no proc in 1,978 lone hits (Earth Shock, Consecration, Lightning Bolt, Shadow Bolt, Flame Shock and Fire
Nova).

## Findings

- Darkmoon Card: Maelstrom: Lightning Strike procs at 0.98 PPM [0.94, 1.03] over all landed melee hits, and at 1.02
  over lone hits.
- Classes: rogues read 1.03, shamans 0.93 and warriors 0.91. Paladins, with 8 wearers, read 0.88.
- Two-hand and dual-wield wearers: they read 0.92 and 0.99.
- ICD: two procs can land in the same millisecond, so the card has none.
- Spell hits: they never proc it.
- Procs per fight minute: they read 2.1 to 3.5 by class. They exceed 1 because every melee hit rolls at its weapon's
  speed.

## Reports and fights

1hxgVNyLr3XvTnkK 5, 11; 1nwD739NkAFq2Wgv 14, 20; 2ZxpvNy8W7VwkAmg 3, 15; 2j1QkZvRNYCx763K 38; 3ChmQ6cMyYtA4fTz 11;
4CaqVMLGf6ryDmFR 2; 4XtJVG8zgaYBCbPK 7, 16; 8zhGmd7XKrfp9kaD 10; 91vqnCG3gABhjWP4 2; A4tZP6MLWfxDqCBT 14;
AFcKZnPtXLHj3gv9 2, 11, 20; AG2KTBxVPb7FNvz4 4, 11; B3k8TFjp9zGanC6H 1; BKcjQAnJL4ygkdCM 4; BXn9brwp2RCkxYFT 17;
C39RrabHdDgzt84F 12, 22; Cx7KZpWwfYcmR4jV 3; DLgGKwa4YrM9cykP 16, 22; DvhgCrkVJTBNbjwZ 17; F1ZqchBgwa6p9Dbf 25;
G3zXZY1p2H8TF4Lq 1; GDxXvBZRp9gqw4cK 3, 14; Gy2ZkCbjgt8TNDd4 10, 19; NRBQZ6wdntbPXTvq 2, 9, 18; NqK6M4DWtm1v9PAa 10, 17;
PgfzVyYKWJ9LbnvC 3; QFV3hywk6xjMW8AY 5, 12, 21; R1pb8FQKHjq2W6M4 2, 11; Rc7wK3TMjaByfmCD 14; THrLavQRWYZJGyxV 28;
XaHDYhKZPWmTNFRy 5, 28; Y4avcBZFrxnq3LPz 22, 28; Y6KBdrDAJvc7hf9P 2; YPXvJqpamhzDgZ3n 3; aX4PGCJ7m8BQq2nN 1;
bcqDhTnGyF1BjtX6 3; cBjFZaygxPNL7dV1 6, 12; cNHmBCwZ4b8h3zrK 34; dJZARNf7x9yQVHXq 24; djg6MCnxVcrmz4y7 3;
fPyMJjQqwhnc3XxC 20; fWdXQPJrxnjbTy8G 22; gZRFKr4Ty7CwVjmq 24; grv1f2nQDj3yKRtY 2, 13; gtWfkwKqLvQVjcrh 2, 10;
h2b7YDy3LgTmVN6R 9, 24; h2yC3N7xFKqVWwDL 4; hfkpwKJ8caXvAWPV 17; j2K3mDxTfvPcwVhg 7, 15, 25; kv9Rx3mDWrbCY1zX 7, 14;
maKT8VtxFjbDBZJ2 13; mqHtzvZVbGakQA4h 21; nDrjdM1fQyH7k8bX 22; qckp28KxvbjN3FRr 2, 17; vjCGV4N1tMA9Y3K8 14;
wDxf1Z8tRWdBa3XM 8, 25; wpkhyHrJPqdfYTa6 7; wt2pD1mQkC697znH 2, 24; y4tD3jdRbpGMxQvc 15; yDbzTN9r4jhfZMp7 10;
yt2zcFAJCQkVgKPa 11; zWBgpP1axKLrTXYw 11, 20; zkt36Kbx1amqjTgy 7; zwRFBLZYfPHGmchJ 11, 25.
