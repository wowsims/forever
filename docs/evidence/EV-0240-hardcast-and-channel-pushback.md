# EV-0240: How far a hit pushes back a hardcast and cuts a channel short

- Claim: The first hit that pushes a hardcast back delays it 1.0 s, and each later one 0.2 s less (0.8, 0.6, 0.4, then
  0.2 for every hit after), each capped at the cast time already done; a hit the cap shortens still takes its step.
  Each hit that pushes a channel back cuts a quarter of the channel's full duration off its end, with the ticks past
  the new end, and ends it at once when the new end has already passed.
- Sources: combat log, druid, Balance and Restoration, levels 57–60, 13 logs from 2026-11-24 08:58 to 2026-11-30
  16:05 (the logs' local time), the druid's own casts with the hits and periodic damage taken during them
- Game build: 1.60.1.71037, 1.60.1.71091 from the 2026-11-25 08:11 log on, 1.60.1.71139 from the 2026-11-26 08:49 log on;
  no rule moved across the hotfix pushes in the window. Every count below holds on each of the three builds
- Date: 2026-11-24 to 2026-11-30
- Pull request: #1316

A hardcast runs from its cast start to its cast success. Its delay is its length less the length it would have had with
no hit. Here e is how far into the cast the hit came. Two counts ran over the same logs, one from the damage rows and
one from the threat rows. They choose their casts and that length differently. Take the damage count's length from the
nearest cast of the same spell with no hit inside. Take the threat count's baseline as the median length of the same
spell's casts with no hit inside. Take that baseline only from casts with the same spec and haste state within 45
minutes. The states are Nature's Grace, Energized and Might of Stormwind. Casts with no hit inside sit within 0.1 s of
that baseline on 2,776 of 2,781.

Periodic damage and avoided attacks push nothing back. Casts hit only by periodic damage 0 of 48 pushed, only by ticks 0
of 17, only by avoided attacks 0 of 58.

## Hardcasts with one hit

The damage count takes casts with one hit before their expected end that were pushed (delay over 0.12 s). It fits the
delay to min(1.0 s, e) and min(0.5 s, e) within 0.12 s.

| Fits                 | Casts |
| -------------------- | ----: |
| min(1.0 s, e) only   |   177 |
| min(0.5 s, e) only   |     0 |
| both (e up to 0.6 s) |    86 |
| neither              |    36 |

The 36 split as follows:

- 20 have a second hit after the expected end.
- 7 sit at a Nature's Grace or Eclipse aura edge.
- 9 are unexplained (five at 0.12–0.17 s, three at 0.84–0.87 s, one at 0.46 s).

The 177 are Starfire, Wrath, Regrowth, Roots and Healing Touch, in both Balance talent lists and in Restoration. One by
hand: a Wrath on 2026-11-25 20:12:14.635, one melee swing at +1.04 s. It cast 2.481 s against a baseline of 1.471 s,
1.010 s late.

Take the threat count's casts with one direct hit inside the baseline. 93 of 98 fit min(1.0 s, e) and 27 of 98 min(0.5
s, e). By build: 71037 5 of 5, 71091 33 of 36, 71139 55 of 57. By hand:

- Regrowth, hit at +1.618 s, delay 0.99 s.
- Regrowth, hit at +1.427 s, 1.00 s.
- Wrath, hit at +1.365 s, 1.00 s.
- Regrowth, hit at +0.689 s, 0.69 s.

## Hardcasts with several hits

Unprotected Restoration casts with two or more hits. Each model pushes each hit min(step, cast time done), the step
taken by every hit in turn whether the cap holds it or not.

| Count                                                       | 1.0, 0.8, 0.6, 0.4, 0.2, then 0.2 | 1.0 every hit | 0.5 every hit |
| ----------------------------------------------------------- | --------------------------------: | ------------: | ------------: |
| Damage count, the one model nearest (19 casts, 12 ties)     |                                 6 |             0 |             0 |
| Threat count, within 0.12 s (16 casts)                      |                                15 |             8 |            10 |
| Threat count, the 8 casts where the models differ by 0.25 s |                                 7 |             0 |             2 |

Regrowth casts, the first recounted by hand and the other two from the damage count:

| Hits (s after the cast start) | Delay  | The steps                              |
| ----------------------------- | ------ | -------------------------------------- |
| 1.04, 1.80, 3.46              | 2.40 s | 1.0 + 0.8 + 0.6                        |
| 0.85, 1.00, 2.15, 3.46, 3.61  | 2.21 s | 0.85 + 0.15 (capped) + 0.6 + 0.4 + 0.2 |
| 0.35 five times, then 1.06    | 0.55 s | 0.35 + 0 four times (capped) + 0.2     |

Whether a hit that a protection talent turns away takes a step is not measured: every cast with several hits counted
here is unprotected.

## Which hits push

One hit inside the baseline, 0.2 s or more from both ends of the cast:

| Casts                                                             | Pushed                         |
| ----------------------------------------------------------------- | ------------------------------ |
| Unprotected (Restoration and Wild Growth)                         | 38 / 40 = 95.0 % [83.5, 98.6]  |
| Nature's Focus 5/5: Wrath, Roots, Healing Touch and Regrowth      | 63 / 229 = 27.5 % [22.1, 33.6] |
| Starfire after the 2026-11-25 19:26 talent reset (Moon and Stars) | 2 / 78 = 2.6 % [0.7, 8.9]      |
| Under Barkskin                                                    | 0 / 26                         |

The two unprotected hits that did not push are melee swings.

## Channels

Hurricane rank 3 17402, a 10 s channel, from the channel's aura applied to its removal, with the direct hits taken
before its end.

| Hurricane channels with hits, no Barkskin   | Cut to 10 − 2.5 s per hit | Ended on a hit | Ran the full 10 s |
| ------------------------------------------- | ------------------------: | -------------: | ----------------: |
| Restoration, no protection                  |                        10 |              5 |                 0 |
| Balance, Nature's Focus 5/5 names Hurricane |                         4 |              4 |                 1 |

In Restoration, 8 channels with one hit end 7.487–7.509 s after they start and 2 with two hits at 5.0 s. A channel ends
on a hit when the hit falls past the end the cuts before it leave. One hit at +8.89 s ends it at 8.91 s, and hits at
+4.4 s and +5.6 s end it at 5.6 s. By hand: a channel on 2026-11-27 21:26:48.415, one Arcane Explosion hit at +3.36 s,
aura removed at +7.503 s. The ticks were 0.85 s apart until then. The threat count reads the same Restoration
channels: one hit, 7.49–7.51 s on 8 of 10.

Two channels end 2.5 s after they start, where three cuts would end them. No hit is logged before the end (one channel
in each spec). This count does not explain them.
