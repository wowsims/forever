# EV-0316: Proc rate of Riftbite

- Claim: Riftbite (item 278665, a 1.8 s dagger) deals Riftbite 1309191 on about 12% of the landed hits of the hand
  that holds it, 4.0 procs per minute, haste does not lower the chance per hit, and a proc deals 3 times its damage
  to a target in the middle of a hardcast.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the wearer's own events in these reports, in the stretches whose
  CombatantInfo shows the dagger:
  1B3kV2yvjrMnwq7z 1jGhYWrmyLM2Fb6V 1q4wBaWZFYQnc3kN 2QxPGXZ6dDk1NKb4 2ZV3a6J1tTAvPqMC 2rm6gY7wcADyTHLq
  34z2ZbV9MCKP8XfW 3KrTgDfXCYk1pFL8 3nQP1z9jgpbrDHXL 3vK7cLBXhyNAdCzx 4Jgv8q3fQLBwx2zc 4McAQqkTmPwDKjzF
  4xKChLn1NdvYHJAw 6FdV8p2zDbNGAwXB 6HqT1tCQ9KmRM3Pj 6nFTQNwbgW17tmXd 6xvdFyYg49XNHzfk 7fNZQhVjG84TdJk3
  7zJfpFDG8BgdaQKT 8Z7V6kgM9PJKycmw 8xyJ6XVCt1kYKHGv 8y13qdBbx9fDXFmP 9gnvKL86aCF21wYG Ag7ZD1mGMJBTH8w4
  BkRCmNyFjfXtgV9J CHXBzRDV9YQ8mv2x CZDx6fybFvrJKza2 CbkrzqyM4DaP2cFd CfZjhDQY8RNXxGm3 CmxQr1zNRkXBnvYq
  FYCpcmQG2tH6TVZ1 FrfHV9KJ7XcvMw1h GMFkT6BdyaqD2Z7b GMgrW7ayPXvYjkmB GbRq8WCyx4JvamwF GnM3z9agWfXkTDmB
  H2zTYGByh4KDQVq8 HgkB9tmF8vR2TDdK J8XYxCnz1cKNF6Bd JxPkTwdjA9HyqRrX JzM2TC3VmF7bGAdP KCGdAzZRcwP7mvr2
  Kgzj8WxXADatGPfc KzLMa2Bw3VJ8Phbv M3dDpA1vmnYfrQqL MA2a1QkCgDxPzqZm MqnQmD4pAy3zVH7t N3Cr9MwDA7gvbBTP
  NBHFb6waPX2m4Dfy NVayAjGbWMnwh7gY NkYqgc9wxbyd6QMW NtYg8hB92a3kdbCV NxfJXnLgRAYyd7tV P9ga8NHwWYQmXczB
  QCtGbD9J4Y8Ng3Mr QLCnxWMmVhG1pZJt QcDZ6kyvWdY8aNpr RZXrHKwQtdqLx4y3 RhK7Fqc8rX3fgGdL TXkx2MLYnF67A4rt
  VXbYMDNcK3RmGL4v WPrkY2qTnvGpfwJa XbwvFJmyfATc4ZG1 Y7QdAqL8wVXJFG1v YQ1KZjkWcqCbB8gv Ypy2DVXdGPzgFc3t
  ZDNaFRQ9z2cLpvhC ZRtD1FYhdmxVPLCM ZYD9CPX3AHzW2G86 aRq1tTKgHjY4WJAf aYqQFB2pWPA4GLRy bK7AYctJ6gpVR8MC
  bQ7c28TLpPR41aGk bqa3w9LxgHtG8phQ c7FDQtq39xPRYMJ1 cJTQgbNL8maCR9qD cZ4q9N6FQGJCwnyh cjfxmX7kv3CJrdp8
  dNFkHbxpJRY6ZjLc dXK3BPzrWjRqaf7p dk47pTQvzLCVDPtK f39c8thVF6bL1yqR g3QbAh624fzrjWFt g8LZ2xwhM6yRb3tq
  gP9nfNw4FmtJGHdx hJjayQP2LwMn8FfW hVpF8fbYjkrnmDLK jKCH8G6kMwtqBXP1 jcLMt7h2mXVQYCdF k2NyWaHQ3YmZdGMF
  k3XLhwmPxfQGNFnJ ktwarWQZcvqnhMHN m89bkWJy2jwR3XYh mFQTgkdv47LfjPGV mnJRj6FW4KHkYa8r n2fH6KkcBNG9MmLw
  nQcPYz9vp6ZLwMTN nhqFDvJGmCNcfXZz nq6ZLCjJbz7wDxXQ p4fcbDm7dATQvGLr pBDmvaXtnq8Kc3Q2 pnb4aYLZDMC6JRQB
  pwdf3Rx8gvHFhcYZ qVHYWKRvr2d61fZA qwH9jGf3QLd6nJRb rAVkxJd8NgWKhFf9 tvVyRLakwBxX9c3n wYft3WrZqGyH96bX
  waTk6gjQpZz8xPFm wbZAJaXjPBDytYFn wc9ZpnGMRKkzPB74 wpqPyQJkmNL7FCxh xTX2h4d6zqmPQbNc yVdFD7mB4Mt3aRfZ
  zBhHDrTvtfa3KLjV
- Game build: 1.60.1.71427 and 1.60.1.71542, by each report's region and start time. The reports are other players',
  so the hotfix each player ran is not recorded
- Date: 2026-12-16 01:44 to 2026-12-18 17:46 UTC, by report start and end
- Pull request: #1694

## Method

