# EV-0038: Swipe's attack power share, Rake's hit and armor, and Rend and Tear, from tester reports on the feral druid pull request

- Claim: Swipe takes 3% of attack power on each hit, Rake's initial hit is not reduced by armor, and Rend and Tear raises melee special attacks and bleed ticks against a bleeding target but not white swings.
- Sources: tester reports and tables quoted on the pull request; its body holds a short overrides table only. Two testers' Rake and Swipe attack power scaling tests
- Game build: not recorded
- Date: 2026-10-01
- Pull request: #149
- Later count: Swipe Rank 5, §Count of the 2026-12-05 logs

A tester's table showed Rake and Rip ticks, the Rake hit and Claw rising by the talent's percent with a bleed on the target, and the Rake hit staying put without one. A tester's report stated that Rake's initial hit is not reduced by armor, although only the periodic effect states the bleed mechanic. No counts are recorded in the body.

## Count of the 2026-12-05 logs

- Sources: combat log with StatLedger and ThreatLog, a Tauren feral druid at level 60 in a Stratholme group, 18:46 to
  20:56 CET
- Game build: 1.60.1.71309, after the 2026-12-05 tuning hotfix (live about 05:10 UTC), logged in after it
- Date: 2026-12-05
- Pull request: not recorded

The method is EV-0268 §Method.

| Spell               | Value                          | Fit             |
| ------------------- | ------------------------------ | --------------- |
| Swipe Rank 5 (9908) | 3% of attack power on each hit | 453 of 453 hits |
