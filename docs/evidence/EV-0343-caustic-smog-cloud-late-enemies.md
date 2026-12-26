# EV-0343: Caustic Smog Potion's cloud poisons enemies that come in later

- Claim: the cloud of Caustic Smog Potion (item 250951, throw 1252525) puts 1252543 on every enemy that comes into it
  until it ends 12 s after it lands. An enemy that leaves the cloud loses it.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3005), 43 reports in the log parser's store with a throw
- Game build: 1.60.1.71139 to 1.60.1.71542 by report date. The reports are other players', so the hotfix each player ran
  is not recorded
- Date: 2026-12-01 to 2026-12-24
- Pull request: #719

Count each enemy's first 1252543 from a throw against the time the throw lands. Each event carries its thrower's id, and
no throw comes within 40 s of the same player's last, so the poison is that throw's. 199 of 209 throws have a landing.

| First poisoned, after the landing | Enemies |
| --------------------------------- | ------: |
| Up to 0.3 s                       |     925 |
| 0.3 s to 1 s                      |      19 |
| 1 s to 11 s                       |      97 |

- **Late enemies take it.** The 97 came in 46 throws of 23 reports, the last 10.98 s after the landing. 73 of them had not
  been in the fight before.
- **Leaving ends it.** The poison left 221 enemies early that the thrower still hurt afterwards, and 208 of them took no
  further tick. 94 enemies took it again.

The counts come from `smog.py` and `smog2.py` of `requests/forever-chain-reach-1226` in the log parser's folder. Their
output is in its `out` folder.
