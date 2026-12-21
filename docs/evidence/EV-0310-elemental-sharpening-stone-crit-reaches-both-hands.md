# EV-0310: Elemental Sharpening Stone's crit is not bound to its weapon

- Claim: each weapon carrying Elemental Sharpening Stone (item 18262, enchant 2506, equip spell 22755) adds 2% to the
  main hand's melee crit whichever hand carries it, two stones adding 4%, and moves neither ranged nor spell crit.
- Sources: in game, the character sheet's crit tooltip of a level 60 rogue dual wielding two one-handed weapons.
- Game build: 1.60.1.71427, after the 2026-12-16 hotfixes, relogged
- Date: 2026-12-16
- Pull request: #1647

## Method

Read the crit tooltip of the character sheet with no stone, with a stone on the off hand alone, and with a stone on
each hand. The sheet's melee crit is the main hand's, so a stone on the off hand that moves it reaches the main hand's
attacks too.

## Numbers

| Stones                 | Melee  | Ranged | Spell  |
| ---------------------- | ------ | ------ | ------ |
| None                   | 30.14% | 22.94% | 23.00% |
| Off hand               | 32.14% | 22.94% | 23.00% |
| Off hand and main hand | 34.14% | 22.94% | 23.00% |

## Findings

- A stone on the off hand alone adds 2% to the main hand's crit, so its crit is not bound to the weapon carrying it,
  which `A_MOD_WEAPON_CRIT_PERCENT` and the weapon list of 22755 would suggest.
- The two stones stack: each adds its own 2%.
- Neither stone moves ranged or spell crit.
- The sheet shows no off-hand crit, so a stone on the main hand reaching the off hand's attacks is not measured here.
