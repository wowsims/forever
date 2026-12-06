# EV-0078: Demon armor includes Demon Armor and is fixed at the summon

- Claim: a demon inherits 35% of the warlock's full armor, Demon Armor included, and its armor is fixed when it is summoned while its attack power follows the warlock's.
- Sources: screenshots of a level 30 Imp and Sayaad with a naked Undead level 30 warlock (talents `-0050003`: Demonic Embrace 5/5, Fel Vitality 3/3), Blood Pact rank 3 and Demon Armor rank 1 up; a Sayaad combat log, report code not recorded
- Game build: not recorded
- Date: 2026-10-15
- Pull request: #443

## The Imp's armor

The warlock's armor reads 272 (62 from Agility and 210 Demon Armor) and the Imp's 490.

| Reading                                  | Imp's own armor | Share of the creature armor (1,212) | Level 20 Imp (no Demon Armor) |
| ---------------------------------------- | --------------- | ----------------------------------- | ----------------------------- |
| Demon Armor inherited (35% × 272 = 95.2) | 394.8           | 0.326                               | 0.325                         |
| Demon Armor left out                     | 468.3           | 0.386                               |                               |

With Demon Armor counted, the Imp's armor share is the same at levels 20 and 30.
The Imp's health (0.359 and 0.360) and weapon (0.514 and 0.512) shares are the same at both levels as well. The Sayaad
shows the same (EV-0075).

## Fixed at the summon

The Sayaad log of #433 (EV-0075) fits armor that is fixed when the demon is summoned. In that log Demon Armor fell off,
and the Sayaad kept its 955 armor through 65 actions. Its attack power follows the warlock's live (101 to 102 at its
next Lash of Pain). One screenshot (warlock 453 with Demon Armor, Sayaad 850) gives 765 + 0.35 × (453 less 210) =
850.05. The Sayaad was summoned before Demon Armor went up.
