# EV-0271: Proc rate of Treant's Bane

- Claim: Treant's Bane procs Treant Slayer at 1.8 PPM, priced on the weapon base speed of each hit that rolls it; the
  rate is observed.
- Sources: a combat log of a level 60 Enhancement shaman, 2026-12-06 10:17 to 11:49 local time, open world (Felwood and
  Azshara satyrs, levels 52 and 53); Warcraft Logs (forever.warcraftlogs.com, zone 3000) reports FdHnTy2wKqVbtvcj
  1, 3-13, 2jpX4hVYnLaWAtmg 1 and Zh3KtrwkmLdcFG4a 2
- Game build: the combat log 1.60.1.71309, after the 2026-12-04 class tuning, relogged; the reports by date, 1.60.1.70959
  (FdHnTy2wKqVbtvcj, 2026-11-20 00:51 UTC), 1.60.1.71139 (Zh3KtrwkmLdcFG4a, 2026-12-02 20:31 UTC) and 1.60.1.71309
  (2jpX4hVYnLaWAtmg, 2026-12-05 20:19 UTC); the hotfix each report's player ran is not recorded
- Date: 2026-11-20 to 2026-12-06
- Pull request: #1436

## Method

The game files give the item a chance-on-hit effect with no proc row, so the rate comes from logs alone. A rolling hit
is a landed white swing, Stormstrike, Windfury Weapon strike or Windfury Totem strike, each priced at the two-hander's
2.7 s. Every proc logs 0 to 2 ms after its hit, so the proc is direct.

The combat log is counted by hand. Its rolling hits are 920 white swings, 290 Stormstrikes, 450 Windfury Weapon strikes
and 124 Windfury Totem strikes. Its longest stretch with no proc is 89 hits, about 7 expected procs.
Chance leaves such a stretch in a count this size. So no stretch is dropped.

The reports are counted by `forever-sweep-auto/analyze.py` version 21 on every wearer stream on disk for the item. It
leaves paladins out (owner decision, PR #1302). It drops one hunter's swapped stretch (9.3 active minutes, 109 hits). It
finds too few lone units for a one-hand white or specials rate. Report dMgz4L3C6YKJqZGQ 2, a shaman with no gear
snapshot in the report, is left out.

The rate pools both counts, rounded to the nearest 0.05. With 4 wearers the interval is a Poisson interval on the
procs. It is observed: no lone-unit rate checks it.

## Rate

| Count      | Wearers | Procs |  Hits | PPM [95%]         |
| ---------- | ------: | ----: | ----: | ----------------- |
| Combat log |       1 |   136 | 1,784 | 1.69 [1.42, 2.00] |
| Reports    |       3 |    70 |   767 | 2.03 [1.58, 2.56] |
| Both       |       4 |   206 | 2,551 | 1.80 [1.56, 2.06] |

| Class  | Wearers | Procs |  Hits |  PPM |
| ------ | ------: | ----: | ----: | ---: |
| Shaman |       2 |   189 | 2,366 | 1.78 |
| Hunter |       2 |    17 |   185 | 2.04 |

## Paladin check

Two paladins in four runs, reports 9ACZjfxaJ6FzRXm2 1-3, 6ACxwfnRvMY78FKB 2-3, 4nQ72N6B8tMPKFzf 14-19 and
JpVM1h4jTWdmYNbB 2-5, the last three one paladin's. A paladin's Treant Slayer logs with the seal hits that follow a
swing by 25 to 50 ms, so a unit here is a landed white swing or Holy Strike and the wearer's seal hits up to 90 ms after
it, holding a proc from 5 ms before it to 90 ms after it, with no other unit and no other hit of the wearer within
400 ms (`pala2.py` in `forever-treantsbane-1206`). Rolls per unit are fitted against the chance of the units with no
seal hit.

| Unit                          | Procs / units | Chance | Reads                     |
| ----------------------------- | ------------: | -----: | ------------------------- |
| White swing or Holy Strike    |      34 / 320 |  10.6% | 2.36 PPM [1.64, 3.30]     |
| White + Seal of Righteousness |      34 / 217 |  15.7% | 1.5 rolls                 |
| White + Seals of Command      |        7 / 30 |  23.3% | 2.4 rolls, first paladin  |
| White + Seals of Command      |       22 / 37 |  59.5% | 8.0 rolls, second paladin |

The units with no seal hit agree with the rate. The extra comes from units with a seal hit:

- A Seal of Righteousness hit reads about half a roll more.
- The Seals of Command strike reads the two rolls EV-0155 finds on one paladin and far more on the other, on 37 units.

Neither is settled, so the paladins set nothing.
