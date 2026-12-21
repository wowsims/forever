# EV-0306: Hits that extend a dot

- Claim: every Fire Nova hit with damage of a Totem of Elders 278963 wearer extends the Flame Shock on its target, and
  every Wrath crit of an Idol of the Wild Court 278460 wearer the Insect Swarm, by 1 s, or by 3 s on the creatures
  that take the bonus. A hit leaves Flame Shock at most 12 s, also when more was left, and Insect Swarm at most 14 s.
  A dot that ends between two ticks deals a whole tick at its end.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3003), the boss fights of 6 wearers of the totem
  and 4 of the idol, listed under §Reports
- Game build: 1.60.1.71346, and 1.60.1.71427, which every region listed from 2026-12-14 18:41 UTC. The reports are other
  players', so the hotfix each player ran is not recorded
- Date: 2026-12-09 to 2026-12-15
- Pull request: #1632
- Later count: every claim, §Second count of the 2026-12-09 to 2026-12-15 reports

The game files state the time in each equip spell, 1308939 for the totem and 1307400 for the idol: a dummy effect of
1000 ms and one of 2000 ms for Beasts, with a proc chance of 100 and no cooldown or charges. They do not state whether
a second hit extends the dot again, a cap, or what becomes of an end between two ticks.

## Method

- Take the wearers from the gear in the ranked parses, and the fights with the relic on from each fight's
  `CombatantInfo`. The same players' fights with another relic listed there are the control.
- Start an application one tick length before its first tick.
- Read its end off its last tick. Keep the application in either of these cases:
    - The last tick came early after the one before it.
    - No tick followed it, the dot was not recast for longer than a tick, and the player hit the target later.
- Count the Fire Nova hits with damage, and the Wrath crits, on the same target before that end.
- Compute the end each rule gives and compare it with the one read. They agree within 0.1 s.

Every shaman counted has Call of Flame, so their Flame Shock lasts 21 s. Every druid's Insect Swarm lasts 14 s with the
idol on.

## Every hit extends

Applications with the relic on and at least one hit, by the number of hits. "First hit only" lets one hit extend each
application. Both rules have the cap.

| Dot          | Hits on it | Applications | Every hit extends | First hit only |
| ------------ | ---------: | -----------: | ----------------: | -------------: |
| Flame Shock  |          1 |           80 |                79 |             79 |
| Flame Shock  |          2 |          117 |               117 |              0 |
| Flame Shock  |          3 |           11 |                11 |              0 |
| Insect Swarm |          1 |          113 |               113 |            113 |
| Insect Swarm |          2 |           13 |                13 |              0 |
| Insect Swarm |     3 or 4 |            6 |                 6 |              0 |

- All 147 applications with more than one hit end where every hit extends them, and none where only the first does.
- The one that fits neither is a Flame Shock on Kathris that ended at 9 s.
- One Insect Swarm on Nythus took crits at 3.27, 6.73, 11.31 and 12.53 s and ended at 18.00 s, 4 s late. One Flame Shock
  on Kathris took hits at 8.57, 14.56 and 21.04 s and ended at 22.59 s.
- Control, with hits on the dot: 100 of 101 Flame Shocks without the totem still end at 21 s, and 78 of 79 Insect Swarms
  without the idol at 16 s, the length the Swarming Idol worn instead gives them.

## The cap

- Flame Shock: the first hit moves the end to 12 s after it, less than the 21 s the cast gave. A hit at 1.5 s ends the
  dot at 13.5 s. Of 208 applications, 207 fit the cap, and 29 fit the same rule without one. 12 s is the spell's own
  duration, without the 9 s from Call of Flame.
- Insect Swarm: only five applications took a crit early enough to reach the cap, within 0.31 s of the cast, and all five
  fit 14 s. The three with no later crit end 14.0 s after it, so a crit at 0.18 s ends the dot at 14.21 s. 14 s is its full
  duration, 2 s of it from Nature's Splendor.
- Why one cap leaves a talent's time out and the other does not is not known.

## The bonus time

- Chillhowl, Broodweaver Arrax, Khalith the Dreadspinner and Stormwraith take 3 s a hit. Insect Swarm ends at 17 s after
  one crit on the first three.
