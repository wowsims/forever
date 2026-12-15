# EV-0101: A weapon percent scales a strike's flat damage

- Claim: the weapon percent of a weapon strike scales its flat weapon-damage roll too, so Holy Strike rank 1's 12 ± 1.5
  at 25% shows as 2 to 4, and Mortal Strike rank 4's flat 160 at 150% deals 240.
- Sources: in-game tooltips for Holy Strike; Warcraft Logs (forever.warcraftlogs.com) for Mortal Strike, the reports
  listed in its table
- Game build: Holy Strike's tooltips not recorded; the Mortal Strike logs 1.60.1.71427, before and after hotfix push
  115073, which set Mortal Strike to 150% weapon damage
- Date: Mortal Strike logs 2026-12-11 to 2026-12-15
- Pull request: #161, #1626

## Holy Strike's tooltip

Holy Strike's tooltip reads "25% weapon damage plus an additional 2 to 4 as Holy damage" for rank 1 at level 20. Rank 3
at level 20 confirms it. Its flat 19 ± 2.375 rounds to 17 to 21, and at 32% the tooltip reads 5 to 7. Tooltips from
another source round differently and do not match these in-game values. The pull request follows the game.

| Reading                      | Flat roll                    | Weapon percent | In-game tooltip |
| ---------------------------- | ---------------------------- | -------------- | --------------- |
| Holy Strike rank 1, level 20 | 12 ± 1.5                     | 25%            | 2 to 4          |
| Holy Strike rank 3, level 20 | 19 ± 2.375, rounded 17 to 21 | 32%            | 5 to 7          |

## Mortal Strike's damage

Mortal Strike rank 4 (21553) states a normalized weapon strike plus 160. Hotfix push 115073 added a 150% weapon damage
effect. If the percent scales the flat bonus, a hit deals 1.5 × (normalized weapon damage + 160), a flat 240; if not,
1.5 × normalized weapon damage + 160.

Take each warrior with one two-hander and no weapon enchant that adds damage, and their normal hits only: no crit,
glancing blow, block or partial resist, read before armor. A sharpening stone's or weightstone's +8 counts in the
weapon's average. The attack power the log shows holds the main-hand weapon at its normalized speed, so the true attack
power is the logged one less floor(14 × average weapon damage ÷ 3.3). Take it from the warrior's nearest own cast.

In each fight, the warrior's white swings give the multiplier M they share with Mortal Strike, from the average weapon
damage plus true attack power × speed ÷ 14. Each Mortal Strike hit then gives the flat bonus F = hit ÷ M − k × (average
weapon damage + true attack power × 3.3 ÷ 14), with k = 1 before the hotfix and 1.5 after. The three reports after it
are US raids of 2026-12-15 logged once the hotfix had reached their realm (EV-0304).

| Report           | Warrior's weapon                           | Hotfix | White swings | Mortal Strikes | F         |
| ---------------- | ------------------------------------------ | ------ | ------------ | -------------- | --------- |
| 1wp3ZP6M9Qgz2TLR | The Unstoppable Force (Sanada Okitsugu)    | before | 166          | 119            | 162 ± 3   |
| gy9bha2nTz38AmGY | The Unstoppable Force (Sanada Okitsugu)    | before | 83           | 63             | 165 ± 8   |
| X4mrJ8gCqdZK1GhT | Hammer of Thundering Hooves (Swft Warrior) | before | 77           | 53             | 169 ± 3   |
| y7mg6axnt3RwZd2K | The Unstoppable Force                      | before | 102          | 35             | 169 ± 7   |
| y7mg6axnt3RwZd2K | Destiny                                    | before | 27           | 26             | 180 ± 7   |
| LpcaVJq87dRjtChX | Destiny                                    | before | 268          | 98             | 157 ± 3   |
| 71xVQbBwD4nfhP8Y | Destiny                                    | before | 65           | 40             | 164 ± 5   |
| gTAM1crtpCfyv2jb | The Unstoppable Force                      | before | 83           | 38             | 168 ± 7   |
| gTAM1crtpCfyv2jb | Destiny                                    | before | 115          | 68             | 149 ± 5   |
| VHQ6A7DcWGRPXMKr | The Unstoppable Force (Sanada Okitsugu)    | after  | 142          | 80             | 247 ± 5   |
| KG1na4cBHdmNYxqT | Hammer of Thundering Hooves (Swft Warrior) | after  | 38           | 32             | 229 ± 6   |
| hPYCLQKZ9DVvGcN6 | Blackblade of Shahram                      | after  | 18           | 9              | 407 ± 103 |

Before the hotfix the flat bonus reads 163 ± 1, weighted over the nine warriors, against the row's 160. After it, it
reads 239 ± 4 over three warriors, against 240 if the percent scales the flat bonus and 160 if it does not. Sanada
Okitsugu and Swft Warrior each gain about 80 across the hotfix with the same weapon. The nine warriors before it scatter
by about 10 around 160, which bounds the error of taking attack power from the nearest cast.

Q7MPyX3B2b48apqD logs the same raid as 71xVQbBwD4nfhP8Y and counts once. Its fights and those of 71xVQbBwD4nfhP8Y with
temporary enchant 14 are left out, since it may add weapon damage.
