# EV-0284: Two quest relics below item level 40 are worn in raids

- Claim: Level 60 shamans wear Totem of Charged Flames (263412, item level 10) and level 60 druids wear Idol of
  Shifting Tides (263411, item level 16) in raids. Nobody wears Mark of Urs'endris (263435, item level 10).
- Sources: Warcraft Logs (forever.warcraftlogs.com), every public report of zone 3000 from 2026-11-05 to 2026-12-10,
  107,583 reports, and of the raid zones 3001 to 3006 from 2026-12-09 to 2026-12-10, 5,074 reports; the reports that
  hold each item are counted in the tables
- Game build: every build live from 2026-11-05 to 2026-12-10, by report date; the last reports ran 1.60.1.71346. The
  claim needs no hotfix state.
- Date: 2026-11-05 to 2026-12-10
- Pull request: #1507

## Method

Each report's CombatantInfo lists the gear every player wore at each fight's start. Count a player by character name,
once per item however many fights or reports show it. Count a report once per item. A log states no player level. The
claim takes the players of the raid zone reports as level 60. For the share, take the item in the ranged slot of every
shaman and druid in the raid zone reports.

| Item   | Name                    | Zones        | Players | Reports | First seen (UTC) |
| ------ | ----------------------- | ------------ | ------: | ------: | ---------------- |
| 263412 | Totem of Charged Flames | 3000         |  33,574 |  42,850 | 2026-11-05 14:37 |
| 263412 | Totem of Charged Flames | 3001 to 3006 |   1,266 |   1,675 | 2026-12-09 10:43 |
| 263411 | Idol of Shifting Tides  | 3000         |  35,208 |  46,210 | 2026-11-05 18:13 |
| 263411 | Idol of Shifting Tides  | 3001 to 3006 |   1,852 |   2,170 | 2026-12-09 13:48 |
| 263435 | Mark of Urs'endris      | all          |       0 |       0 | never            |

The ranged slot items most worn in the raid zone reports, by players:

| Class  | Players with an item | First         | Second        | Third         |
| ------ | -------------------: | ------------- | ------------- | ------------- |
| Shaman |                7,953 | 22395, 1,697  | 23200, 1,646  | 263412, 1,266 |
| Druid  |                8,600 | 272429, 2,208 | 263411, 1,852 | 23198, 1,625  |

- Totem of Charged Flames: 1,266 of the 7,953 shamans in the raid zone reports wear it, the third most worn of the 14
  items in that slot.
- Idol of Shifting Tides: 1,852 of the 8,600 druids in the raid zone reports wear it, the second most worn of the 13
  items in that slot.
- Mark of Urs'endris: no report's gear holds it.
