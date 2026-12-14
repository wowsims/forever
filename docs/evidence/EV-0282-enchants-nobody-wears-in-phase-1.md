# EV-0282: Enchants nobody wears in phase 1

- Claim: No Forever player is seen with the 22 enchants of the first table: seven Ahn'Qiraj glove and cloak enchants,
  Winter's Might, Arcanum of Binding and 13 enchants of Forever's enchant items, nine of them with no source.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), the 400 public reports with at least five players that
  ended from 2026-12-09 09:19 to 12:31 UTC; for the procs, 102,025 public reports from 2026-10-08 to 2026-12-09
- Game build: by report date, 1.60.1.71309 until 2026-12-09 00:58 UTC and 1.60.1.71346 after it; the procs, every build
  live from 2026-10-08 to 2026-12-09. The claim needs no hotfix state.
- Date: 2026-12-08 20:13 to 2026-12-09 12:31 UTC; the procs, 2026-10-08 to 2026-12-09
- Pull request: #1493

## Worn enchants

Read the permanent enchant of every gear slot from each report's CombatantInfo. Count a player once per report and
enchant, however many fights show it. 382 of the 400 reports hold CombatantInfo, with 3,055 players counted this way.

| Effect | Enchant            | Slot      | Players |
| ------ | ------------------ | --------- | ------: |
| 910    | Stealth            | Cloak     |       0 |
| 2622   | Dodge              | Cloak     |       0 |
| 2564   | Superior Agility   | Gloves    |       0 |
| 2614   | Shadow Power       | Gloves    |       0 |
| 2615   | Frost Power        | Gloves    |       0 |
| 2616   | Fire Power         | Gloves    |       0 |
| 2617   | Healing Power      | Gloves    |       0 |
| 2443   | Winter's Might     | Weapon    |       0 |
| 7210   | Dismantle          | Weapon    |       0 |
| 7940   | Grand Crusader     | Weapon    |       0 |
| 7942   | Grand Sorcerer     | Weapon    |       0 |
| 7941   | Grand Arcanist     | 2H weapon |       0 |
| 7943   | Grand Inquisitor   | 2H weapon |       0 |
| 7223   | Retricutioner      | Chest     |       0 |
| 7645   | Living Stats       | Chest     |       0 |
| 7655   | Spell Power        | Bracer    |       0 |
| 7659   | Superior Intellect | Off-hand  |       0 |
| 7660   | Excellent Spirit   | Off-hand  |       0 |
| 7603   | Law of Nature      | Shield    |       0 |
| 7663   | Excellent Stamina  | Shield    |       0 |
| 7664   | Critical Strike    | Shield    |       0 |
| 8726   | Arcanum of Binding | any       |       0 |

- Enchant Bracer - Agility: the count cannot tell it apart. Its effect 7656 is also Superior Agility's, a Stratholme
  drop, and 166 players wear the effect on their bracers.
- Superior Agility on gloves: its effect 2564 shows on weapons alone, where it is Enchant Weapon - Agility.
- Other enchants on the same slots: 256 players wear Greater Agility on their gloves, 114 wear Wisdom on the off-hand
  and 56 wear Greater Stamina on the shield.
- Superior Intellect and Excellent Spirit on the off-hand, Excellent Stamina and Critical Strike on the shield: no
  player wore them in these reports, yet the quest Dust to Dust (96422) offers their formulas (274391, 274392, 274395
  and 274400). So they are phase 1.
- Lotus Claw: 11 players wear it, so it is to be had although it has no source.

## Procs

Look up the spells the weapon enchants trigger, and Retricutioner's damage shield, in the ability list of every report.

| Spell   | Name                  | Enchant          | Reports |
| ------- | --------------------- | ---------------- | ------: |
| 439164  | Dismantle             | Dismantle        |       0 |
| 1231124 | Righteous Strength    | Grand Crusader   |       0 |
| 1231138 | Righteous Fire        | Grand Arcanist   |       0 |
| 1231162 | Righteous Blasting    | Grand Sorcerer   |       0 |
| 1232169 | Righteous Inquisition | Grand Inquisitor |       0 |
| 435901  | Retricutioner         | Retricutioner    |       0 |

- Holy Strength (20007), Crusader's proc, shows in 29,467 of the same reports.
