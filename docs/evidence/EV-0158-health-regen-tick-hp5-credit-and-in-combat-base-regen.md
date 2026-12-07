# EV-0158: Health regen's tick, its HP5 credit and the in-combat base rate

- Claim: health regenerates on a per-player timer of about 2.02 s that keeps running at full health; each tick credits
  HP5 / 5 health a second over the tick, 0.404 × HP5; no base health regenerates in combat, except a Troll's 0.2 of
  its own out-of-combat tick; and the out-of-combat Spirit tick is 1.517 × the class's table rate.
- Sources: local combat logs (advanced logging) of players of every class from level 8 to 60, solo and in dungeon
  groups, with each pass's logs below; HP5 from the COMBATANT_INFO gear and aura lists, and Spirit and level from the
  StatLedger addon where a ledger covers the log
- Game build: 1.60.1 builds by log date: not recorded for the logs of 2026-09-27 to 2026-10-13, then 70245, 70532,
  70630 to 70707, 70755, 70790, 70840, 70862, 70888, 70938, 70959 (the logs of 2026-11-17 on US servers and of
  2026-11-18 to 11-20), 71037 (the logs from the evening of 2026-11-20) and 71091 (the group logs of 2026-11-24 and
  11-25); the hotfix each player ran is not recorded
- Date: 2026-09-27 to 2026-11-25
- Pull request: #655, #1361

## Method

A player's regen is the residual between two of their own advanced-logging health snapshots. The residual is the change
in health, minus heals (amount less overheal), plus damage taken (amount less overkill). Count a pair only when max
health is unchanged and health is below max at both ends. Count it only when nobody died between. Deep combat means no
gap over 4 s between combat events. Out of combat means 6 s or more after the last, with no food, drink or first aid.
Take the whole residual in combat as HP5, since base regen is 0 there. So a fixed credit of x a tick shows integer ticks
alternating between floor(x) and ceil(x), with the fraction carried.

Scripts, pickles and tables are in the research folder's `health-regen/`, one `run_<date>.sh` per pass.

## The tick

- Phase fits on three players of the first pass (116 logs, 2026-09-27 to 2026-10-23). Of the positive residuals, 97 to
  99% fall on a 2.02–2.03 s grid, 95.6% at 2.00 s and 88% at 2.10 s. The best-sampled one has 1,200 positives over 129
  windows. Two later players fit 97.5% at 2.01 s and 97.1% at 2.02 s.
- The timer runs per player with any phase. Damage taken does not reset it. Own casts credit no health between ticks (1
  of 333 intervals after a cast against 1 of 370 other lines).
- Full health does not stop the timer. A hit that ends a stretch of 2.5 s or more at full health restores the first tick
  to the grid from before the stretch:

| Logs                    | Cases, gap < 40 s, both arcs tight | Back within 0.3 s | Controls (hit while hurt) | A restarted timer gives |
| ----------------------- | ---------------------------------: | ----------------: | ------------------------: | ----------------------: |
| 179 logs to 2026-11-15  |                   794, 288 players |             92.9% |            94.5%, n 3,937 |                   29.6% |
| 20 logs, 11-13 to 11-18 |                                 77 |             90.9% |              94.7%, n 588 |                   29.6% |

One log of the second set is a second recording of a session the first set holds, so the two sets are not wholly
independent. The phase was lost on at most 1.6% of the first set's cases (95% upper 3.6%). The delay from the hit to the
first tick spreads evenly over the tick, with no fixed delay, in and out of combat.

- Both sets fit a mean period of 2.025 s slightly better than 2.02 s. At 2.02 s the mean phase residual drifts +0.04 to
  +0.11 s over 6–40 s gaps. At 2.025 s it stays within ±0.03 s. The sim keeps 2.02 s (owner ruling, 2026-11-28).

## HP5 per tick

Take single in-combat ticks of players whose HP5 the logs state. Upper is the count of ticks at the higher of the two
modal values. Each hypothesis predicts its share from the fraction of x × HP5. p is a two-sided binomial test.

