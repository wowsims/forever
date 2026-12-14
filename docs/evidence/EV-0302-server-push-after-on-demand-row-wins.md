# EV-0302: A server push written after an on-demand cache row beats it

- Claim: When a server push with data comes after an on-demand row for one record in DBCache.bin, the game shows the
  push's values.
- Sources: in-game tooltip of Vest of the Lightless Sky (item 278509) on a level 60 Druid, from a screenshot, and the
  game's own DBCache.bin written when the game exited right after
- Game build: 1.60.1.71427, after the 2026-12-14 raid loot hotfix, which the tooltip shows. The cache holds pushes up to 115033.
- Date: 2026-12-14 21:55 UTC
- Pull request: #1584

## Method

1. Read every record in the game's DBCache.bin. Find each table and record that has a server push (push id above 0 and
   under 0x01000000) and an on-demand row (push -1, or a synthetic id from 0x01000000 up).
2. Extract ItemSparse once with each order and compare the rows.
3. Read the in-game tooltip of one item whose two records disagree.

10,460 records in six item tables (1,743 items) are in the cache both ways.

## Vest of the Lightless Sky

ItemSparse 278509 holds two records:

| Record                        |    Push id | Stats                                                     |
| ----------------------------- | ---------: | --------------------------------------------------------- |
| Server push                   |    114,977 | Strength, Agility, Stamina, crit and hit rating (5 stats) |
| On demand (synthetic push id) | 17,055,725 | Strength, Agility, Stamina and crit rating (4 stats)      |

The tooltip reads 197 Armor, +23 Strength, +18 Agility, +15 Stamina, +1.0% Hit and +1.5% Critical Strike. Those are
the push's values. The on-demand row gives +23 Stamina, +1.0% Critical Strike and no hit.

## Findings

- The tooltip shows the server push's values. The on-demand row is the item from before the hotfix.
- In the game's DBCache.bin of build 71427, applying each push with data after the on-demand rows written before it
  changes 376 ItemSparse rows:
    - 150 go from item level 65 to 70, 92 to 68 and 61 to 72.
    - 73 keep their item level: 56 at 65, 13 at 75 and 4 at 60.
- Each changed item with a known source comes from Hyjal Summit, the Barrow Deeps or Onyxia's Lair. The 4 at item level 60
  are crafted Spiritcaller pieces.
- The three items Blizzard showed for the hotfix (Hood of Twisted Renewal, Spritewing Mantle, Dusksong Dungarees)
  match their push records too. Dusksong Dungarees gains expertise rating and item level 70.
