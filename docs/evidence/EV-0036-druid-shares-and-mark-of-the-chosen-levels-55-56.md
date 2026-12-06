# EV-0036: Rip Rank 5, Rake Rank 4 and Pounce Bleed Rank 3 shares and Mark of the Chosen, druid levels 55 to 56

- Claim: Rip Rank 5 takes 0.0114 of attack power a tick per combo point up to 4, Rake Rank 4 0.065 on the hit and the
  tick, Pounce Bleed Rank 3 0.025 a tick and takes Genesis, and Ferocious Bite Rank 5 0.037 per combo point; Mark of
  the Chosen (item 17774, trigger 21969) procs only on the melee, ranged and harmful spell hits taken, at about the
  2% the game files state, and no helpful spell taken fired it.
- Sources: combat logs and StatLedger of a druid at levels 55 to 56
- Game build: 1.60.1.70888
- Date: 2026-11-12
- Pull request: #987
- Later count: Rake Rank 4, Pounce Bleed Rank 3 and Ferocious Bite Rank 5, §Count of the 2026-12-05 logs

## Attack power shares

| Spell                       | Value  | Fit                                                                                                                              |
| --------------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------- |
| Rip Rank 5 (9894), periodic | 0.0114 | 190 of 191 ticks, k 0.011365 to 0.011405; 109 of the 191 ticks were 5-point Rips and the share on all 5 points fits none of them |

## Mark of the Chosen

The row's ProcTypeMask also names helpful spells taken, but every proc in the logs followed a hit taken.

| Reading                             | Measured                                                           |
| ----------------------------------- | ------------------------------------------------------------------ |
| Procs on eligible landed hits taken | 5 procs on 392 landed hits taken, 1.28%, 95% interval 0.55 to 2.95 |
| Procs off a helpful spell taken     | none                                                               |

## Count of the 2026-12-05 logs

- Sources: combat log with StatLedger and ThreatLog, a Tauren feral druid at level 60 in a Stratholme group, 18:46 to
  20:56 CET
- Game build: 1.60.1.71309, after the 2026-12-05 tuning hotfix (live about 05:10 UTC), logged in after it
- Date: 2026-12-05
- Pull request: #1426

The method is EV-0268 §Method.

| Spell                                | Value                 | Fit                                                                                                                                                                           |
| ------------------------------------ | --------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Rake Rank 4 (9904), direct           | 0.065                 | 176 of 176 hits                                                                                                                                                               |
| Rake Rank 4 (9904), periodic         | 0.065                 | 394 of 398 ticks                                                                                                                                                              |
| Pounce Bleed Rank 3 (9826), periodic | 0.025, with Genesis   | 17 of 17 ticks with Rend and Tear; without Genesis 0 of 17; the ticks show only two readings, so the share is held at the 0.025 that EV-0033 and EV-0034 fit on Ranks 1 and 2 |
| Ferocious Bite Rank 5 (22829)        | 0.037 per combo point | 27 of 27 bites; any k in [0.0358, 0.0377] fits all 27; the extra energy term fits at 3.1, 2.5 misses one bite                                                                 |
