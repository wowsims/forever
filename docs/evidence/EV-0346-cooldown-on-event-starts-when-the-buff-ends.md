# EV-0346: A spell with Cooldown On Event starts its cooldown when its buff ends

- Claim: A spell with `Attributes[0]` 0x2000000 (Cooldown On Event) starts its cooldown when its buff ends or is used up,
  and it is not cast again while the buff is up.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), every report on disk in which a player casts one
  of the spells below twice: 5,715 reports, duplicate uploads left out
- Game build: 1.60.1.70790 to 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran
  is not recorded
- Date: 2026-11-05 to 2026-12-23
- Pull request: #1851

## Method

1. Take each player's own casts of the spell and the removals of its buff from that player. Count an event logged twice
   once. Combustion's cast is not logged, so take the apply of its crit buff 28682 for the cast and the removal of 28682
   for the end.
2. Pair each cast with the end of its buff and with the player's next cast of the spell.
3. For Cold Blood, leave out a pair with a Preparation cast between the two casts.
4. Measure the time from the end of the buff to the next cast. Read the pairs whose buff was up for 3 s or more. A buff
   used at once ends too close to its cast to tell the two starts apart.

## Count

- Runs: the players of each report. A player in two reports counts twice.
- Buff up 3 s: the recasts after a buff that was up that long.
- Within 10 s: those of them made in the first 10 s after the cooldown, counted from the end of the buff.
- Too soon: of all recasts, those a full cooldown after the cast and less than one after the end of the buff. A cooldown
  that starts at the cast allows them.

| Spell                            | Cooldown | Recasts |  Runs | Buff up 3 s | Within 10 s | Earliest after the end | Too soon |
| -------------------------------- | -------: | ------: | ----: | ----------: | ----------: | ---------------------: | -------: |
| Cold Blood 14177                 |    180 s |  24,604 | 1,987 |       1,123 |         135 |               115.27 s |        1 |
| Divine Favor 20216               |    120 s |   7,863 |   393 |       2,161 |         449 |               119.44 s |        1 |
| Amplify Curse 18288              |    180 s |   4,645 |   338 |         552 |          48 |               179.97 s |        0 |
| Inner Focus 14751                |    180 s |   4,333 |   374 |       2,209 |         195 |               179.99 s |        0 |
| Presence of Mind 12043           |    180 s |   3,904 |   350 |         223 |          13 |               180.66 s |        0 |
| Combustion 11129                 |    180 s |     725 |    69 |         714 |          87 |               179.98 s |        0 |
| Nature's Swiftness 17116, druid  |    180 s |   1,861 |   195 |         148 |           6 |               181.61 s |        0 |
| Nature's Swiftness 16188, shaman |    180 s |   1,353 |   164 |          71 |           6 |               181.03 s |        0 |
| Prowl 5215, 6783 and 9913        |     10 s |   7,892 |   478 |       6,552 |         737 |                 9.98 s |        0 |
| Shadowform 15473                 |    1.5 s |     188 |    65 |         182 |          51 |                 1.42 s |        0 |

- The two recasts too soon: the Cold Blood is 0.2 s early and the Divine Favor 0.6 s. That Divine Favor's report also
  logs a recast 118.6 s after the cast before it, so its times are off by more than that.
- Cold Blood: four more recasts come sooner than 180 s after the cast before them, 81 s to 178.6 s. Neither start allows
  them. A Preparation the log lacks would explain the two shortest. One of the four is the row's earliest, 115.27 s after
  the end and 129.9 s after the cast. The next recast after a buff held for 3 s came at 179.98 s.
- Cold Blood under Preparation: 13 buffs were up while Preparation was cast. The next cast came 193 s or more after the
  buff ended.
- A cast while the buff is up: it would log a refresh of the buff. No spell in the table logs one. Stealth logs 42, whose
  cause was not looked into.
- Pairs left out: 135 recasts, Stealth's aside, have no end of the buff logged between the two casts. None of them logs
  a refresh of the buff either.
- Stealth 1784 to 1787: Camouflage takes up to 6 s off its 10 s. After 88,158 buffs that were up for 3 s or more, the
  earliest recast came 3.85 s after the end. That is the 4 s of a rogue with every point in it.
- Arcanite Dragonling 19804: it has the attribute and no use in the reports. Its spell states the 60 s cooldown of
  category 94 beside its own hour, and the item states the same two. No log shows when that category comes back.
- Category cooldowns: Presence of Mind, Combustion, Stealth, Prowl and Shadowform state no cooldown but their category's.
  It starts at the end of the buff on each of them.

The scripts are `extract.py`, `extract_combustion.py` and `count.py` in `requests/forever-cooldown-on-event-1228` in the log
parser's folder.
