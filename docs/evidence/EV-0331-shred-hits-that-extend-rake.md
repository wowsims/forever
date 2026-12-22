# EV-0331: Shred hits that extend Rake

- Claim: every Shred hit with damage of an Idol of Primal Attraction 278969 wearer, and no Shred that misses or is
  dodged, extends the Rake on its target by 1 s, or by 3 s on a Demon, to at most 9 s left, and a Rake that ends
  between two ticks deals a whole tick at its end.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zone 3003), the boss pulls of 4 wearers, listed under §Reports
- Game build: 1.60.1.71427 for the 2026-12-16 report, and 1.60.1.71542, which every region listed from 2026-12-18
  00:58 UTC, for the three of 2026-12-19 and 2026-12-20. The reports are other players', so the hotfix each player ran
  is not recorded
- Date: 2026-12-16 to 2026-12-20
- Pull request: #1747

The game files state the time in the equip spell 1309062: a dummy effect of 1000 ms and one of 2000 ms for Demons, with
a proc chance of 100 and no cooldown or charges. They do not state whether a second hit extends the dot again, a cap,
or what becomes of an end between two ticks.

## Method

- Take the wearers from the gear in the ranked parses of Umbrinoth, and the pulls with the idol on from each pull's
  `CombatantInfo`. The same players' pulls with another relic listed there are the control.
- Start an application at its `applydebuff` or `refreshdebuff`, and read its end off its `removedebuff`.
- Leave out an application that was refreshed. Leave out one whose target took no Rake or Shred damage from the
  player later than 3 s after its end, since the target may have died or left.
- Count the Shred hits with damage on the same target before that end.
- Compute the end each rule gives and compare it with the one read. They agree within 0.1 s.

Each druid's Rake lasts 9 s without a hit, with the idol on and without it. Five on Sonya Darkhallow end early and
are listed under §Every hit extends.

## Every hit extends

Applications with the idol on and at least one hit, by the number of hits. "First hit only" lets one hit extend each
application. Both rules have the cap.

| Target | Hits on it | Applications | Every hit extends | First hit only |
| ------ | ---------: | -----------: | ----------------: | -------------: |
| Demon  |          1 |           18 |                18 |             18 |
| Demon  |          2 |           21 |                21 |              0 |
| Demon  |          3 |           26 |                26 |              0 |
| Demon  |    4 to 40 |          108 |               108 |              0 |
| Other  |          1 |            9 |                 9 |              9 |
| Other  |          2 |           14 |                14 |              0 |
| Other  |          3 |           22 |                22 |              0 |
| Other  |     4 to 6 |           24 |                24 |              0 |

- All 215 applications with more than one hit end where every hit extends them, and none where only the first does.
  The largest gap between the end read and the rule's is 44 ms.
- One Rake on Umbrinoth in `LpvBX6k8rwqnjZFV` pull 57 took 40 hits and ended 114.33 s after its cast.
- Undetermined: of 474 applications with the idol on, 101 were refreshed and 67 had no later damage on the target.
- No hit: 59 of 64 applications with the idol on and no hit last 9 s. The other 5 are on Sonya Darkhallow, in
  `LpvBX6k8rwqnjZFV` pulls 29, 40 and 41, and end 0.8 to 3.5 s after the cast.
- Control: all 62 Rakes with a hit and without the idol last 9 s, and so do the 39 without a hit.

## The cap

- A hit moves the end to at most 9 s after it. On a Demon one hit 1.61 s after the cast ends the Rake at 10.63 s, where
  3 s more would end it at 12 s.
- Of 136 applications where the cap decides the end, all 136 fit 9 s. Four of them also lie within 0.1 s of the end
  no cap gives.
- 134 of the 136 are on Demons. At 1 s a hit, only a hit in the first second after the cast reaches the cap.
- 9 s is Rake's full duration for every wearer, so this count cannot tell the full duration from a fixed 9 s.

## The bonus time

- Umbrinoth and Enraged Felguard take 3 s a hit, in 173 applications.
- Del'lynar Songwood, Sonya Darkhallow and Avatar of Vengeance take 1 s a hit, in 69 applications.
- Seven applications also lie within 0.1 s of the end the other time gives.

## A Shred with no damage

- 66 applications took a Shred that missed (14 Shreds) or was dodged (80).
- In 52 of them the end differs when those count as hits. All 52 end as if they had not landed, and one also fits the
  count with them.

## The last tick

- 158 applications with a hit end between two ticks. Each deals a tick at that end.
- Its damage before armor equals the tick's before it in 146 of the 158, and is 0.74 to 1.44 times it in the rest, for
  gaps from 0.10 to 2.89 s. The tick is whole, not a share for the time.

## Reports

With the idol on, by report and pull:

- `LFwz8j71DfQBtnhb` 1
- `LpvBX6k8rwqnjZFV` 21, 22, 24 to 29, 40, 41, 43, 44, 46, 48 to 55, 57, 58, 59
- `MQfHrmJLVt2knNR1` 2, 4 to 9
- `YCpVnx9Bg2Xc6z8t` 49, 50, 54, 55, 56, 58, 59

The control is `LpvBX6k8rwqnjZFV` 3, 12, 13 and `YCpVnx9Bg2Xc6z8t` 3, 11, 14, 20, 27, 40, 43, 48.
