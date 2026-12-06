# EV-0148: Only white swings, Windfury Totem hits, Heroic Strike and Cleave roll Unbridled Wrath

- Claim: Unbridled Wrath 12322 rolls on landed white swings, Windfury Totem hits, Heroic Strike and each target a
  Cleave lands on, at the 60% its rank 5 row states; Shield Slam, Revenge, Thunder Clap, Retaliation, Victory Rush and
  Shield Bash roll none. Warrior's Resolve procs about once a minute on landed white swings and Windfury Totem hits.
  Master of Defense, Shield Specialization and Shield Spike fire on about every dodge or parry, block, and block
  respectively.
- Sources: combat log, a level 60 Protection warrior with a one-handed sword, Argent Avenger, and a shield (Unbridled
  Wrath 5/5, Master of Defense 2/2, Shield Specialization 5/5, Enrage 5/5, Reckless Swings, 6 pieces of Battlegear of
  Valor), in groups with Windfury Totem at times, in Blackrock Depths, Scholomance, Lower and Upper Blackrock Spire and
  Stratholme
- Game build: 1.60.1.70938, hotfix push 114122; whether the player relogged is not recorded
- Date: 2026-11-17 22:09 to 2026-11-18 07:54 UTC
- Pull request: #1099

## Method

Count only the stretches inside the five instances. A hit is one of the warrior's own damage or miss lines. The lines
are:

- a white swing
- a Windfury Totem hit (10610)
- a Heroic Strike, Cleave, Shield Slam, Revenge, Thunder Clap, Retaliation, Victory Rush or Shield Bash

Landed means a hit, a crit or a glancing blow. A proc is an energize of 12964. A hit has one when it logs from 5 ms
before the hit to 40 ms after it. A hit is isolated when the warrior logs no other hit within 100 ms of it. A Cleave's
lines on its targets log within 3 ms of each other, nearly all in the same ms. Count them as one cast. Count each line
of one Thunder Clap or Retaliation as a hit. Lines of one Thunder Clap or Retaliation that log in the same ms do not
break each other's isolation. The same window shifted 0.3 to 0.9 s later finds a proc after 0.7% of hits, the rate of
chance coincidence.

## Unbridled Wrath

Isolated landed hits:

| Hit                | With a proc / hits | Share |
| ------------------ | ------------------ | ----: |
| White swing        | 1,241 / 2,109      | 58.8% |
| Heroic Strike      | 248 / 402          | 61.7% |
| Windfury Totem hit | 16 / 27            | 59.3% |
| Shield Slam        | 0 / 977            |     0 |
| Revenge            | 0 / 601            |     0 |
| Thunder Clap       | 0 / 2,238          |     0 |
| Retaliation        | 0 / 49             |     0 |
| Victory Rush       | 0 / 24             |     0 |
| Shield Bash        | 0 / 44             |     0 |

Isolated Cleave casts, by the targets they landed on:

| Targets landed | Casts | Procs | Per cast |
| -------------: | ----: | ----: | -------: |
|              1 |   146 |    87 |     0.60 |
|              2 |   569 |   678 |     1.19 |

Every landed hit, isolated or not:

| Hit           | With a proc / hits | Share |
| ------------- | ------------------ | ----: |
| White swing   | 1,506 / 2,572      | 58.6% |
| Heroic Strike | 303 / 493          | 61.5% |
| Shield Slam   | 28 / 1,119         |  2.5% |
| Revenge       | 16 / 737           |  2.2% |
| Thunder Clap  | 51 / 2,777         |  1.8% |

Of the 95 Shield Slam, Revenge and Thunder Clap hits with a proc, 75 share it with another hit. That hit is a landed
white swing, Windfury Totem hit, Heroic Strike or Cleave. The other hit's window holds the proc too. The other 20 come
to 0.43% of those abilities' hits, under the 0.7% the shifted window finds.

The instances hold 3,123 energizes of 12964 against 5,252 landed hits of the four kinds that roll it. Those hits are
2,572 white swings, 513 Windfury Totem hits, 493 Heroic Strikes and 1,674 Cleave target hits. The share is 59.5%. No
missed, dodged or parried white swing has one (0 of 248), and no missed, dodged or parried Heroic Strike (0 of 67). Each
of the 77 avoided Cleave lines and 32 avoided Windfury hits that show an energize shares it with a landed hit of those
kinds. The partner is the other target's line, or the hit that brought the Windfury hit.

Push 114115 (2026-11-16), before this log's push 114122, widened 12322's proc mask from melee swings (0x4) to melee
swings and abilities (0x14). EV-0138 reads the same on a dual-wielding Fury warrior after push 114115. The hit lines
read Whirlwind 2 of 425, Heroic Strike 14 of 20 and Cleave 111 of 165. EV-0136's reports run to 2026-11-16, mostly
before that push, so its 0.26% after melee abilities alone reads the old row.

## Warrior's Resolve

Warrior's Resolve (450587) comes from the 6 pieces of Battlegear of Valor, and a proc is its 450589 heal. EV-0144 prices
it on the weapon's base speed, 2.2 s here. Give a proc to a hit when it logs from 10 ms before the hit to 40 ms after
it. Count a proc next to two hits for both. The swings are every landed white swing and Windfury Totem hit.

| Swings                         | Procs / landed hits | Chance | PPM at 2.2 s |
| ------------------------------ | ------------------- | ------ | ------------ |
| White swings                   | 89 / 2,572          | 3.46%  | 0.94         |
| Windfury Totem hits            | 24 / 513            | 4.68%  | 1.28         |
| White swings and Windfury hits | 113 / 3,085         | 3.66%  | 1.00         |

The last row adds the first two, so a heal next to a swing and a Windfury hit counts twice there. Counted once, 110
heals fit a landed swing's or Windfury hit's window, 3.57% and 0.97 PPM.

Hits with a proc:

- Cleave: 0 of 1,674 target hits
- Heroic Strike: 1 of 493
- Shield Slam: 0 of 1,119
- Revenge: 1 of 737

## Master of Defense, Shield Specialization and Shield Spike

The same log's procs on hits taken, counted in the instances:

| Proc                                                | Events | Hits taken                                                                      |
| --------------------------------------------------- | -----: | ------------------------------------------------------------------------------- |
| Master of Defense 2/2, rage                         |  1,518 | 1,521 dodges and parries of swings and physical abilities                       |
| Shield Specialization 5/5, rage                     |  2,145 | 2,108 blocks of swings and abilities, full and partial; ranged attacks left out |
| Shield Spike, Girdle of Extracted Answers (1308777) |  2,086 | 2,100 blocks of swings and physical abilities, full and partial                 |

Each fires on about every hit of its kind. Shield Spike's hits come as little as 0 s apart, with 487 gaps under 1 s.
Yet its row states a 5 s cooldown.