1. Take each wearer's own events. Skip a fight that another report holds for the same character.
2. Split the events into stretches whose gear snapshots show the same two weapons, Riftbite among them.
3. In each stretch, count only the events strictly between its first and last proc of 1309191.
4. Leave out killing blows. A target-side proc never logs on a hit that kills.
5. Split a dual wielder's landed white swings by hand. Run Otsu's method on log(unmitigatedAmount), which is the
   amount before crits and glancing blows. Pick the hand for each cluster by its mean damage and its swing count
   against the weapon speeds. Drop a stretch whose split is unclear.
6. Give each proc to the wearer's last landed melee hit at its millisecond, or 1 to 2 ms before it.
7. Price a chance per hit at 60 / 1.8 procs per minute.

115 players in 115 reports pass these steps. 24 players have no snapshot that shows the dagger, 52 stretches have
fewer than two procs and 42 stretches have no clear hand split.

The scripts are in `forever-riftbite-1218` in the log parser's folder: `rates.py` (steps 1 to 7), `xcheck.py` (the
count without a hand split), `haste.py` (the chance by the wearer's own buffs), `unattr.py` (what logs at the procs
that no hit explains) and `casting.py` (the target's hardcast at each proc).

## Rate

Landed white swings of the hand that holds Riftbite:

| Count                                         | Procs |   Hits | Chance per hit | PPM               |
| --------------------------------------------- | ----: | -----: | -------------: | ----------------- |
| Every class and hand                          | 5,962 | 49,646 |          12.0% | 4.00 [3.91, 4.10] |
| Paladins and warriors with no off-hand weapon | 1,992 | 15,740 |          12.7% | 4.22 [4.05, 4.39] |
| Main hand, every class                        | 2,353 | 18,608 |          12.6% | 4.22 [4.06, 4.38] |
| Off hand, warriors                            |   945 |  7,659 |          12.3% | 4.11 [3.87, 4.36] |
| Off hand, rogues                              | 2,664 | 23,379 |          11.4% | 3.80 [3.66, 3.94] |
| Off hand, rogues, no hand split (`xcheck.py`) | 3,405 | 51,464 |              - | 3.88 [3.76, 4.01] |

- Rate: observed at 4.0 procs per minute, the fit over every class and hand. The owner chose it, since the groups
  disagree by more than their intervals.
- Rogues' off hand: the cause of the lower read is not known. The count without a hand split reads the same. The
  build does not change it (11.3% on 71427, 11.5% on 71542). No stretch has a run of hits with no proc long enough to
  point to a weapon swap.
- Hand split: an off-hand wearer's swings labelled main hand carry 0.56% procs, so about 5% of them are off-hand
  swings.
- Warriors' off hand without a hand split reads 4.69. Heroic Strike and Cleave take the place of main-hand white
  swings, so the off hand makes more of the swings than the weapon speeds give.
- Builds: no group moves between 71427 and 71542.
- Haste: the chance per hit is the same with and without the wearer's haste buffs. Rogues' off hand reads 11.5% with
  Slice and Dice and 11.7% without. Warriors' off hand reads 12.5% with Flurry and 12.0% without.

## What rolls

Procs on landed hits of each kind, by the hand that holds Riftbite. Paladins are left out of the Windfury Totem row,
since their Windfury Totem hits log beside a seal's strike.

| Hit                                     |  Off-hand Riftbite | Main-hand Riftbite |
| --------------------------------------- | -----------------: | -----------------: |
| Shank 1329549, rogues                   | 554 / 4,707, 11.8% |      2 / 351, 0.6% |
| Whirlwind 462891, warriors              |  283 / 4,722, 6.0% |             5 / 31 |
| Windfury Totem hit, rogues and warriors |          0 / 7,597 | 386 / 3,234, 11.9% |
| Shield Slam, warriors                   |              0 / 9 |   5 / 3,328, 0.15% |

- Shank: an off-hand strike that rolls the off-hand weapon at the white-swing chance.
- Whirlwind 462891: a warrior's off-hand Riftbite procs on 6.0% of Whirlwind's damage events. Half of them are
  off-hand strikes, so each off-hand strike rolls at about the white-swing chance.
- Windfury Totem: its hits roll the main hand only.
- Main-hand abilities: Heroic Strike, Cleave, Revenge, Hemorrhage and the rest read 11% to 13%. A rogue's or a
  warrior's main-hand ability never rolls an off-hand weapon.
- Shield Slam and Shield Bash roll nothing.
- Sunder Armor and Rend landings roll the main hand with no damage event. They hold most of the procs that no damage
  event at their millisecond explains.

## The proc

Every damage event of 1309191 in the reports of the Sources line, from every wearer:

- Outcomes: of 16,265 events, 698 miss (4.3%), 1,628 crit, 5 are resisted in full and 5 hit an immune target.
- Damage: 1,442 of the 13,929 plain hits deal 130 or more before mitigation, three times the spell's 58 to 82. No
  plain hit deals from 101 to 129.
- Timing: a proc logs at its hit's millisecond, after the hit, and sometimes 1 to 2 ms later.

## Against a casting target

To find whether the target was casting at each proc, read the full events of the first 25 Sources reports. These run
from 1B3kV2yvjrMnwq7z to BkRCmNyFjfXtgV9J. Count a target as casting from its `begincast` until the first of these,
and for at most 10 s:

- its `cast` of the same spell
- an interrupt of the cast
- its death

| Plain hit of 1309191 | Target casting | Target not casting |
| -------------------- | -------------: | -----------------: |
| 130 or more          |            290 |                 12 |
| Below 130            |              7 |              2,601 |

- Tripled hits: 290 of 302 land on a casting target. The other 12 were not traced further.
- Plain hits: 7 of 2,608 land on a casting target.
