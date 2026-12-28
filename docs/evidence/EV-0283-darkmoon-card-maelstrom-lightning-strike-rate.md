# EV-0283: Darkmoon Card: Maelstrom's Lightning Strike rate

- Claim: Darkmoon Card: Maelstrom (19289) casts Lightning Strike (23687) at 1 PPM on landed melee hits, each priced on
  its own weapon's speed, and never on spell hits.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3002), 191 wearer-kills of 111 wearers in 91 Hyjal Summit boss
  kills (94 fights in 63 reports), listed below
- Game build: 1.60.1.71346 by report date, after hotfix push 114916 (in the game files of 2026-12-09 22:26 UTC); whether
  each player relogged is not recorded
- Date: fights started 2026-12-09 23:00 to 2026-12-10 00:13 UTC
- Pull request: #1500

Lightning Strike lands about 30 ms after the hit that procs it, never more than 75 ms.

## Method

Take the kills where the wearer has the card in a trinket slot. Leave out hunters and druids in Cat or Bear Form.

- Count a kill that two reports logged once for each wearer.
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
| All                    |     111 | 1,768 | 45,791 | 0.99 | [0.95, 1.02] |                   2.85 |
| Rogues                 |      49 |   819 | 24,414 | 1.02 | [0.96, 1.08] |                   2.89 |
| Warriors               |      29 |   533 | 13,591 | 0.98 | [0.91, 1.05] |                   3.49 |
| Shamans                |      22 |   256 |  4,832 | 0.94 | [0.82, 1.06] |                   2.11 |
| Paladins               |      11 |   160 |  2,954 | 0.93 | [0.83, 1.04] |                   2.53 |
| Two-hand or one weapon |      37 |   468 |  8,581 | 0.97 | [0.88, 1.05] |                   2.32 |
| Dual wield             |      74 | 1,300 | 37,210 | 0.99 | [0.95, 1.04] |                   3.11 |

## Lone hits

| Hit                     | Procs | Lone hits |  PPM |
| ----------------------- | ----: | --------: | ---: |
| White swing, dual wield |   371 |    11,829 | 0.99 |
| White swing, two-hand   |    83 |     1,429 | 1.05 |
| Hemorrhage              |    45 |     1,205 | 0.86 |
| Shank                   |    23 |       719 | 1.31 |
| Heroic Strike           |    33 |       577 | 1.26 |
| Bloodthirst             |    20 |       406 | 1.06 |
| Stormstrike             |    27 |       356 | 1.33 |
| Sinister Strike         |    18 |       340 | 1.13 |
| All lone rolls          |   683 |    18,137 | 1.03 |

Spell hits gave no proc in 2,537 lone hits (Earth Shock, Consecration, Lightning Bolt, Shadow Bolt, Flame Shock and Fire
Nova).

## Findings

- Darkmoon Card: Maelstrom: Lightning Strike procs at 0.99 PPM [0.95, 1.02] over all landed melee hits, and at 1.03
  over lone hits.
- Classes: rogues read 1.02, warriors 0.98, shamans 0.94 and paladins 0.93. Each interval holds 1.
- Two-hand and dual-wield wearers: they read 0.97 and 0.99.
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
mqHtzvZVbGakQA4h 21; nDrjdM1fQyH7k8bX 22; qckp28KxvbjN3FRr 2, 17; vjCGV4N1tMA9Y3K8 14; wDxf1Z8tRWdBa3XM 8, 25;
wpkhyHrJPqdfYTa6 7; wt2pD1mQkC697znH 2, 24; y4tD3jdRbpGMxQvc 15; yDbzTN9r4jhfZMp7 10; yt2zcFAJCQkVgKPa 11;
zWBgpP1axKLrTXYw 11, 20; zkt36Kbx1amqjTgy 7; zwRFBLZYfPHGmchJ 11, 25.
