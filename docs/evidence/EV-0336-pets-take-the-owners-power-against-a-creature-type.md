# EV-0336: Pets take the owner's power against a creature type

- Claim: a hawk and a tamed hunter pet take the same share of the owner's attack power against a creature type as of its
  plain attack power, and a demon takes a tenth of the warlock's spell damage against one as spell damage. EU realms have
  this. US, Korean and Taiwanese realms do not have it yet. The demon's attack power share is not settled (§Swings).
- Sources: Warcraft Logs (forever.warcraftlogs.com), 399 Hyjal Summit reports that hold a pet with hits on both kinds of
  boss, from 2026-12-19 to 2026-12-24
- Game build: 1.60.1.71542 and 1.60.1.71619 by report date; the four scaling spells state the effects from hotfix push
  115243, first seen on 2026-12-23 at 01:15 UTC. Whether each player relogged is not recorded
- Date: 2026-12-19 to 2026-12-24 07:26 UTC
- Pull request: #PRNUM

## Method

Take owners who wear items with a bonus against Undead on the undead bosses: 78 attack power or more for a hunter (Seal of
the Dawn), 46 spell damage or more for a warlock (Rune of the Dawn). Take their pets' normal, unblocked hits before
armor on level 63 bosses only: Gharalis and Kathris (Undead) against bosses of other types. Leave out the Council of
Thorns, whose fight raises damage, and every lower level target, on which a hit reads lower.

Compare hits of one pet at one logged attack power and one set of logged buffs. The logged attack power leaves out the
bonus. A swing is a uniform roll and a bonus moves both ends of it alike, so the shift is the middle of the range on the
undead bosses less the middle on the others. Cut the hits further above the lowest one than the roll is wide
(33% for a tamed pet, 17% for a hawk, 35% for a demon) and drop a group whose shift is above 8%. Turn the shift into attack power with the
swing's own size and its logged attack power. The controls are the pets of owners without such an item, and wearers' pets
from before the push.

Lash of Pain (11780) does not roll and gains 0.5 damage a point of the demon's spell damage. Take each demon's hit on the
undead bosses less its hit on the others. Leave out a demon whose hits on one side sit on more than one level.

## Swings

The share is the attack power gained over the owner's bonus. The intervals are 95%, bootstrapped over the pets.

| Pet   | Owners                      | Pets | Undead hits | Attack power gained  | Share                 |
| ----- | --------------------------- | ---- | ----------- | -------------------- | --------------------- |
| Hawk  | EU, wearing it              | 37   | 1,495       | +70.2 (61.5 to 79.1) | 0.88 (0.77 to 0.99)   |
| Hawk  | US, KR and TW, wearing it   | 44   | 1,541       | -2.3 (-6.6 to 2.1)   | -0.03 (-0.08 to 0.03) |
| Hawk  | before the push, wearing it | 8    | 240         | +2.8 (-15.2 to 20.4) | 0.04 (-0.20 to 0.26)  |
| Hawk  | EU, without                 | 13   | 459         | -3.5 (-10.5 to 4.3)  |                       |
| Tamed | EU, wearing it              | 72   | 3,401       | +5.7 (3.4 to 8.2)    | 0.07 (0.04 to 0.10)   |
| Tamed | US, KR and TW, wearing it   | 5    | 429         | +0.5 (-3.1 to 5.6)   | 0.01 (-0.04 to 0.07)  |
| Tamed | before the push, wearing it | 11   | 661         | -2.4 (-7.0 to 2.8)   | -0.03 (-0.09 to 0.04) |
| Tamed | EU, without                 | 36   | 1,661       | -0.5 (-5.6 to 3.9)   |                       |
| Demon | EU, wearing it              | 9    | 434         | +8.8 (-1.5 to 17.5)  | 0.18 (-0.03 to 0.36)  |

- The hawk's share holds the 0.8 it takes of plain attack power, and the tamed pet's the 0.1.
- Every one of the 37 EU hawks gains, in reports from 2026-12-23 10:49 to 22:14 UTC. The hawks of the other regions
  gain nothing in reports from 2026-12-23 02:01 to 2026-12-24 00:31 UTC.
- The demons' swings agree with the 0.17 they take of plain spell damage. They are too few to rule out 0.

## Lash of Pain

| Owners                      | Demons | Undead hits | Median gain | Range        |
| --------------------------- | ------ | ----------- | ----------- | ------------ |
| EU, wearing it              | 12     | 236         | +2.00       | -4.0 to 2.75 |
| US, KR and TW, wearing it   | 3      | 64          | 0           | 0 to 0       |
| before the push, wearing it | 14     | 270         | 0           | -0.25 to 3.5 |
| EU, without                 | 4      | 85          | -0.04       | -0.75 to 0   |

- A tenth of 46 spell damage is 4.6, which adds 2 to 2.3 damage. 11 of the 12 EU demons gain 2.0 to 2.75.
- Only bonuses against Undead were counted.
