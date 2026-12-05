# EV-0210: Rip Rank 6 attack power share, druid level 60

- Claim: Rip Rank 6 takes 0.0114 of attack power a tick per combo point up to 4.
- Sources: combat log with StatLedger and ThreatLog, a Tauren feral druid at level 60 in a Stratholme group, 18:46 to
  20:56 CET
- Game build: 1.60.1.71309, after the 2026-12-05 tuning hotfix (live about 05:10 UTC), logged in after it
- Date: 2026-12-05
- Pull request: not recorded

The method is EV-0268 §Method.

- Rip 9896: (19 + 31.9 × combo points + k × attack power × min(combo points, 4)) × NAT × RT × G.

| Reading   | Ticks fitting                        |
| --------- | ------------------------------------ |
| k 0.0114  | 143 of 143, every combo point 2 to 5 |
| Fitting k | [0.01140, 0.01140]                   |
