# EV-0305: Spearing Strike grants its rage when the strike is avoided

- Claim: Spearing Strike (1310222) grants its 15 rage on every cast, including a strike that misses, is dodged or is
  parried.
- Sources: a combat log the owner recorded on Hochen (US), warrior Grahand, in raw-logs as
  `2026-12-16_Grahand_spearing_strike_avoided.txt`
- Game build: 1.60.1.71427 with hotfix push 115073, which made Spearing Strike free and gave it the 15 rage
- Date: 2026-12-16 00:42 local time
- Pull request: TBD

## Method

Read every Spearing Strike event in the log. The game logs the rage as a `SPELL_ENERGIZE` from 1310222 at the same
millisecond as the cast, before the strike's outcome.

| Time         | Outcome | Rage granted | Rage on the event, tenths |
| ------------ | ------- | ------------ | ------------------------- |
| 00:43:08.561 | Parry   | 15           | 201                       |
| 00:43:33.812 | Dodge   | 15           | 622                       |

Both strikes were avoided, and both granted the full 15 rage.
