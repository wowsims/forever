# EV-0152: Puncture Armor's failed hit rolls, and the raid's wielder against the sim's own

- Claim: Puncture Armor 17315 (Bashguuder, Rivenspike) and 1293005 (Vibroblade) roll the melee hit table in game and
  fail on a miss, a dodge, a parry or an immunity. Against a level 63 target in the sim, the pre-BiS Fury warrior's
  Puncture Armor strike never misses and is dodged 6.5% of the time, the Combat rogue's 4.6%, and the raid's copy with a
  6.5% dodge and one more roll off a swing lands within 2.4% of either wielder. A gain to a third or later stack of a
  stacking debuff logs a refresh in its own millisecond, and a gain to a second logs none.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), 48 reports with a wearer of Bashguuder or Rivenspike
  and 29 reports with a player who sources 1293005; the sim on master 4122e3519a
- Game build: 1.60.1.70862 to 1.60.1.70959 by report date; the hotfix each player ran is not recorded
- Date: 2026-11-08 to 2026-11-18
- Pull request: #1106
- Later count: the refresh a stack gain logs, §Count of the 2026-11-11 to 2026-12-20 reports

## The logs

Count an attempt of Puncture Armor as EV-0145 does. An attempt is a debuff applied, a stack added, a refresh that is not
a stack event's own, or the spell's 0-amount damage event. That last one is how a missed, dodged or parried attempt is
logged. Take the weapon and its hand from the wearer's last gear snapshot before the attempt. Take them from the
wearer's first snapshot where none comes before. Take the reports EV-0145 reads, downloaded by 2026-11-18. Count
Vibroblade's from every report in which a player sources 1293005, whatever the hand.

| Weapon                | Reports | Wearers | Attempts | Landed | Missed | Dodged | Parried | Immune | Failed |
| --------------------- | ------: | ------: | -------: | -----: | -----: | -----: | ------: | -----: | -----: |
| Bashguuder, main hand |      11 |      11 |    1,170 |  1,087 |     15 |     28 |      38 |      2 |   7.1% |
| Bashguuder, off hand  |      12 |      12 |      991 |    952 |      2 |     27 |      10 |      0 |   3.9% |
| Rivenspike, main hand |      26 |      28 |    3,209 |  3,058 |     10 |     99 |      36 |      6 |   4.7% |
| Rivenspike, off hand  |       2 |       2 |      199 |    190 |      4 |      4 |       1 |      0 |   4.5% |
| Vibroblade (1293005)  |      29 |      29 |      649 |    578 |     21 |     27 |      23 |      0 |  10.9% |

The four rows of 17315 come to 5,569 attempts in 48 reports, of which 282 fail, 5.1%. Leave out another 129 attempts,
from players whose snapshot holds neither weapon. 11 of them fail.

Examples: a dodged one in `AdfMXDLW29k6pGy1`, fight 1, at 00:08.635. A parried one is in the same fight at 23:44.392. A
missed one is in `DW9YkdvyrjtMBQnf`, fight 1, at 23:47.100.

## The sim's wielder

EV-0147 took the sim's own main-hand wielder as the model of the raid's copy. It read that wielder while the player's
proc landed with no roll of its own. The player's proc is a strike with its own hit roll. A main-hand white swing cast
rolls the weapon once more (R-0040). Measure on master 4122e3519a with a Go test kept out of the repository, on
EV-0147's fight. Set the fight to 180 s, one level 63 target from behind, 5,000 iterations. Turn on the raid's, party's
and individual buffs and the suites' consumables. Turn off every raid debuff but Sunder Armor. Take the strike's casts,
landings, misses and dodges from the action metrics. Use an orc warrior on the pre-BiS Fury set with the weapon in the
main hand. Use a human rogue with the Combat talents on the Sinister Strike set.

