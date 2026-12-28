# EV-0338: Proc rate of Quel'Shalla, the Perfect Darkness

- Claim: Quel'Shalla, the Perfect Darkness (item 276786) procs 1309318 at about 2 per minute on its own weapon speed in
  either hand, though one player's logs do not tell it from a flat chance per hit.
- Sources: Warcraft Logs (forever.warcraftlogs.com), one warrior: cv8XBa3bjd17yKJn fights 1 to 99, KxfcwMb2LVjGTH3D
  fights 170 to 173
- Game build: 1.60.1.71619, by the reports' region and start time. The reports are another player's, so the hotfix they
  ran on is not recorded
- Date: 2026-12-23 to 2026-12-24
- Pull request: #1812

The game files state no rate. Fights 123 to 168 of KxfcwMb2LVjGTH3D are the same pulls as fights 1 to 46 of
cv8XBa3bjd17yKJn, so the count takes them once.

The warrior moves the sword between hands. The count therefore has four parts, each with one hand and one other weapon.
The gear snapshots show the weapons. Two parts start before their first snapshot. In fights 47 to 53 Deathbringer's own
proc shows in every fight but 49. None of the 22 lone main-hand abilities there procs the sword, so it is in the off
hand. In fights 170 to 172, 4 of 43 lone main-hand abilities do, so it is in the main hand.

1. Count every apply and refresh of 1309318 on the warrior as a proc.
2. Count the landed white swings of the sword's hand and the melee abilities of that hand. Whirlwind's off-hand hit
   (462891) is the off hand's. For the main hand, add the Windfury Totem hits and the landings that deal no damage, such
   as Sunder Armor.
3. Split the white swings by hand on `unmitigatedAmount`, with normal, critical and glancing hits each cut apart. Do not
   split them by swing timing. Heroic Strike and Cleave replace main-hand swings and break its rhythm.
4. Leave out Execute, and the 13 procs and 45 hits beside it.
5. Take the rate as the procs over the sum of each hit's weapon speed over 60.

The intervals are 95% Poisson intervals. They hold the chance of the rolls and no spread between players.

| Sword in  | Other weapon         | Fights                      | Procs |  Hits |               PPM |
| --------- | -------------------- | --------------------------- | ----: | ----: | ----------------: |
| Off hand  | Persuader (22384)    | cv8XBa3bjd17yKJn 1 to 39    |    94 | 1,253 | 1.80 [1.45, 2.20] |
| Main hand | Persuader (22384)    | cv8XBa3bjd17yKJn 40 to 46   |    94 | 1,063 | 2.12 [1.71, 2.60] |
| Off hand  | Deathbringer (17068) | cv8XBa3bjd17yKJn 47 to 99   |   163 | 1,808 | 2.16 [1.84, 2.52] |
| Main hand | Persuader (22384)    | KxfcwMb2LVjGTH3D 170 to 173 |    44 |   580 | 1.82 [1.32, 2.44] |
| Both      |                      | all of them                 |   395 | 4,704 | 2.02 [1.82, 2.22] |

- Hands: the main hand reads 2.02 [1.69, 2.38] on 138 procs and the off hand 2.02 [1.78, 2.28] on 257.
- Hand split: with the sword in the main hand, 13 of 183 lone white swings labelled its own proc it, and 1 of 312
  labelled the other hand's. With the sword in the off hand the counts are 89 of 1,154 and 10 of 452.
- Lone white swings: 102 procs on 1,337 swings of the sword's hand give 1.83 [1.52, 2.20]. No log shows the sword with
  an empty off hand.
- Rate or chance: open. The sword's speed is 2.5 s in every hit, so a flat chance of 8.4% [7.6, 9.3] fits as well.