| HP5 (source)         | Class, level          | Ticks | Upper | 0.400 predicts | 0.404 predicts | p against 0.400 / 0.404 |
| -------------------- | --------------------- | ----: | ----: | -------------: | -------------: | ----------------------- |
| 31 (gear)            | priest, 48            |   263 |   131 |          0.400 |          0.524 | pairs below             |
| 16 (two gear pieces) | warrior, 59           | 1,367 |   690 |          0.400 |          0.464 | 6.3e-15 / 0.0028        |
| 27 (two gear pieces) | paladin, 56           |   269 |   252 |          0.800 |          0.908 | 4.6e-10 / 0.115         |
| 12 (gear)            | warrior, 57           |   241 |   212 |          0.800 |          0.848 | 0.0015 / 0.195          |
| 9 (gear)             | druid, 55             |   705 |   459 |          0.600 |          0.636 | 0.006 / 0.43            |
| 8 (gear)             | paladin, 49           |   700 |   168 |          0.200 |          0.232 | 0.011 / 0.64            |
| 8 (gear)             | shaman, 39            |   264 |    73 |          0.200 |          0.232 | 0.0035 / 0.105          |
| 8 (gear)             | warrior, 48           |   367 |    92 |          0.200 |          0.232 | 0.021 / 0.43            |
| 11 (gear)            | druid, 51             |   218 |   101 |          0.400 |          0.444 | 0.067 / 0.61            |
| 9, 14 (gear)         | priests               |   138 |    89 |          0.600 |    0.636–0.656 | 0.42–0.58 / 0.70–0.74   |
| 12 (gear)            | shaman, 55            |    94 |    71 |          0.800 |          0.848 | 0.34 / 0.025, mixed     |
| 9 (gear)             | shaman, 55            |   480 |   278 |          0.600 |          0.636 | 0.38 / 0.012, mixed     |
| 5 (gear), 3 players  | rogues, warrior 52–56 | 1,060 |    14 |              0 |          0.020 | none allowed / 0.12     |
| 5 (gear)             | hunter, 51            |   108 |     0 |              0 |          0.020 | 1 / 0.23                |
| 12 (gear)            | warrior               |   831 |   717 |          0.800 |          0.848 | 2.9e-6 / 0.25           |
| 8 (gear), 3 players  | warriors              | 1,831 |   413 |          0.200 |          0.232 | 0.09–0.20 / 0.68–0.85   |
| 8 (gear)             | druid                 |    35 |     8 |          0.200 |          0.232 | 0.80 / 1                |
| 5 (gear)             | paladin, 60           |   287 |    13 |              0 |          0.020 | none allowed / 0.012    |
| 8, 5 (gear)          | shamans, 60           |   450 |    59 |       0.200, 0 |   0.232, 0.020 | mixed                   |

- The 31 HP5 priest's ticks of 12 or 13 average 12.51 over 288 intervals, 263 of them single (0.404 gives 12.52, 0.400
  gives 12.40). Of 173 consecutive pairs, 2 are 12-12 and 7 are 13-13. A 12.40 credit gives about 35 12-12 pairs and no
  13-13.
- Earlier wearers of 5, 8, 9 and 12 HP5 read 2.021, 3.247, 3.631 and 4.852–4.866 a tick. Each is nearer 0.404 × HP5 than
  0.400 × HP5 (the 9 HP5 one barely).
- The 16 HP5 warrior reads 6.505 a tick, 0.4066 × HP5, above both hypotheses. HP5 the logs do not list would explain
  it. Several wearers read 0.405 to 0.41 × HP5. The sim keeps 0.404 and counts them as server variance (owner ruling,
  2026-11-28).
- Every shaman wearer's histogram holds ticks well off the modal pair. They run 1 to 3 for the 12 HP5 one and 1 to 6
  for the 9 HP5 one. So their counts are mixed. Shamans take the same 0.404 × HP5 as every class, and the mixed ticks
  are left out (owner ruling, 2026-11-28).
- At 5 HP5, 0.400 × HP5 is a whole 2 and allows no tick of 3. Two rogues and a warrior read 3 on 4 of 219, 5 of 274 and
  5 of 567 ticks. That is 14 of 1,060 in all, against 21 for 0.404. The hunter above reads none of an expected 2, and a
  second 5 HP5 hunter reads 3 on 6 of 127 ticks.
- Minor and Lesser Troll's Blood (2 and 6 HP5) read 0.822 and 2.419 a tick. Demon Armor, Demon Skin and two gear pieces
  read about 0.4 × HP5 on fewer ticks.
