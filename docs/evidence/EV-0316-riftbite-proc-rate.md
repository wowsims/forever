# EV-0316: Proc rate of Riftbite

- Claim: Riftbite (item 278665, a 1.8 s dagger) procs Riftbite 1309191 at 4.2 per minute, priced on the weapon base
  speed of each hit that rolls it, haste does not lower the chance per hit, and a proc deals 3 times its damage to a
  target in the middle of a hardcast.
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
- Later count: Riftbite's rate and its proc, §Count of the 2026-11-08 to 2026-12-18 reports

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

- Count: §Count of the 2026-11-08 to 2026-12-18 reports
- Rate: 4.2 PPM, measured

24,702 procs on 196,980 rolling hits, 172 wearers, 210 runs, in the main hand or the off hand: all hits 4.180 [4.049,
4.295]. The read sits just above 4.175, the edge between 4.15 and 4.2. The read before the swap drop, 4.173, rounds to
4.15.

- Rate: all hits, which the one-hand white and specials rates agree with.
- One-hand white: 4.252 [4.034, 4.481], 2,758 procs on 21,620 lone units, 50 wearers.
- Specials: 4.029 [3.765, 4.257], 2,262 procs on 18,714 lone units, 60 wearers.
- Dual-wield white, which sets no rate: 3.992 [3.883, 4.101], 6,025 procs on 50,303 lone units, 120 wearers.
- Two-roll abilities, priced as one roll: 3.24, 22 procs on 226 lone units, left out of the rate.
- Hands: 70 runs in the main hand and 140 in the off hand.
- Direct: window [-10, 100] ms, median 0 ms, 98th percentile 1 ms, 7,667 isolated hits.
- Paladins: left out of the rate.
- Swapped stretches: dropping them (9 active minutes, under 1% of hits, in 1 run) moved the read from 4.173 to 4.180.
- Dates: every report starts after 2026-12-14 18:41 UTC, on build 71427 or later.
- Game build: 1.60.1.71427 in 134 reports and 71542 in 76.

| Class   | Wearers |  Procs |    Hits |  PPM |
| ------- | ------: | -----: | ------: | ---: |
| Warrior |     103 | 17,065 | 134,845 | 4.22 |
| Rogue   |      66 |  7,438 |  60,577 | 4.09 |
| Hunter  |       3 |    199 |   1,558 | 4.26 |

210 reports from 2026-12-15 to 2026-12-18. The 10 with the most procs, with their fights: 8q1jgyZrMYKC2n4v 1-25, 27-64;
hFYjd1DHxvGf89Qk 1-2, 4-10, 12-24, 26-54; tXDbhfBHk1Qx6JGK 1, 3-37, 39-52; zagT6WC3m8pK7bfN 1-22, 24-56;
3FhYkVHTtjQ82Jv9 1-7, 9-21, 23-51; RhK7Fqc8rX3fgGdL 3-33; qBrKdFJG1bVQXCah 1-59; zBhHDrTvtfa3KLjV 1-28, 30-43;
yht73PxaNFwHJYLX 1-16, 18-38, 40-50; TABN9wyQV3h6gCZ2 67-75, 77-78, 80-83, 86-112, 114-126, 128-137.

## Haste

The chance per hit is the same with and without the wearer's haste buffs. Rogues' off hand reads 11.5% with Slice and
Dice and 11.7% without. Warriors' off hand reads 12.5% with Flurry and 12.0% without.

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

- Count: §Count of the 2026-11-08 to 2026-12-18 reports

Every damage event of 1309191 by the wearers of the count's 210 runs:

- Outcomes: of 27,223 events, 1,287 miss (4.7%), 2,673 crit, 32 are resisted in full and 5 hit an immune target.
- Damage: 21,096 of the 23,226 plain hits are at the spell's size. They deal 67 on average before mitigation, and the
  amount dealt is about 1.03 times that.
- Crits: a crit deals 1.5 times a plain hit.
- Tripled hits: 2,380 of the 25,899 landed procs (9.2%) deal three times the spell's size, 2,127 plain hits and 253
  crits.
- Timing: a proc logs a median 0 ms after its hit, 98th percentile 1 ms.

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

## Count of the 2026-11-08 to 2026-12-18 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3001 to 3006), every report on disk whose gear
  snapshots show a Riftbite wearer; 210 reports, of 700 for the whole count
- Game build: 1.60.1.71427 and 1.60.1.71542 from 2026-12-18 00:58 UTC, by each report's start. The reports are other
  players', so the hotfix each player ran is not recorded
- Date: 2026-12-15 23:53 to 2026-12-18 23:23 UTC, by report start and end
- Pull request: #1705

The rate is EV-0136 §Count of the 2026-11-08 to 2026-12-18 reports, run on this weapon. Count the proc's outcomes and
sizes over the count's runs. These are the report and actor pairs that `runs_detail` lists in
`requests/forever-coh-weapons-1218/rates/278665.json` and does not leave out:

- Take every damage event of 1309191 whose source is the run's actor.
- Size a plain hit by its `unmitigatedAmount`.
- Size a crit the same way. A crit's `unmitigatedAmount` leaves out the crit's bonus.
- Take a hit of 150 to 260 before mitigation as three times the spell's size, and one of 100 or less as the spell's
  size.
