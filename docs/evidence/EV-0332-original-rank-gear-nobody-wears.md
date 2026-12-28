# EV-0332: The original rank gear nobody wears

- Claim: no player wears the original PvP rank gear (Grand Marshal's, High Warlord's and the other ranks' items), while
  its "Premier" versions are worn throughout.
- Sources: Warcraft Logs (forever.warcraftlogs.com), every public report of the local index that ended from 2026-12-14
  21:17 to 2026-12-21 18:43 UTC, 100,686 reports
- Game build: 1.60.1.71346 to 1.60.1.71542 by report start: 71346 in 1,543 reports, 71427 in 49,565 and 71542 in
  49,578. 71427 is dated from 2026-12-14 18:41 UTC and 71542 from 2026-12-18 00:58 UTC. The hotfixes are those live on
  each report's date. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-14 to 2026-12-21
- Pull request: #1769

Take the items QuestieDB lists under the seven PvP quartermasters whose name does not start with "Premier": 276 of
them. Look each one up in the gear the reports' `CombatantInfo` events list for each player. 100,572 of the reports list
gear. Count the "Premier" items the same way, once for each player, item and report.

| Gear                | Items | Times worn |
| ------------------- | ----: | ---------: |
| Original rank gear  |   276 |          0 |
| "Premier" rank gear |   538 |    442,096 |

- Original rank gear: none of the 276 items is on any player.
- Vendors: the count does not show what a vendor sells. AllTheThings lists the originals as not in Forever.