- Every other target takes 1 s.

## The last tick

- 319 applications with the relic on end between two ticks. Each deals a tick at that end.
- Its damage before armor, resistance and crits equals the tick's before it in 300 of the 319, and is 0.94 to 1.10 times
  it in the rest, for gaps from 0.01 to 2.92 s. The tick is whole, not a share for the time.

## Reports

With the relic on, by report and fight:

- Totem of Elders: `BHNcrqptGhMR7jvF` 35, 38, 39, 40; `L3HY2c4bzBtWpjVv` 52, 53, 58, 66, 68, 77, 81 to 85;
  `xdmrpbHB4LzC8Fch` 6, 7, 8, 12, 13, 18, 19, 25, 30 to 36, 38, 39, 40, 42 to 47; `ntdvpMTjxh7gYCmN` 46, 47;
  `KFn9jGJDp3dkPrVA` 64, 65, 68, 74 to 79; `3pjWqfFX6YmnPAK2` 46, 48, 59, 68, 69, 73, 74
- Idol of the Wild Court: `TD36tLXW2JrBNCFa` 1 to 7; `Tn89FAXmRyK4Htfb` 40 to 47; `fGqdFPD2AbYvrKxg` 30, 31, 32, 34;
  `9NTgQhqbf7JtGpWL` 15, 16, 18, 20, 22 to 27, 33, 47, 57, 59, 60, 64, 66, 71

The control is the other boss fights of these reports with the player's gear listed, 47 for the totem and 40 for the idol.

## Second count of the 2026-12-09 to 2026-12-15 reports

- Sources: 55 reports of totem wearers and 6 reports of idol wearers, none of them in §Reports, listed under §Reports
  of the second count
- Game build: 1.60.1.71346, and 1.60.1.71427 from 2026-12-14 18:41 UTC. The reports are other players', so the hotfix
  each player ran is not recorded
- Date: 2026-12-09 to 2026-12-15
- Pull request: #1632

This count makes the comparison of §Method, with these changes:

- Read the end off the debuff's removal, and check it against the last tick.
- Start an application one tick length before its first tick, or at the cast when it has no tick yet.
- On Old Gloomlurker, start it at the cast. The debuff can show 1 to 4 s after the cast while the boss is submerged.
- Read each player's duration off their applications without a hit. Leave out a player with fewer than 3 of them.
- Count an application removed with no tick at its end as undetermined, and leave it out.
- Leave out a second upload of a session another report already holds.
- Count boss pulls with the relic in `CombatantInfo`. Count other fights apart, with the relic read from the
  `CombatantInfo` before and after them.

On the pulls in §Reports this method gives 115, 23 and 6 Insect Swarms by hits, and the same five cap cases.

| Dot          | Hits on it | Applications | Every hit extends | First hit only |
| ------------ | ---------: | -----------: | ----------------: | -------------: |
| Flame Shock  |          1 |          505 |               503 |            503 |
| Flame Shock  |          2 |          271 |               269 |              1 |
| Flame Shock  |  3 or more |           29 |                29 |              0 |
| Insect Swarm |          1 |           37 |                37 |             37 |
| Insect Swarm |          2 |           15 |                15 |              0 |

- Every hit extends: 298 of 300 Flame Shocks and 15 of 15 Insect Swarms with more than one hit end where every hit
  extends them.
- The misses: in `vNnR8chM1YDtWfzP` fight 2, the three Flame Shocks from 00:01:24.581 on take no extension, and the
  three before them do. The player's next `CombatantInfo`, fight 12, lists another relic.
- The other miss: in `At8PJyTQV6jpbdxm` fight 29, a Flame Shock with a hit at 00:01:39.567 ends 38 ms after its tick
  at 9 s. It has the shape of the Kathris application above.
- Fire Nova absorbed: 6 applications took a Fire Nova hit that was fully absorbed. Each ends as if the hit had not
  landed.
- Other fights: 259 of 265 Flame Shocks and 10 of 10 Insect Swarms fit. The 6 that do not end within 20 ms of a tick,
  before the rule's end.
