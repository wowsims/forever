# EV-0271: Proc rate of Treant's Bane

- Claim: Treant's Bane procs Treant Slayer at 1.8 PPM, priced on the weapon base speed of each hit that rolls it; the
  rate is observed. Each proc deals 138 to 212 Fire damage, as the spell row states.
- Sources: a combat log of a level 60 Enhancement shaman, 2026-12-06 10:17 to 11:49 local time, open world (Felwood and
  Azshara satyrs, levels 52 and 53); Warcraft Logs (forever.warcraftlogs.com, zone 3000) reports FdHnTy2wKqVbtvcj
  1, 3-13, 2jpX4hVYnLaWAtmg 1 and Zh3KtrwkmLdcFG4a 2
- Game build: the combat log 1.60.1.71309, after the 2026-12-04 class tuning, relogged; the reports by date, 1.60.1.70959
  (FdHnTy2wKqVbtvcj, 2026-11-20 00:51 UTC), 1.60.1.71139 (Zh3KtrwkmLdcFG4a, 2026-12-02 20:31 UTC) and 1.60.1.71309
  (2jpX4hVYnLaWAtmg, 2026-12-05 20:19 UTC); the hotfix each report's player ran is not recorded
- Date: 2026-11-20 to 2026-12-06
- Pull request: #1436

## Method

The game files give the item a chance-on-hit effect with no proc row, so the rate comes from logs alone. A rolling hit is
a landed white swing, Stormstrike, Windfury Weapon strike or Windfury Totem strike, each priced at the two-hander's 2.7 s.
Every proc logs 0 to 2 ms after its hit, so the proc is direct.

The combat log is counted by hand: 136 procs on 1,784 rolling hits (920 white swings, 290 Stormstrikes, 450 Windfury
Weapon strikes, 124 Windfury Totem strikes). Its longest stretch with no proc is 89 hits, about 7 expected procs, a
stretch chance leaves in a count this size, so no stretch is dropped.

The reports are counted by `forever-sweep-auto/analyze.py` version 21 on every wearer stream on disk for the item. It
leaves paladins out (owner decision, PR #1302), drops one hunter's swapped stretch (9.3 active minutes, 109 hits), and
finds too few lone units for a one-hand white or specials rate. Report dMgz4L3C6YKJqZGQ, a shaman with no gear snapshot
in the report, is left out, and two other reports with the proc are private.

The rate pools both counts, 206 procs on 2,551 rolling hits, rounded to the nearest 0.05. With 4 wearers the interval
is a Poisson interval on the procs. It is observed: no lone-unit rate checks it.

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

The four paladin runs (reports 9ACZjfxaJ6FzRXm2, 6ACxwfnRvMY78FKB, 4nQ72N6B8tMPKFzf from fight 14, JpVM1h4jTWdmYNbB),
counted by hand on white swings, Holy Strike, Seals of Command and Windfury Totem strikes, read 2.65 to 3.75 PPM; what
rolls on a paladin is not settled, so they set nothing.

## Damage

The spell row deals 175 Fire damage with a variance of 0.42, 138 to 212. In the combat log the 110 procs that did not
crit deal 138 to 211, mean 174.1, none resisted; 26 crit for one and a half times. The tooltip's three times as much
damage against Plants is not measured: no proc in either count lands on a Plant.
