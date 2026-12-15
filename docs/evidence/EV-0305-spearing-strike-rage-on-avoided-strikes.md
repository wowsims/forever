# EV-0305: Spearing Strike grants its rage when the strike is avoided

- Claim: Spearing Strike (1310222) grants its 15 rage at the cast, before the outcome, so a dodged or parried strike
  gains it too; no plain miss has been seen yet.
- Sources: a combat log the owner recorded on Hochen (US), warrior Grahand, in raw-logs as
  `2026-12-16_Grahand_spearing_strike_avoided.txt`; Warcraft Logs (forever.warcraftlogs.com), the US reports
  1BfqjJ2dcRbpWagN, 3hBfNkmJVP21GZwx, D2cdt3pZHYMkN679, G1yMjwJgdWrtaH37, KG1na4cBHdmNYxqT, WqD1LzCJQ2tFpXVd,
  xwP96XjaYAFmGVZy, daQqbJXfrCADBtpT and 2rPLWG7vHRJhQDZ4, with y7mg6axnt3RwZd2K as the control before the hotfix
- Game build: 1.60.1.71427 with hotfix push 115073, which made Spearing Strike free and gave it the 15 rage; each report
  counts as after it by Mana Tide's 363 tick (EV-0304)
- Date: 2026-12-15 to 2026-12-16
- Pull request: #1627

## Method

Read every Spearing Strike cast with its outcome. The game logs the rage as an energize from 1310222 at the same
millisecond as the cast, before the outcome. Count a cast as granting the rage when that energize carries 15 rage, or 14
plus the rest wasted at the rage cap.

| Outcome     | Casts | With the energize |
| ----------- | ----- | ----------------- |
| Hit or crit | 129   | 122               |
| Dodge       | 6     | 6                 |
| Parry       | 6     | 6                 |
| Miss        | 0     | none seen         |

The seven landed casts with no energize are in the early fights of D2cdt3pZHYMkN679, daQqbJXfrCADBtpT and
2rPLWG7vHRJhQDZ4, and their cause is not known. The control y7mg6axnt3RwZd2K, from a realm still before the hotfix,
holds 33 casts that cost 15 rage and log no energize.

The owner's log shows the same on a parry and a dodge:

| Time         | Outcome | Rage granted | Rage on the event, tenths |
| ------------ | ------- | ------------ | ------------------------- |
| 00:43:08.561 | Parry   | 15           | 201                       |
| 00:43:33.812 | Dodge   | 15           | 622                       |
