# EV-0098: Arcane Concentration's chance is split across an Arcane Missiles channel

- Claim: Arcane Concentration's chance is split evenly across the six rolls of an Arcane Missiles channel, the channel start and each of its five missiles, so each roll takes a sixth of it.
- Sources: the November 9 hotfix, which #930 ports; one level 60 mage with Arcane Concentration 5/5 and Missile
  Barrage 2/2 in 14 Forever dungeon reports on Warcraft Logs, every fight but those that log Arcane Concentration 2/5
  or cast Ice Barrier, which only that build takes (8gz2T4QJYVZdrnA9 fight 20, B3hrzYgaLmNfKbVF fights 1, 4, 6 and 8,
  XvhL3W8mbaAKxGRT fight 1, hDQYyPqvBM2z6jgk fight 1, xkXHBL1ZQM8hadWP fight 18): pHk82gG4w3bdjDPK, DvcbqmCVjzP316nr,
  B3hrzYgaLmNfKbVF, 94jKTq6daxwFZNXM, ACGhBVJjqMYgkDWd, k6jaFAdf9cYV4yt1, 9JmP1MCQgK6jYfFV, 8gz2T4QJYVZdrnA9,
  Rt8YZNVpy9jfAhFL, xkXHBL1ZQM8hadWP, VH1rv9W4kCYAgJ26, h2Kt863LkMATYJCR, hDQYyPqvBM2z6jgk, XvhL3W8mbaAKxGRT
- Game build: by report start, 1.60.1.71037 for the first 4 reports, 71037 or 71091 for ACGhBVJjqMYgkDWd and
  k6jaFAdf9cYV4yt1 (the region is not recorded) and 71139 for the last 8 (71091 from 2026-11-24 15:21 UTC in the US
  and 2026-11-25 02:19 UTC in the EU, 71139 from 2026-11-25 19:14 UTC); hotfix push 114332 or later, which the sim's
  database held from 2026-11-22 19:42 UTC, before the first report; which push each session ran and whether the
  player relogged is not recorded
- Date: 2026-11-22 to 2026-12-01
- Pull request: #930 (the hotfix port), #1331 (the count)

The game files row still states the full chance. At rank 5 a roll takes about 1.67%, and a channel that runs all six
rolls gains Clearcasting with about 9.6%.

Each missile logs a cast and, 0.1 to 1.5 s later, its landing. The channel logs no cast of its own. Under Missile
Barrage, the buff's removal marks the channel's start. Count a run of missile casts no more than 1.1 s apart as one
channel. Take a channel whose missiles come under 0.75 s apart on average as Missile Barrage's. It starts 0.5 s before
its first missile. Take any other channel as starting 1 s before its first missile. Leave out channels of one missile,
whose tick cannot be read. A gain is an apply or refresh of Clearcasting. Count a channel or landing only when no gain
falls in the second before it. Then the talent's 1 s cooldown is ready. No two gains in these fights come under 1 s
apart (2,447 gaps). Count a channel only when no other own cast or damage falls in its window. The window runs from 100
ms before its start to 60 ms after its last landing. Count a landing only when no own cast or damage falls within 80 ms
of it, except another missile's cast. So no other spell can have rolled the gain. A channel rolls once at its start and
once for each missile it fires, since a clipped channel fires fewer than five. At a sixth of 10% a channel of `n` rolls
gains with `1 - (59/60)^n`.

| Count                                              | Counted | Rolls | With a gain | Rate  | 95% interval   | Expected at a sixth of 10% |
| -------------------------------------------------- | ------: | ----: | ----------: | ----- | -------------- | -------------------------: |
| Missile Barrage channels (0.5 s ticks)             |     336 | 1,860 |          33 | 9.8%  | 7.1% to 13.5%  |                       29.8 |
| Channels without Missile Barrage (1 s ticks)       |      47 |   214 |           5 | 10.6% | 4.6% to 22.6%  |                        3.5 |
| Missile landings, gain 0 to 30 ms after the damage |   5,642 | 5,642 |         106 | 1.88% | 1.56% to 2.27% |                       94.0 |

Of the 33 Missile Barrage channels with a gain, 7 gain at the channel start. They gain 11 to 17 ms after Missile
Barrage's removal and about 0.5 s before the first missile, where a sixth expects 5.6. The other 26 gain within 40 ms of
a missile's landing. The start rolls as well as the missiles. Six rolls at the full 10% would give about 47% a channel.
The landing rate holds both a sixth of the chance (1.67%) and a fifth (2.0%). The sixth rests on the hotfix note.