- Undetermined Flame Shocks with a hit: 356 were refreshed, 13 recast, 87 ended at the target's death and 33 were removed
  with no tick. Such removals occur in 3.6% of the totem's applications with a hit, 9.9% of those without one, and 4.8 to
  6.4% without the totem.
- Flame Shock cap: of 580 applications where the cap decides the end, 578 fit 12 s. None fit no cap, and none fit the
  full duration. 502 end before the duration the cast gave.
- Flame Shock cap, 18 s duration: players whose Flame Shock lasts 18 s fit the same 12 s, 9 of 9 on bosses and 24 of
  25 in other fights.
- Insect Swarm cap: 6 applications took a crit within 0.62 s of the cast, and all 6 end where a 14 s cap puts them. None
  fit no cap. Every wearer's Insect Swarm lasts 14 s, so this count cannot tell the full duration from a fixed 14 s.
- The last tick: 707 of 712 Flame Shocks and 37 of 37 Insect Swarms that end between two ticks deal a tick at that end.
  In 663 of the 744 its damage before armor, resistance and crits equals the tick's before it. The rest are 0.925 to
  1.077 times it, for gaps of 0.17 to 2.90 s.
- The last tick, the 5 Flame Shocks without one: all are on the Time-Lost Battalion, where the ticks before the end
  are missing too.
- The last tick, other fights: 209 of 212 Flame Shocks and 6 of 6 Insect Swarms deal it.
- Control: 434 of 442 Flame Shocks with a hit and without the totem keep their duration. 5 of the 8 that do not are in
  `GfMxnY2mDK9VWaJZ` fight 3, whose `CombatantInfo` lists another relic. From 00:03:04.845 on, its Flame Shocks fit the
  totem's rule, and fights 5 and 6 list the totem.
- Control: 352 of 353 Insect Swarms without the idol end at 16 s.
- The bonus time: Broodweaver Arrax, Khalith the Dreadspinner, Stormwraith and Chillhowl take 3 s a hit. So do Elder
  Frostsaber, Deathvenom Spider, Frostsaber, Elder Nightsaber, Elder Shardtooth, Howling Matriarch, Underdusk Frenzy and
  Deepfrost Weaver.
- The bonus time, Druid of the Claw: 39 of 39 applications take 1 s.
- Builds: all 6 Insect Swarm cap cases are in the reports listed before 2026-12-14 18:41 UTC.

### Reports of the second count

Boss fights with the relic on, by report, and other fights in brackets:

