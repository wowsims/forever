# EV-0269: Preparation finishes Shank's cooldown

- Claim: Preparation finishes the cooldown of Shank as it does those of the other rogue abilities.
- Sources: combat log `WoWCombatLog-120526_154628`, one level 60 rogue, five Upper Blackrock Spire runs; the two
  subtlety runs with Preparation
- Game build: 1.60.1.71309, on hotfix push 114715; whether the player relogged after it not recorded
- Date: 2026-12-05 15:46 to 20:06 UTC−5 (2026-12-05 20:46 to 2026-12-06 01:06 UTC)
- Pull request: #PRNUM

The rogue cast Preparation 4 times. Shank's cooldown is 10 s in these runs (94 of 246 gaps between Shanks sit at 9.99
s, none shorter outside the two below). For each Preparation the count takes the rogue's last Shank before it and
the next one after it.

| Preparation | Last Shank before | Next Shank after | Gap between the two Shanks |
| ----------- | ----------------- | ---------------- | -------------------------- |
| 1           | 5.83 s            | 2.28 s           | 8.11 s                     |
| 2           | 4.44 s            | 3.42 s           | 7.86 s                     |
| 3           | 6.23 s            | 9.26 s           | 15.49 s                    |
| 4           | 8.36 s            | 3.40 s           | 11.76 s                    |

The first two Shanks came inside the 10 s cooldown, right after a Preparation; the last two would have been ready
anyway. Premeditation, which Preparation is known to reset, was cast inside its cooldown after three of the four.