| Wielder              | Strikes a minute | Landed a minute | Missed | Dodged |
| -------------------- | ---------------: | --------------: | -----: | -----: |
| Warrior, Bashguuder  |             8.20 |            7.68 |      0 |   6.4% |
| Warrior, Rivenspike  |             5.30 |            4.96 |      0 |   6.5% |
| Rogue, Rivenspike    |             5.35 |            5.10 |      0 |   4.6% |
| Warrior, Annihilator |                  |            2.89 |        |        |

Annihilator's Armor Shatter 16928 is on the magic table and is no strike. Its row is the landings alone. EV-0147 read
2.94. The warrior's 6.4% and 6.5% are the hit table's dodge for a target three levels above an attacker with its level's
weapon skill. The warrior's Bashguuder strikes come to 85.4 rolls a minute at the weapon's chance. Of these, 82.9 are
landed main-hand hits, where EV-0147 read 83.4. The other 2.5 are rolls off the landed strikes of its main-hand swings.
Its Rivenspike strikes come to 68.6 rolls a minute. Of these, 67.3 are landed main-hand hits, as EV-0147 read. The other
1.3 are off its swings.

The raid's copy in landings a minute, as `rollWielderHits` gives them, is the swings at the weapon's base speed plus 48
more hits. Every swing and every one of those hits rolls the proc at PPM × speed / 60.

| Wielder             | Sim's wielder | No roll of its own |  Dodged 6.5% | Dodged 6.5%, one more roll off a swing |
| ------------------- | ------------: | -----------------: | -----------: | -------------------------------------: |
| Warrior, Bashguuder |          7.68 |       7.81 (+1.7%) | 7.30 (-4.9%) |                           7.57 (-1.4%) |
| Warrior, Rivenspike |          4.96 |       5.31 (+7.2%) | 4.97 (+0.2%) |                           5.07 (+2.4%) |
| Rogue, Rivenspike   |          5.10 |       5.31 (+4.1%) | 4.97 (-2.6%) |                           5.07 (-0.5%) |

The dodge chance alone puts Bashguuder further from the sim's wielder than no roll does. With the roll off a swing
added, all three are within 2.4%. The rogue's strike is dodged less than the warrior's. The raid's copy takes the
warrior's 6.5%.

## The refresh a stack gain logs

- Count: §Count of the 2026-11-11 to 2026-12-20 reports

Group the debuff's events of one wearer on one enemy by millisecond. Take the groups that hold a stack gain.

| Debuff (weapon)                   | Gain to 2, no refresh | Gain to 3 or more, with its refresh | No refresh | A refresh more |
| --------------------------------- | --------------------: | ----------------------------------: | ---------: | -------------: |
| Puncture Armor 17315 (Bashguuder) |                 2,344 |                                 823 |          5 |             15 |
| Puncture Armor 17315 (Rivenspike) |                 3,149 |                               1,222 |         16 |             30 |
| Armor Shatter 16928 (Annihilator) |                   183 |                                  30 |          0 |              0 |
| Lacerations 10370 (Mutilator)     |                   395 |                                 379 |          1 |              7 |
| Carved Mind 1302342 (Mind Carver) |                   627 |                                 235 |          2 |              0 |

- A gain to 2 stacks: no group logs a refresh.
- A gain to 3 or more: 24 of 2,765 groups log no refresh, 0.9%. So count a gain and its refresh as one proc.
- A refresh more than the gains explain: a second proc in the same millisecond. Count it.

## Count of the 2026-11-11 to 2026-12-20 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3005), the reports with a wearer of Bashguuder,
  Rivenspike, Vibroblade, Annihilator or Digmaster 5000: 394 fetched, and the reports with a wearer of Mutilator or Mind
  Carver
- Game build: 1.60.1.70862 to 1.60.1.71542 by report start, as EV-0136 §Count of the 2026-11-05 to 2026-12-19 reports
  dates them. The hotfix each player ran is not recorded
- Date: 2026-11-11 to 2026-12-20
- Pull request: #PRNUM

The scripts and results are in `requests/forever-armor-block-1221` in the log parser's folder: `stack_refresh.py` writes
`stack_refresh.md`.