- Totem of Elders: `dwYQqx3nJyMCgXzr` 178, 180; `R7DnBPvK6xNXCYTh` 7, 8, 9; `AWZGx6n8kCyJgbY9` 3, 11, 12, 18 (6, 8,
  36); `MTb9ndtYfvxm8FpC` 49; `2wzHDKgbMpNRjVF3` 1, 4; `A6RKZJMHrdCXmpLD` 1, 2, 10, 11, 18, 25, 26, 27 (4, 7);
  `At8PJyTQV6jpbdxm` 4, 11, 17, 18, 29, 30, 31, 35 (6, 8 to 10, 12 to 16, 33); `ag1pZfByFkHx3mrT` 1 to 4;
  `dBP79JvMQwN2YmTR` 44, 45, 56, 57 (49, 54); `RygmLx6j4AbX1zaW` 2, 4, 5, 6, 20 (16); `k23djxn4RYmC9NGb` 60;
  `64yAdKCvtbLM2PxZ` 48; `xYqHjt2VkKR3ChrF` 34, 35; `2yRVhXMCzPN8L7gZ` 17, 19; `4tMJaDkgYpV67ZNB` 1, 3, 14, 15, 20 to 23,
  30 (6, 7, 8, 12, 33); `B3tdjr9ngCP8JDVY` 1, 2; `7LFbzfrwjtKRkm6n` 7, 14 to 17, 19, 20, 21, 25, 27, 28, 29, 36, 37 (9
  to 11, 13, 30, 32, 34, 35); `GfMxnY2mDK9VWaJZ` 5, 6; `9gvCcp1hyd7JWPKq` 4, 8, 15 (10, 11, 12, 17, 18, 20, 22, 31, 32,
  33); `AkPX4xJK8adtNWZF` 1, 18, 19, 25, 35, 36, 42 (3, 4, 5, 13, 21, 22, 37, 38, 39, 41, 45 to 48, 50, 51);
  `crknHywhDFNbqz61` 3, 4, 5, 23 to 29, 32 to 36, 38 to 41 (7, 8, 12, 13, 16, 17, 19, 20, 22); `mgCxnwpXAzc6NZ4q` 12,
  13, 20, 21, 22, 31, 33, 44, 45, 52, 54 (2, 4, 5, 6, 8, 9, 11, 17, 18, 23, 25, 27, 29, 34, 35, 36, 46 to 50);
  `1ZrCpj8mtzFQdaMX` 43, 44, 52; `TwtNFr7DH1PnJAZW` (46, 47); `pLAkyh2qWdtgDJfB` 125, 130; `7qkQVhCGg9pKMwmn` 30;
  `CAdmjk9NhP3wb2Dp` 36, 42, 43 (39); `PmQnVkLryMGc1HWd` 1, 2, 11, 12, 15, 16, 18, 24, 25, 26, 31, 43, 44 (4, 5, 7,
  21, 28, 30, 32, 33, 34, 37); `AC6pkqtNRfnFmjBP` 1; `vMPc4dQJKZmfjtDC` 16, 18, 19, 27, 28, 30, 39, 40 (22, 23, 24, 26,
  32, 33, 35); `NzRqrfmgb1vh4yX9` 1, 2, 9, 10, 11, 16, 17, 19, 20 (4 to 8); `Z3qvKw2NRrJ8bXtY` (38, 39, 52, 55);
  `2FYALxVBqHJgWzXZ` 36 to 41; `FTXvyJYgMNw4PG9B` 28; `2KQWDPf3B791MLqC` (10); `vNnR8chM1YDtWfzP` 1, 2;
  `Kby46YMfkazndJ8D` 13, 23, 24, 25 (18, 22); `LXbd3nYrKtxRpHfT` 50, 53, 54, 55, 71, 72 (58, 62, 68);
  `HFGhJ2QqYf7xpTyP` 34, 35; `Y6FHD8fjzV9akwB2` 27, 31 (28); `dAbFXMJ2nPhYcamw` 11, 12, 13 (10); `RG8ZCMvjJrk1L7YN` 67;
  `kBmAdQFH6jLfTY8K` 32, 55, 58; `Bh1LfMVZ8HTFAYDP` 42, 43, 44, 53 to 56; `7fjvzykDdJQ8gqch` 2, 3, 11, 18, 30, 34, 44
  (23, 25, 26, 27, 36, 37, 38, 40, 41); `qLFGKR4Acw7TPMYQ` 45; `qFQYL6Hxar7CNKkM` 33, 36, 37, 47, 49 (40, 42);
  `fLnKtmvG71bhFDpH` 8, 10, 18 to 22, 27, 29, 31, 37 to 40, 42 (13, 15, 25, 34); `KchRD9GprjT86zaV` 1;
  `JxR3kFND4gvLMz7y` 4, 5, 6, 21, 22, 27, 28, 29, 35, 37, 44 to 47, 61, 62, 63 (13, 16, 18, 19, 20, 41, 43, 50, 56,
  59); `Pd9ctVANKTm8CBj4` 4, 5, 6, 9; `bhcgBD9Lm12HPKZF` (35); `yRHM1kXVAdZLJ9av` 17 to 20, 33 (24, 25, 29, 31);
  `zHKq9aZ8CQ1YRPLk` 2, 13, 16, 17, 19, 20, 22, 23, 25, 26, 27, 34 to 37, 48, 52 (4, 5, 7 to 12, 29 to 33, 41, 42, 43,
  45, 46); `6FM9cYarbDG4kV1p` 1
- Idol of the Wild Court: `4NRjnmbDyQgcLXfY` 3; `9m4tBba6j3AcdvVh` 123, 124; `FjZnqbx3DwcHV1Y8` 4, 12, 17, 25, 34 (6,
  9, 16, 22, 24, 29, 30); `KLX7TCd3GpMYc1FH` 39; `MxjvDRJ86cz27A3K` 41, 43, 45, 46, 48; `ywRHzmZ6N1pgb7CX` 39
