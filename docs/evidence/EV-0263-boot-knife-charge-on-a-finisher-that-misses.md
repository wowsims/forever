# EV-0263: Boot Knife's charge on a finisher that does not land

- Claim: Boot Knife's buff (1329285) is used by the first finisher cast while it is up, Slice and Dice and a finisher
  that is dodged, missed or parried included, and a finisher that does not land refunds 80% of the cost Boot Knife
  lowered, so a missed Eviscerate nets 5 energy.
- Sources: Warcraft Logs reports of zone 3000 from 2026-12-05, 21 rogues, one in each of 63PQcBzkf8JxWVF9,
  7CkFjGPrWBZQR1Yd, DhJmcNLXY41bWVBR, FJRgy8LW9a6G3m2V, FjWZBVHDbdx1nm6C, GfcawvQd6Z2tpPML, GkqFpyv8Kb2wNa6Z,
  HPz3LqYTRC9mnWJ2, L3wKrmhyfMRXYAzv, LHv68zqG4Jd2bN3R, WPYCtfqK8RzT67hN, XcYZpmR2qTznG4Vt, XnYaV7A6jThxgNQ8,
  ZD96jCHxM4JzbdXN, f2DA1MZK7Gb3JgRr, gbAtw29kvHFLpJ7R, gcJKB9y3CvaQ4Ntw, rM4YFjTp2wAkH1yb, vDmzQNBcMnpRGCtw,
  vbLDFya3r2BCpTwx, wfm8QXdgk24JMxCz
- Game build: 1.60.1.71309. Its values went live about 05:08 to 05:10 UTC on 2026-12-05; the logs first show the
  buff's 10 s duration at 05:08:03 UTC
- Date: 2026-12-05
- Pull request: not recorded

## Method

Each removal of the buff is matched to the rogue's finisher cast nearest it, within 110 ms, or else to its expiry 10 s
after the last application. All but one matched removal comes within 80 ms of its cast, the cast first.

| The buff came off by           | Removals |
| ------------------------------ | -------: |
| A finisher that landed         |      846 |
| Slice and Dice                 |      105 |
| A finisher that did not land   |       78 |
| A finisher on an immune target |        8 |
| Death Mark                     |      139 |
| Expiry                         |       90 |
| Other                          |        4 |

The 78 that did not land, from 17 rogues, hold 37 dodges, 20 misses and 12 parries. No finisher cast while the
buff was up left it on the rogue.

The energy a finisher nets is the rogue's energy at the cast plus the energy gains logged on it, less the energy at the
rogue's next own cast 0.2 to 0.8 s later; a 2 s energy tick between the two casts shows as 20 more. No refund event of
its own is logged. The most common net:

| Eviscerate                  | Casts | Net energy, most common |
| --------------------------- | ----: | ----------------------- |
| Did not land, Boot Knife    |    19 | 5 (16 casts)            |
| Did not land, no Boot Knife |    16 | 7 and 4 (7 casts each)  |
| Landed, Boot Knife          |   207 | 25 (144)                |
| Landed, no Boot Knife       |   403 | 35 (127)                |

Eviscerate costs 35 and 25 with Boot Knife, so the 5 is 25 less 80% of 25. A Rupture that did not land with Boot Knife
nets 3 in 5 of 14 casts, 15 less 80% of 15.
