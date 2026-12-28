# EV-0254: Last Stand's raise and a druid's health percentage across forms

- Claim: Last Stand (12976 from 12975) raises maximum health by 30% of the maximum at the cast, and a Tauren's
  Endurance scales that raise like any flat health, so a Tauren gains 31.5%; current health rises by the whole raise.
  A druid's change into or out of Bear Form keeps the current health percentage.
- Sources: casts with health and armor of 11 warriors and 21 druids in 30 Warcraft Logs reports of the local corpus,
  2026-11-29 03:07 to 2026-12-02 10:30 UTC
- Game build: 1.60.1.71139 by report date; the hotfix each player ran is not recorded
- Date: 2026-11-29 to 2026-12-02
- Pull request: #1377

## Method

Each cast the player makes carries their current and maximum health and their armor. Read a buff change off the last
cast before it and the first cast after it. Take casts at most 8 s on either side. Leave out a pair whose maximum did
not move between its casts, since the logged maximum can trail the change. Take race from War Stomp casts (Tauren). Take
the druids' talents and levels from their combatantinfo.

## Last Stand

The raise is the change in maximum health over the lower of the two maximums, on application and on fade.

| Warriors    | Count | Changes | Within 0.001 of the expected share |
| ----------- | ----: | ------: | ---------------------------------: |
| Tauren      |     5 |      51 |                        48 at 0.315 |
| Other races |     6 |      48 |                        47 at 0.300 |

The four changes off the share fall in windows where another maximum-health change landed between the two casts.

Current health, on pairs at most 1.5 s apart on Tauren:

- It matches the reading before plus the whole change to the point (within 12 health) in 4 of 32 pairs.
- It matches the reading before plus 30% of the lower maximum in none.
- The rest of the pairs have damage or heals between the casts.

On other races the whole change and 30% are the same number. Pairs match it within 0 to 12 health on both application
and fade.

## Health percentage across Bear Form

Count pairs at most 2 s apart with health below the maximum on both sides. They are 30 shifts over 9 druids. 15 of them
are all the Bear Form shifts of two druids at levels 22 and 35. In them, the reading after the shift is the health
percentage before it times the new maximum, within 10 health. Current health plus or minus the form's health matches 1
within 10, and that one matches the kept percentage too. The 11 Dire Bear Form shifts and the remaining 4 Bear Form
shifts have damage or heals between the two casts.
