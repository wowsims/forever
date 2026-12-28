# EV-0263: Boot Knife's charge on a finisher that does not land

- Claim: the first finisher cast while Boot Knife's buff (1329285) is up uses it, Slice and Dice and a dodged, missed
  or parried finisher included; a finisher that does not land refunds 80% of its cost as Boot Knife lowered it, so a
  missed Eviscerate nets 5 energy.
- Sources: Warcraft Logs reports of zone 3000 on 2026-12-05, every fight of 21 rogues, one in each of
  63PQcBzkf8JxWVF9, 7CkFjGPrWBZQR1Yd, DhJmcNLXY41bWVBR, FJRgy8LW9a6G3m2V, FjWZBVHDbdx1nm6C, GfcawvQd6Z2tpPML,
  GkqFpyv8Kb2wNa6Z, HPz3LqYTRC9mnWJ2, L3wKrmhyfMRXYAzv, LHv68zqG4Jd2bN3R, WPYCtfqK8RzT67hN, XcYZpmR2qTznG4Vt,
  XnYaV7A6jThxgNQ8, ZD96jCHxM4JzbdXN, f2DA1MZK7Gb3JgRr, gbAtw29kvHFLpJ7R, gcJKB9y3CvaQ4Ntw, rM4YFjTp2wAkH1yb,
  vDmzQNBcMnpRGCtw, vbLDFya3r2BCpTwx, wfm8QXdgk24JMxCz
- Game build: 1.60.1.71309. Its values went live about 05:08 to 05:10 UTC on 2026-12-05; the logs first show Boot
  Knife's buff at 05:08:03 UTC; the hotfix push each player ran is not recorded
- Date: 2026-12-05
- Pull request: #1416

## Method

Match each removal of the buff to the rogue's finisher cast nearest it, within 110 ms. If no finisher cast is that
close, match the removal to the buff's expiry, 10 s after the last application. All but three matched removals come 0 to
2 ms after their cast. The other three come 10, 11 and 80 ms before it.

| Removed by                     | Removals |
| ------------------------------ | -------: |
| A finisher that landed         |      846 |
| Slice and Dice                 |      105 |
| A finisher that did not land   |       78 |
| A finisher on an immune target |        8 |
| Death Mark                     |      139 |
| Expiry                         |       90 |
| Other                          |        4 |

The 78 that did not land, from 17 rogues, hold 46 dodges, 20 misses and 12 parries. No finisher cast while the buff
was up left it on the rogue.

Count the energy a finisher nets as the rogue's energy at the cast plus the energy gains logged on it. Subtract the
energy at the rogue's next own cast, 0.2 to 0.8 s later. An energy tick between the two casts lowers the net by 20. The
game logs no refund event.

| Eviscerate                  | Casts | Net energy, most common |
| --------------------------- | ----: | ----------------------- |
| Did not land, Boot Knife    |    19 | 5 (16 casts)            |
| Did not land, no Boot Knife |    16 | 7 and 4 (7 casts each)  |
| Landed, Boot Knife          |   207 | 25 (144)                |
| Landed, no Boot Knife       |   403 | 35 (127)                |

Eviscerate costs 35, or 25 with Boot Knife, so the 5 is 25 less 80% of 25. A Rupture that did not land with Boot Knife
nets 3 in 5 of 14 casts, 15 less 80% of 15.
