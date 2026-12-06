# EV-0260: Cenarion Hold's quest rewards are worn in Forever

- Claim: Cenarion Hold's own quests in Silithus are open: Forever players wear 21 of the 23 items they reward and
  none of the rewards of the war effort's Battlegear quests, Treasure of the Timeless One, The Perfect Poison or A
  Humble Offering, nor the Abyssal Council lords' drops Elemental Focus Band and Wavefront Necklace.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), every public report from 2026-10-08 to 2026-12-05,
  79,515 reports; the reports that hold each item are counted in the table
- Game build: every build live from 2026-10-08 to 2026-12-05, by report date; the first sighting (2026-11-12 07:14
  UTC) ran 1.60.1.70888 and the last reports 1.60.1.71309. The claim needs no hotfix state.
- Date: 2026-11-12 to 2026-12-05
- Pull request: #1414

## Method

Each report's CombatantInfo lists the gear every player wore at each fight's start. A player is a character name,
counted once per item however many fights or reports show it. A report counts once per item.

| Item   | Name                           | Quest                            | Players | Reports | First seen (UTC) |
| ------ | ------------------------------ | -------------------------------- | ------: | ------: | ---------------- |
| 287076 | Noggle's Razorblade            | Noggle's Lost Satchel            |     117 |     146 | 2026-11-12 07:14 |
| 20646  | Sandstrider's Mark             | Wanted - Deathclasp              |      15 |      15 | 2026-11-15 01:13 |
| 20647  | Black Crystal Dagger           | Wanted - Deathclasp              |      33 |      40 | 2026-11-17 17:30 |
| 20649  | Sunprism Pendant               | Vyral the Vile                   |      68 |      80 | 2026-11-15 09:04 |
| 20650  | Desert Wind Gauntlets          | Vyral the Vile                   |       9 |      14 | 2026-11-18 01:42 |
| 20723  | Brann's Trusty Pick            | Brann Bronzebeard's Lost Letter  |      17 |      20 | 2026-11-19 23:20 |
| 20724  | Corrupted Blackwood Staff      | Into The Maw of Madness          |       7 |       7 | 2026-11-19 14:18 |
| 20699  | Cenarion Reservist's Legplates | Armaments of War (warrior)       |       1 |       3 | 2026-11-21 20:35 |
| 20710  | Crystal Encrusted Greaves      | Armaments of War (warrior)       |       5 |      19 | 2026-11-21 20:35 |
| 20700  | Cenarion Reservist's Legplates | Armaments of War (paladin)       |       1 |       1 | 2026-12-05 07:05 |
| 20711  | Crystal Lined Greaves          | Armaments of War (paladin)       |       7 |       9 | 2026-11-29 16:02 |
| 20702  | Cenarion Reservist's Legguards | Armaments of War (hunter)        |       1 |       1 | 2026-11-28 01:28 |
| 20713  | Desertstalkers's Gauntlets     | Armaments of War (hunter)        |       4 |       4 | 2026-11-28 01:28 |
| 20703  | Cenarion Reservist's Leggings  | Armaments of War (rogue)         |       0 |       0 |                  |
| 20715  | Dunestalker's Boots            | Armaments of War (rogue)         |       5 |       5 | 2026-11-30 08:34 |
| 20707  | Cenarion Reservist's Pants     | Armaments of War (priest)        |       2 |       2 | 2026-11-28 11:43 |
| 20717  | Desert Bloom Gloves            | Armaments of War (priest)        |      67 |     138 | 2026-11-21 08:12 |
| 20701  | Cenarion Reservist's Legguards | Armaments of War (shaman)        |       2 |       2 | 2026-11-27 14:33 |
| 20712  | Wastewalker's Gauntlets        | Armaments of War (shaman)        |       2 |       2 | 2026-12-04 02:55 |
| 20705  | Cenarion Reservist's Pants     | Armaments of War (mage, warlock) |       3 |       5 | 2026-11-29 12:38 |
| 20716  | Sandworm Skin Gloves           | Armaments of War (mage, warlock) |      38 |      43 | 2026-11-25 17:25 |
| 20704  | Cenarion Reservist's Leggings  | Armaments of War (druid)         |       0 |       0 |                  |
| 20714  | Sandstorm Boots                | Armaments of War (druid)         |       2 |       2 | 2026-12-03 10:50 |

No report shows any of these items:

- 21178 to 21190 (the four Battlegear quests).
- 21520 to 21523 (Treasure of the Timeless One).
- 22347, 22348 and 22377 to 22380 (The Perfect Poison).
- 22725 (A Humble Offering).
- 20682 (Elemental Focus Band).
- 20685 (Wavefront Necklace).
