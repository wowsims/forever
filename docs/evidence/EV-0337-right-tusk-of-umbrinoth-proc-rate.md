# EV-0337: Proc rate of Right Tusk of Umbrinoth

- Claim: Right Tusk of Umbrinoth (item 280573) procs 1309323 at about 2 per minute against a Demon, priced on the weapon
  base speed of each landed melee hit, and a landing that deals no damage rolls it too.
- Sources: Warcraft Logs (forever.warcraftlogs.com), W6ALyvFPqn8MhTmG fights 93 and 95, one rogue
- Game build: 1.60.1.71619, by the report's region and start time. The report is another player's, so the hotfix it ran
  on is not recorded
- Date: 2026-12-23
- Pull request: not recorded

The game files give the trigger a 100 ms ICD and no rate. The tooltip names Demons, which no field of the trigger does.

The rogue holds a 2.8 s main hand and a 1.8 s off hand, and both fights are Umbrinoth. The gear snapshot at the start of
each fight shows the trinket.

1. Count the rogue's landed white swings, melee abilities and Windfury Totem hits. Add each landing of Rupture and Garrote.
2. Split the white swings by hand on `unmitigatedAmount`, whose two clusters do not overlap.
3. Count every damage event of 1309323 as a proc, a missed one included.
4. The proc is a missile and lands 200 to 475 ms after its hit. Share each proc among the hits of the 900 ms before it,
   weighted by the lags and chances the fit settles on.
5. Take the rate as the procs over the sum of each landing's weapon base speed over 60.

87 procs on 1,146 landings give 1.90 PPM [1.53, 2.35]. As a flat chance they give 7.6% [6.2, 9.3].

| Landing                    | Weapon speed | Landings | Procs in the fit | Chance |
| -------------------------- | -----------: | -------: | ---------------: | -----: |
| White main hand            |        2.8 s |      247 |             16.4 |   6.6% |
| White off hand             |        1.8 s |      382 |             31.4 |   8.2% |
| Hemorrhage                 |        2.8 s |      223 |             14.7 |   6.6% |
| Windfury Totem             |        2.8 s |      120 |             11.9 |   9.9% |
| Shank                      |        1.8 s |       77 |              4.7 |   6.1% |
| Ghostly Strike, Eviscerate |        2.8 s |       28 |              1.3 |   4.5% |
| Rupture, Garrote           |        2.8 s |       69 |              5.7 |   8.2% |

- Fights: fight 93 reads 1.78 PPM (42 procs) and fight 95 2.03 (45 procs).
- Rate or chance: open. The two weapon speeds should differ by half in chance at a per-minute rate, and the fit leans to
  one chance for both by 2.2 in log-likelihood.
- Zero-damage landings: letting Rupture's and Garrote's landings roll raises the log-likelihood by 8.6.
- What rolls nothing: Instant Poison, Flame Lash, Touch of the Grave, Fire Shield and the ticks of Rupture, Garrote and
  Deadly Poison take 0.2 procs between them.
- Damage: the 85 procs that landed read 344 to 439 in `unmitigatedAmount`. That is 1309323's own 343 to 441. The tooltip
  prints 1309321's 368 to 416.
