# EV-0338: Proc rate of Quel'Shalla, the Perfect Darkness

- Claim: Quel'Shalla, the Perfect Darkness (item 276786) procs 1309318 at about 2 per minute on its own weapon speed, in
  either hand. One player's hits give the rate, and the logs do not tell it from a flat chance per hit.
- Sources: Warcraft Logs (forever.warcraftlogs.com), one warrior: cv8XBa3bjd17yKJn fights 1 to 99, KxfcwMb2LVjGTH3D
  fights 170 to 173
- Game build: 1.60.1.71619, by the reports' region and start time. The reports are another player's, so the hotfix they
  ran on is not recorded
- Date: 2026-12-23 to 2026-12-24
- Pull request: #PRNUM

The game files state no rate. Fights 123 to 168 of KxfcwMb2LVjGTH3D are the same pulls as fights 1 to 46 of
cv8XBa3bjd17yKJn, so the count takes them once.

The warrior moves the sword between hands. The count therefore has four parts, each with one hand and one other weapon.
The gear snapshots show the weapons. Fights 47 to 53 come before their part's first snapshot, and the off-hand part
starts there because Deathbringer's own proc shows in each of its fights but 49.

1. Count every apply and refresh of 1309318 on the warrior as a proc.
2. Count the landed white swings of the sword's hand, split by swing timing, and the melee abilities of that hand. For
   the main hand, add the Windfury Totem hits and the landings that deal no damage, such as Sunder Armor.
3. Leave out Execute and the 13 procs beside it.
4. Take the rate as the procs over the sum of each hit's weapon speed over 60.

The intervals are 95% Poisson intervals. They hold the chance of the rolls and no spread between players.

| Sword in  | Other weapon         | Fights                      | Procs |  Hits |               PPM |
| --------- | -------------------- | --------------------------- | ----: | ----: | ----------------: |
| Off hand  | Persuader (22384)    | cv8XBa3bjd17yKJn 1 to 39    |    94 | 1,149 | 1.96 [1.59, 2.40] |
| Main hand | Persuader (22384)    | cv8XBa3bjd17yKJn 40 to 46   |    94 | 1,140 | 1.98 [1.60, 2.42] |
| Off hand  | Deathbringer (17068) | cv8XBa3bjd17yKJn 47 to 99   |   163 | 1,718 | 2.28 [1.94, 2.66] |
| Main hand | Persuader (22384)    | KxfcwMb2LVjGTH3D 170 to 173 |    44 |   626 | 1.69 [1.23, 2.26] |
| Both      |                      | all of them                 |   395 | 4,633 | 2.05 [1.85, 2.26] |

- Hands: the main hand reads 1.88 [1.58, 2.22] on 138 procs and the off hand 2.15 [1.90, 2.43] on 257.
- Hand split: splitting the white swings by damage gives 2.03 in all.
- Lone white swings: 87 procs on 1,370 swings with no other event of the warrior beside them give 1.52. The warrior always
  holds two weapons, and a swing with the wrong hand's label lowers this rate. No log shows the sword with an empty off
  hand.
- Rate or chance: open. The sword's speed is 2.5 s in every hit, so a flat chance of 8.5% [7.8, 9.4] fits as well.
