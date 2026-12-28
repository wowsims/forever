# EV-0304: Enrage on crits taken, and which Enrage refreshes which

- Claim: a crit taken gives Enrage (12880) whichever Enrage is up, unless the warrior dealt it (EV-0345), a normal
  hit's Enrage proc refreshes neither the aura nor Gore Drinker (1323969) while a crit Enrage has 3 s or more left and
  replaces it with a full duration under 3 s, and every other Enrage proc refreshes the one aura and Gore Drinker.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the US raid reports H9JBR3NtAchTDjKf, 1LxqtCGTgHyMvn2A,
  RWGvH4YFPqrD81Am, wvdRhXYBFknzNpQm, KBAhN1Yt86CwQFpx and cpmXG9z3VdxLjJPT, all fights, 9 warriors with Enrage
- Game build: 1.60.1.71427 with hotfix push 115073, which reached US realms one by one on 2026-12-15: Mana Tide
  (1325257) first logs its new 363 tick at 16:11 UTC, while another US report still logs 290 at 16:49 UTC, and EU, KR
  and TW still logged 290 at 17:45 UTC
- Date: 2026-12-15
- Pull request: #1613
- Later count: a normal hit taken during a crit Enrage, §Count of the 2026-12-16 test

## Method

Each report counts as patched by its crits taken, which give Enrage on 45 of 47 crits here and on 6 of 25 in two EU
reports of the same day. KBAhN1Yt86CwQFpx has no crit taken, so it adds only to the normal-hit rows.

Take every hit a warrior takes that lands, deals damage, is not a tick and has no other hit on the same warrior within
50 ms, as EV-0123 does. Leave out Consecration (1280349), whose ticks log no tick flag. Count a gain
when a 12880 `applybuff` or `refreshbuff` follows the hit within 60 ms; the aura logs 8 to 25 ms after its hit. Sort
each hit by what it is and by the Enrage up before it.

| Hit taken | Enrage up before it | Hits  | Gains | Rate |
| --------- | ------------------- | ----- | ----- | ---- |
| Crit      | None                | 13    | 12    | 92%  |
| Crit      | From a crit         | 13    | 12    | 92%  |
| Crit      | From a normal hit   | 21    | 21    | 100% |
| Normal    | None                | 1,109 | 268   | 24%  |
| Normal    | From a normal hit   | 1,620 | 455   | 28%  |

- A normal hit during a crit Enrage:
    - Count: §Count of the 2026-12-16 test

The two crits with no gain are a crit on Irruki Skyseer with Enrage down (wvdRhXYBFknzNpQm fight 27, 00:01:17.103) and
an Auto Shot crit on Myer Cleaves with a crit Enrage up (RWGvH4YFPqrD81Am fight 30). A proc while Enrage is up does not
always log a refresh (EV-0123).

Both Enrages log as the one aura 12880, and an aura event carries no amount.

## Gore Drinker

Frak Frak (H9JBR3NtAchTDjKf, actor 45) is the one warrior with Gore Drinker. Each of his 8 Enrage gains, 6 applies and 2
refreshes, is followed 95 to 118 ms later by a Gore Drinker activation. Each of his 133 activations follows a trigger
the tooltip names: Bloodthirst 81, Reckless Swings 26, Bloodrage 10, Enrage 8, Berserker Rage 5, Death Wish 3.

## Count of the 2026-12-16 test

- Sources: the combat log WoWCombatLog-121726_022847 of a level 60 warrior with Enrage 5/5, Gore Drinker and two
  one-hand weapons, who takes melee swings from one or two creatures at a time for 144 s
- Game build: 1.60.1.71427, after the 2026-12-16 hotfix, relogged, hotfix time not recorded
- Date: 2026-12-16 UTC, 2026-12-17 02:28 in the log's name, the logger's local time, time zone not recorded
- Pull request: #1649

Run the §Method count on the warrior's hits taken, all of them melee swings, with the gain window at 150 ms. This log
writes 17 of the 19 gains within 4 ms of their hit and the other two 98 and 106 ms after it. An Enrage counts as from a
crit when a crit taken is in its gain's window. The first four rows are this log's own rates, the baseline for the
bullets below.

| Hit taken | Enrage up before it           | Hits | Gains | Rate |
| --------- | ----------------------------- | ---- | ----- | ---- |
| Crit      | From a normal hit             | 4    | 4     | 100% |
| Crit      | From a crit                   | 4    | 4     | 100% |
| Normal    | None                          | 14   | 3     | 21%  |
| Normal    | From a normal hit             | 31   | 7     | 23%  |
| Normal    | From a crit, 3 s or more left | 29   | 0     | 0%   |
| Normal    | From a crit, under 3 s left   | 4    | 1     | 25%  |

For the percent, take the warrior's own white swings that neither crit nor glance and divide each one's base damage by
the attack power its line logs. The two hands' ratios do not overlap, so a ratio above 0.13 is the main hand's. Group
the swings by the Enrage up at the swing.

| Hand | No Enrage  | Normal Enrage | Crit Enrage |
| ---- | ---------- | ------------- | ----------- |
| Main | 0.1862 (7) | 0.1989 (15)   | 0.2293 (18) |
| Off  | 0.0725 (9) | 0.0836 (15)   | 0.0930 (27) |

- A normal hit on a crit Enrage with 3 s or more left: none of 29 gains Enrage, where the warrior's rate on the other
  normal hits gives 6 or 7. The nearest such hit to the limit has 3.84 s left.
- A normal hit on a crit Enrage with under 3 s left: the one gain is a hit with 2.17 s left. The crit taken 1.96 s
  after that gain lands on an Enrage with 10.04 s left, so the gain set a full duration. The log brackets the limit
  between 2.17 s and 3.84 s. The 3 s is the hotfix notes' number.
- The percent after a replacement: not measured. The warrior lands no white swing between the one replacement and the
  next crit taken.
- Gore Drinker: a gain follows each of the 19 Enrage gains within 200 ms. Each of the other Gore Drinker gains during a
  crit Enrage follows a Bloodthirst cast by 97 to 158 ms. So none of the 29 normal hits with 3 s or more left refreshes
  it.
- The percent: a crit Enrage's swings read 1.15 times a normal Enrage's on the main hand and 1.11 times on the off
  hand, where the game files' 25% and 10% give 1.136. Against the swings with no Enrage the normal Enrage reads 1.07
  and 1.15 and the crit Enrage 1.23 and 1.28. The samples are too small to measure either percent.
