# EV-0098: Arcane Concentration's chance is split across an Arcane Missiles channel

- Claim: Arcane Concentration's chance is split evenly across the six rolls of an Arcane Missiles channel, the channel start and each of its five missiles, so each roll takes a sixth of it.
- Sources: the November 9 hotfix, which #930 ports; one level 60 mage with Arcane Concentration 5/5 and Missile
  Barrage 2/2 in 14 Forever dungeon reports on Warcraft Logs, every fight: pHk82gG4w3bdjDPK, DvcbqmCVjzP316nr,
  B3hrzYgaLmNfKbVF, 94jKTq6daxwFZNXM, ACGhBVJjqMYgkDWd, k6jaFAdf9cYV4yt1, 9JmP1MCQgK6jYfFV, 8gz2T4QJYVZdrnA9,
  Rt8YZNVpy9jfAhFL, xkXHBL1ZQM8hadWP, VH1rv9W4kCYAgJ26, h2Kt863LkMATYJCR, hDQYyPqvBM2z6jgk, XvhL3W8mbaAKxGRT
- Game build: 1.60.1.71037 to 1.60.1.71139 by report start (71091 from 2026-11-24 15:21 UTC in the US and
  2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC): 71037 for the first 4 reports, 71091 (US) or
  71037 (EU) for ACGhBVJjqMYgkDWd, 71091 for k6jaFAdf9cYV4yt1, 71139 for the last 8. The reports run from 2026-11-22
  22:23 to 2026-12-01 03:40 UTC, between hotfix push 114332 (on the sim's database by 2026-11-22 19:42 UTC) and push
  114497 (by 2026-12-01 10:59 UTC); which push each session ran and whether the player relogged is not recorded
- Date: 2026-11-22 to 2026-12-01
- Pull request: #930 (the hotfix port), #1331 (the count)

The game files row still states the full chance, and before the hotfix each of the six rolls took the full 10%. At rank
5 a roll takes about 1.67%, and a channel that runs all six rolls gains Clearcasting with about 9.6%.

An Arcane Missiles channel logs nothing at its start; each missile logs a cast and, about 0.2 to 1 s later, its damage.
A channel is a run of missile casts no more than 1.1 s apart, and starts one tick (0.5 s under Missile Barrage, 1 s
otherwise) before its first missile. A gain is an apply or refresh of Clearcasting. Only rolls with the talent's 1 s
cooldown ready count (no gain in the second before). A channel counts when no other own cast or damage falls from
100 ms before its start to 60 ms after its last landing, and a missile landing when none falls within 80 ms of it, so
no other spell can have rolled the gain. No two gains in these reports come less than 1 s apart (2,525 gaps). A
channel's expected gains take one roll at its start and one for each missile it fired, since clipped channels fire
fewer than five.

| Count                                              | Counted | Rolls | Gains | Rate  | 95% interval   | Gains at a sixth of 10% |
| -------------------------------------------------- | ------: | ----: | ----: | ----- | -------------- | ----------------------: |
| Missile Barrage channels (0.5 s ticks)             |     345 | 1,910 |    34 | 9.9%  | 7.1% to 13.5%  |                    31.8 |
| Channels without Missile Barrage (1 s ticks)       |      50 |   225 |     5 | 10.0% | 4.3% to 21.4%  |                     3.8 |
| Missile landings, gain 0 to 30 ms after the damage |   5,769 | 5,769 |   107 | 1.85% | 1.54% to 2.24% |                    96.2 |

Of the 34 gains in Missile Barrage channels, 7 come at the channel start, before the first missile, and 27 within 40 ms
of a missile's landing, so the start rolls as well as the missiles. Six full rolls would give about 47% a channel. The
counts cannot tell a sixth of the chance from a fifth (2.0% a missile).
