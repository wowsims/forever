# EV-0173: Chain of the Scarlet Crusade's Enraged Light on every landed melee hit

- Claim: while the 4-piece bonus's Enraging Light (1293673) is up, every landed melee swing or melee ability of the wearer
  that does not kill its target casts Enraged Light (1293675) at that target, and the Enraged Light neither misses nor
  is resisted. The triggered strikes of weapon procs cast none. The damage logs at 17 to 20 and, on part of the hits, at
  53 to 54, three times as much, as the tooltip's Undead multiplier gives; the count does not read the target's
  creature type.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), whole-report wearer streams, fight ids not recorded:
  every streamed run of a wearer with 4 or more pieces, 14 runs of 12 players (11 warriors and a hunter) in
  2PZCz9c1HgtrX7Th, 4YVTAqgG3dtmD8C9, 7NV1DbqPW2vntyRL, CJFAZxNLH4BDV9Ka, RFtjqcPd9yKr26wh, TqpYcJC4varfmFkh,
  ZxWz2nQqXRcYNAbV, c2J4C8kzHaQxnwXW, dVWHbL12mF3gyZ6z, gTPNZcJ9mG4dRC2X, mAwQn61fk4YzcL3P, qw3ZzkBmQYW7pXVH,
  v2aNxQ7mGTdkJryV and xqy2GfPj67XCwrT3. Nine paladin wearers, a check only, in 4D3gfhkxKHVT6Pjw, CnVwmNhJgGRXKtq2,
  DyC3KYB7wAZHz4f6, Hdnh1GJgD4TbQkXL, Ljr8XQmFWJ9n6q4K, cLkwmZbzFDKdPhYn, cfqXhmbrD1KC2n84, g4Y2frPx8kBmj9Tq and
  tWx3Cm4MNaHwvRfq.
- Game build: 1.60.1.70938 to 1.60.1.70959 by report date (70959 from 2026-11-17 15:19 UTC); the hotfix each player ran
  is not recorded
- Date: 2026-11-14 to 2026-11-20
- Pull request: #1156

## Method

Read gear per fight from CombatantInfo. A window runs from an applybuff of 1293673 to its removebuff. Close the window
of an apply with no remove 10 s later. A hit is a damage event of the wearer from a white swing or a spell whose
DefenseType in the game files is melee. It is no periodic tick, and it falls on a hostile target inside a window. Leave
out Thorns, Retribution Aura, Lightning Shield and Fire Shield. An Enraged Light is a damage event of 1293675. Credit it
to a hit on the same target (NPC id and instance). It must land from 5 ms before to 100 ms after the hit. Count killing
blows and hits within 15 ms of a window's end apart. Count the strikes weapon procs trigger (Toofbreak, Wound, Fatal
Wound) apart too.

Scripts and inputs, in `forever-notices-1121`: `scarlet_final.py`, whose output is `scarlet_final.md`.

## Counts

| Wearers                | Runs | Landed non-killing hits | With an Enraged Light | Share |
| ---------------------- | ---: | ----------------------: | --------------------: | ----: |
| Warriors and a hunter  |   14 |                   6,634 |                 6,577 | 99.1% |
| Paladins, a check only |    9 |                   1,725 |                 1,072 | 62.1% |

Of the 57 landed hits with no Enraged Light, 14 dealt no damage (fully absorbed or blocked). Of the 6,591 Enraged
Lights, 6,577 pair with a landed hit, 14 with none, and none lands outside a window. 998 hits in the windows did not
land (miss, dodge, parry), so at most 14 of them could have cast one. The Enraged Lights log 6,410 hits and 181 crits,
with no miss and no resist. They land a median 31 ms after their hit (2nd percentile 16 ms, 98th 49 ms, longest 100 ms).
The 1,043 windows last a median 10.0 s, and consecutive applies stand at least 15.0 s apart (median 28.5 s). The amounts
most logged are 18 (3,247 times), 54 (1,179), 20 (755), 17 (503), 53 (244) and 19 (201).

By what landed, for the warriors and the hunter:

| Hit                  | Landed in a window | With an Enraged Light |  Share |
| -------------------- | -----------------: | --------------------: | -----: |
| White swing          |              3,465 |                 3,440 |  99.3% |
| Shield Slam          |                751 |                   748 |  99.6% |
| Revenge              |                750 |                   747 |  99.6% |
| Cleave               |                502 |                   500 |  99.6% |
| Windfury Totem       |                373 |                   365 |  97.9% |
| Whirlwind            |                301 |                   297 |  98.7% |
| Heroic Strike        |                167 |                   165 |  98.8% |
| Shield Bash          |                 90 |                    88 |  97.8% |
| Retaliation          |                 70 |                    66 |  94.3% |
| Bloodthirst          |                 59 |                    57 |  96.6% |
| Victory Rush         |                 37 |                    37 | 100.0% |
| Execute              |                 32 |                    30 |  93.8% |
| Slam                 |                  9 |                     9 | 100.0% |
| Mortal Strike        |                  8 |                     8 | 100.0% |
| Overpower            |                  7 |                     7 | 100.0% |
| Sweeping Strikes     |                  6 |                     6 | 100.0% |
| Pummel               |                  5 |                     5 | 100.0% |
| Hamstring            |                  1 |                     1 | 100.0% |
| Mocking Blow         |                  1 |                     1 | 100.0% |
| Toofbreak (a proc)   |                120 |                     0 |   0.0% |
| Fatal Wound (a proc) |                 20 |                     0 |   0.0% |

## Paladins

The paladins read 62.1% because their seal strikes and Windfury Totem hits cast it less often:

- White swings 92.9% (696 of 749).
- Holy Strike 97.3% (144 of 148).
- Judgement of Command 100.0% (35 of 35).
- Seals of Command 84.2% (48 of 57).
- Windfury Totem 42.5% (45 of 106).
- Seal of Fury 16.6% (73 of 440).
- Seal of Righteousness 16.3% (31 of 190).

This count does not settle why, and sets nothing here.