- The 5 HP5 paladin of the 2026-11-24 group reads 3 on 13 of 287 ticks, more than 0.404 predicts (5.7). 0.400 allows
  none. Leave levels the logs give only as the gear's required level out of the table.
- Demon Armor reads its row's 15 HP5 without Demonic Aegis. Three level 60 warlocks of the 2026-11-19 and 11-25 groups
  regenerate 1.505 to 1.539 × the out-of-combat table rate. That is once 15 × 0.404 a tick comes out.
- With Demonic Aegis 2/2, Demon Armor reads 18.5 and 18.6 HP5 on two warlocks with no Spirit part. It reads 19.5 by that
  subtraction on a third. So the talent's factor reads ×1.24 to ×1.3 against its row's ×1.3. The sim keeps the row's
  (owner ruling, 2026-11-28).

## Base regen in combat

- First pass: 8 non-Troll loggers show no positive residual over about 46,000 s of deep combat.
- The ledgers and the logs to 2026-11-10: 137 non-Troll players over 110,456 s.
- The logs of 2026-11-05 to 11-14: 798 of 1,037 player rows under 0.2 a tick, mean 0.018 over about 180,000 s, after
  subtracting HP5. The rows above it carry HP5 the logs do not list. A paladin row of 1.5 to 2.4 a tick matches 0.4 × a
  gear piece of 4 to 6 HP5. A Retribution paladin whose gear is logged reads 0.00 to 0.11 over about 33,000 s.

## The out-of-combat Spirit tick

The game files carry no health regen table. The TBC Classic tables (2.5.1.38043, file ids 3953485 and 3953486) give a
rate per point of Spirit by class and level. One rate holds for the first 50 Spirit and one above. Every out-of-combat
tick the logs show is that rate times one constant, 1.517:

| Players                                                     | k = tick / table rate                                          |
| ----------------------------------------------------------- | -------------------------------------------------------------- |
| Warrior ledgers, levels 15 to 59 (1,541 ticks)              | 1.516 to 1.517 in each band where the table steps              |
| Druid ledgers, levels 23 to 60 (2,085 ticks; level 60: 216) | 1.517 to 1.519; level 60 alone 1.518                           |
| Level 60 group members, by class (2026-11-19 to 11-25 logs) | mage, priest, paladin, druid, shaman 1.49 to 1.54; rogue 1.522 |
| Level 60 warlocks, Demon Armor's 15 × 0.404 taken out       | 1.505 to 1.539                                                 |

Leave out ticks that read about 1.33 times this. The ticks fit sitting, which the logs do not mark.

## Troll Regeneration in combat

Regeneration 20555 raises health regen by 20% and keeps 20% of it in combat. Against the class line, Trolls' out-of-
combat ticks read +21 to +23% (three players, 2026-11-05 to 11-14) and +21% (a level 60 hunter, 2026-11-25). In
combat all eight Trolls of the 2026-11-05 to 11-14 logs read 0.17 to 0.22 of their own out-of-combat tick. Seven of them
read 0.20 to 0.22 over 121 to 634 s each. A level 60 shaman of 2026-11-24 reads 0.36 of the table rate, 0.2 × 1.2 ×
1.517.

The logs to 2026-11-10 hold two groups. Eight Trolls (Berserking casters) read about 0.10, with out-of-combat ticks only
+1 to +11%. Seven read about 0.2. The date does not separate them, and the out-of-combat bases of that pass rest on 2 to
4 ticks each. The sim takes the game files' 0.2, which every Troll of the later logs reads.

Out of combat, Bloodrage stops the Spirit part for 10 s after the cast. The stop lasts a median 10.03 s over 13 casts.
HP5 keeps ticking during that time. In combat Bloodrage stops nothing. 30 Troll warriors of the 2026-11-06 to 11-29 logs
cast it 185 times. Their ticks land 677 times in 665 slots of the 10 s after a cast, against the 647 their own rate
outside gives. The Spirit part is 14.48 a tick against 15.03, with no step at 10 s. The logs give the Spirit, gear HP5
and level of two of them. Their ticks outside read 1.06 and 1.00 of 0.2 × 1.2 × 1.517 × the table rate.
