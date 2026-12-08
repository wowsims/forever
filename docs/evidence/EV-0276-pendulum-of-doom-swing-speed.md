# EV-0276: Pendulum of Doom's swing speed

- Claim: each main-hand white swing, landed or not, and each Windfury hit turns Pendulum of Doom's (1293881) state
  between 1293885, which halves the swing time, and 1293886, which makes it 1.5 times as long, while Heroic Strike and
  Cleave keep it and the first swing after both states drop puts up either at even odds.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the whole-report streams of the 58 wearer-report pairs
  with Pendulum of Doom in the main hand that the local corpus held on 2026-12-08: 22 paladins, 28 shamans and 8
  warriors in 58 reports. At least one run was uploaded twice (`19jyGhrLd32cw78k` and `kKnjDY836wH7aFQg`) and counts
  twice. The Heroic Strike and Cleave count uses the 8 warrior reports; the Windfury count uses the shamans in
  `19jyGhrLd32cw78k` and `vhbqgHX4WdJaVN2A`.
- Game build: not recorded. The reports span several 1.60.1 builds and hotfixes; they are other players' public
  reports.
- Date: 2026-11-13 18:23 to 2026-12-02 02:55 UTC
- Pull request: #1469

## Method

The two states log on the wearer: an `applybuff` of one state with a `removebuff` of the other about 30 ms after a
white swing, a `refreshbuff` when the swing puts up the state already up, and a lone `removebuff` 10 to 25 s after the
last swing. Read each white swing (`cast` of ability 1) and the state event that follows it within 150 ms:

- Flip: an `applybuff` of either state.
- Refresh: a `refreshbuff` of either state.
- None: neither.

Count a swing only when a state is up before it. The interval after a swing is the time to the next white swing under
the state up 200 ms after it.

## Swing time

| Class   | Swings | Fast share | Mean after fast | Mean after slow |
| ------- | -----: | ---------: | --------------: | --------------: |
| Paladin |  9,346 |      0.491 |          2.41 s |          5.18 s |
| Shaman  |  9,275 |      0.503 |          2.35 s |          4.56 s |
| Warrior |  3,874 |      0.477 |          2.71 s |          5.02 s |

The table counts swings with a state up 200 ms after them and the next white swing within 9 s.

- 1293885: the 17 of 22 paladins with no haste read a median of 2.00 to 2.03 s after it on the 4.0 s weapon, half the
  swing time. The other 5 read 1.76 to 1.80 s.
- 1293886: the paladins' most common interval after it is 5.75 to 6.0 s, 1.5 times the swing time. The 17 medians
  run from 4.67 to 5.97 s, since early swings after slow pull them down (§Flip or refresh).
- Fast share: about half the swings run under each state, so a swing pair takes about the weapon's own two swings.

## Flip or refresh

With a state up, 20,859 swings flip it, 3,661 refresh it and 221 log neither. A refresh keeps the swing time of the
state it refreshes.

| Swing timing, against the wearer's modal interval for the state | Swings | Refresh |
| --------------------------------------------------------------- | -----: | ------: |
| After fast, on time (within 10%)                                |  5,130 |    1.9% |
| After fast, early                                               |  1,188 |    1.2% |
| After fast, late by up to twice                                 |  3,263 |   23.5% |
| After fast, late by more                                        |  1,588 |   21.3% |
| After slow, on time (within 10%)                                |  4,298 |    9.6% |
| After slow, early                                               |  4,342 |   31.5% |
| After slow, late by up to twice                                 |  2,095 |   15.0% |
| After slow, late by more                                        |  1,008 |   24.3% |

Take each wearer's modal interval per state from its intervals under 9 s. Leave out wearers with fewer than 30 such
intervals in either state, intervals with a state event between the two swings and swings with no state up before them.

- Back-to-back swings: on time, they flip 98.1% after fast and 90.4% after slow.
- Refreshes: they gather on swings that come late after fast or early after slow. The rate runs from 0% to 31% by
  wearer. Same-batch hits, target switches, a 10 s periodic tick and the previous interval do not explain them.
- Outcome: among the 10 streams with Windfury or Heroic Strike counts, a hit flips 2,404 of 3,061 swings, a miss 100 of
  149, a dodge 138 of 183 and a parry 73 of 93. All but 9 swings there log a flip or a refresh.

## Other attacks

- Heroic Strike: 1 of 103 casts away from a white swing is followed by a state event within 150 ms.
- Cleave: 44 of 381.
- Windfury Totem, after a white swing: 153 groups, 129 of them log two flips and end in the state they started in.
- Windfury Totem, with no white swing: 48 of 57 groups flip the state once.
- Windfury Weapon, two hits with no white swing: 31 of 34 groups end in the state they started in.
- Windfury Weapon, two hits after a white swing: 77 of 100 groups end in the state they started in, most with two
  flips where three hits ran. Which of the three puts up none is not measured.

## Start

- After a lone `removebuff` leaves no state up, the next state is slow 762 times and fast 714 times.
- Over 1,688 drops of every state up, weapon swaps and gaps between logged fights included, the next state matches the
  one before 819 times and differs 869 times.
