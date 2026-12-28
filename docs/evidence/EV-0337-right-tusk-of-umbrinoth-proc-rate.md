# EV-0337: Proc rate of Right Tusk of Umbrinoth

- Claim: Right Tusk of Umbrinoth (item 280573) procs 1309323 at about 1.75 per minute against a Demon, read as procs
  per minute on the weapon base speed of each landed melee hit, though the logs do not yet tell it from a flat chance
  per hit. A landing that deals no damage rolls it too.
- Sources: Warcraft Logs (forever.warcraftlogs.com), W6ALyvFPqn8MhTmG fights 93 and 95, one rogue
- Game build: 1.60.1.71619, by the report's region and start time. The report is another player's, so the hotfix it ran
  on is not recorded
- Date: 2026-12-23
- Pull request: #1810

The game files give the trigger a 100 ms ICD and no rate. The tooltip names Demons, which no field of the trigger does.

The rogue holds a 2.8 s main hand and a 1.8 s off hand, and both fights are Umbrinoth. The gear snapshot at the start of
each fight shows the trinket.

1. Count the rogue's landed white swings, melee abilities and Windfury Totem hits. Add each landing of
   Rupture, Garrote and Death Mark, which deal no damage.
2. Split the white swings by hand on `unmitigatedAmount`, whose two clusters do not overlap.
3. Count every damage event of 1309323 as a proc, a missed one included.
4. The proc is a missile: a landed one with a single candidate hit lands 267 to 468 ms after it. Share each proc among
   the hits of the 900 ms before it, weighted by the lags and chances the fit settles on.
5. Take the rate as the procs over the sum of each landing's weapon base speed over 60.

87 procs on 1,221 landings give 1.76 PPM [1.42, 2.18]. As a flat chance they give 7.1% [5.8, 8.7].

| Landing                    | Weapon speed | Landings | Procs in the fit | Chance |
| -------------------------- | -----------: | -------: | ---------------: | -----: |
| White main hand            |        2.8 s |      247 |             15.7 |   6.4% |
| White off hand             |        1.8 s |      382 |             28.6 |   7.5% |
| Hemorrhage                 |        2.8 s |      223 |             15.2 |   6.8% |
| Windfury Totem             |        2.8 s |      120 |             10.2 |   8.5% |
| Shank                      |        1.8 s |       77 |              4.8 |   6.3% |
| Ghostly Strike, Eviscerate |        2.8 s |       28 |              1.3 |   4.5% |
| Rupture, Garrote           |        2.8 s |       69 |              5.8 |   8.4% |
| Death Mark                 |        2.8 s |       75 |              5.5 |   7.4% |

- Fights: fight 93 reads 1.65 PPM (42 procs) and fight 95 1.88 (45 procs).
- Rate or chance: open. At a per-minute rate a main-hand hit would have 1.56 times an off-hand hit's chance. The fit
  leans to one chance for both by 1.8 in log-likelihood.
- Zero-damage landings: letting Rupture's and Garrote's landings roll raises the log-likelihood by 9.0, and Death
  Mark's by 12.2. One proc has only a Death Mark in the 900 ms before it.
- What rolls nothing: Instant Poison, Flame Lash, Touch of the Grave, Fire Shield and the ticks of Rupture, Garrote and
  Deadly Poison take 0.2 procs between them.
- Damage: the 85 procs that landed read 344 to 439 in `unmitigatedAmount`. That is 1309323's own 343 to 441. The tooltip
  prints 1309321's 368 to 416.
