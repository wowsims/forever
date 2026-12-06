# EV-0258: Six Season of Discovery item ids are worn in Forever

- Claim: Greater Mystic Wand (217287), Infernal Lasso (219345), Moonsight Rifle (217314), Invoker's Mantle (215365),
  Invoker's Cord (215366) and Phoenix Bindings (210781) are live in Forever: Forever players wear them under these
  ids, and players of every class wear Infernal Lasso.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every public report from 2026-10-08 to 2026-12-04,
  76,335 reports; the reports that hold each item are counted in the table
- Game build: every build live from 2026-10-08 to 2026-12-04, by report date; the first sighting (2026-11-06 17:07
  UTC) ran 1.60.1.70790 and the last reports 1.60.1.71139. The claim needs no hotfix state.
- Date: 2026-11-06 to 2026-12-04
- Pull request: #1393

## Method

Each report's CombatantInfo lists the gear every player wore at each fight's start. Count a player by character
name, once per item however many fights or reports show it. Count a report once per item. No other id in
`ItemDenyList` shows in any report's gear. The ability lists of 257 reports hold Infernal Lasso's on-use
spell, 443265. Infernal Lasso's wearers are of all nine classes:

- Paladin 68
- Mage 65
- Druid 56
- Priest 51
- Warlock 42
- Shaman 41
- Rogue 10
- Hunter 7
- Warrior 3

| Item   | Name                | Players | Reports | First seen (UTC) |
| ------ | ------------------- | ------: | ------: | ---------------- |
| 217287 | Greater Mystic Wand |     644 |     834 | 2026-11-06 17:07 |
| 219345 | Infernal Lasso      |     343 |     450 | 2026-11-11 00:31 |
| 217314 | Moonsight Rifle     |     213 |     242 | 2026-11-07 19:48 |
| 215365 | Invoker's Mantle    |     187 |     221 | 2026-11-10 15:52 |
| 215366 | Invoker's Cord      |     121 |     157 | 2026-11-13 17:48 |
| 210781 | Phoenix Bindings    |      72 |      88 | 2026-11-14 19:05 |
