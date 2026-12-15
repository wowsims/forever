# EV-0304: Enrage on crits taken, and which Enrage refreshes which

- Claim: a crit taken always gives Enrage (12880), and the crit Enrage adds 0% physical damage. Any later Enrage proc,
  from a crit or a normal hit, refreshes the one 12880 aura whichever Enrage was up. A normal hit refreshes it at its
  usual rate while a crit Enrage has 3 s or more left. Each Enrage gain refreshes Gore Drinker (1323969).
- Sources: Warcraft Logs (forever.warcraftlogs.com), the US raid reports H9JBR3NtAchTDjKf, 1LxqtCGTgHyMvn2A,
  RWGvH4YFPqrD81Am, wvdRhXYBFknzNpQm, KBAhN1Yt86CwQFpx and cpmXG9z3VdxLjJPT, all fights, 9 warriors with Enrage; the 0%
  was checked in game by the owner
- Game build: 1.60.1.71427 with hotfix push 115073, which reached US realms one by one on 2026-12-15: Mana Tide
  (1325257) first logs its new 363 tick at 16:11 UTC, while another US report still logs 290 at 16:49 UTC, and EU, KR
  and TW still logged 290 at 17:45 UTC. Each report counts as patched by its crits taken, which give Enrage on 45 of 47
  crits here and on 6 of 25 in two EU reports of the same day. KBAhN1Yt86CwQFpx has no crit taken, so it adds only to
  the normal-hit rows
- Date: 2026-12-15
- Pull request: #1613

## Method

Take every hit a warrior takes that lands, deals damage, is not a tick and has no other hit on the same warrior within
50 ms, as EV-0123 does. Leave out Consecration (1280349), which logs no tick flag and never procs Enrage. Count a gain
when a 12880 `applybuff` or `refreshbuff` follows the hit within 60 ms; the aura logs 8 to 25 ms after its hit. Sort
each hit by what it is and by the Enrage up before it, with that Enrage's source and time left.

| Hit taken | Enrage up before it                 | Hits  | Gains | Rate |
| --------- | ----------------------------------- | ----- | ----- | ---- |
| Crit      | None                                | 13    | 12    | 92%  |
| Crit      | From a crit                         | 13    | 12    | 92%  |
| Crit      | From a normal hit                   | 21    | 21    | 100% |
| Normal    | None                                | 1,109 | 268   | 24%  |
| Normal    | From a crit, 3 s or more left       | 110   | 25    | 23%  |
| Normal    | From a crit, under 3 s left         | 6     | 1     | 17%  |
| Normal    | From a normal hit                   | 1,620 | 455   | 28%  |

The two crits with no gain are a crit on Irruki Skyseer with Enrage down (wvdRhXYBFknzNpQm fight 27, 00:01:17.103) and
an Auto Shot crit on Myer Cleaves with a crit Enrage up (RWGvH4YFPqrD81Am fight 30). A proc while Enrage is up does not
always log a refresh (EV-0123).

Both Enrages log as the one aura 12880, and an aura event carries no amount. Whether a normal proc that refreshes a crit
Enrage also brings back the talent's percent is not in these counts.

## Gore Drinker

Frak Frak (H9JBR3NtAchTDjKf, actor 45) is the one warrior with Gore Drinker. Each of his 8 Enrage gains, 6 applies and 2
refreshes, is followed 95 to 118 ms later by a Gore Drinker activation. Each of his 133 activations follows a trigger
the tooltip names: Bloodthirst 81, Reckless Swings 26, Bloodrage 10, Enrage 8, Berserker Rage 5, Death Wish 3.
