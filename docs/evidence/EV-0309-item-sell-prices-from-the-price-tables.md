# EV-0309: Item sell prices come from the price tables

- Claim: An item sells to a vendor for the price the price tables give for its item level, quality and slot, unless it
  has OVERRIDE_GOLD_COST or a slot the tables do not cover, which sell for their ItemSparse SellPrice.
- Sources: in-game tooltips of five items. Wowhead Forever's item tooltips
  (`nether.wowhead.com/forever/tooltip/item/<id>`) of about 175 items.
- Game build: 1.60.1.71427, after the 2026-12-16 hotfix (push 115108), relogged
- Date: 2026-12-16
- Pull request: #1644

## Method

Compute each item's price with `tools/database/item_prices.go` from the price tables: ItemPriceBase,
ImportPriceArmor, ImportPriceQuality, ImportPriceShield, ImportPriceWeapon and ItemClass.PriceModifier. Compare it
with the Sell Price line of the item's tooltip in game and on Wowhead. Pick the Wowhead items at random from ItemSparse:

- one item for each slot, subclass and quality
- 50 items without OVERRIDE_GOLD_COST above item level 1
- 10 items whose SellPrice is 0
- the 13 items whose computed price moves furthest from SellPrice, up and down
- items with OVERRIDE_GOLD_COST, at item level 1 and in slots the tables do not cover

## Numbers

| Item                              | In game    | Computed   | SellPrice  |
| --------------------------------- | ---------- | ---------- | ---------- |
| Bracers of the Unmade King 280208 | 2g 30s 20c | 2g 30s 20c | 81s 3c     |
| Witchblade 13964                  | 5g 48s 40c | 5g 48s 40c | 5g 36s 12c |
| Ironweave Bracers 22313           | 1g 4s 45c  | 1g 4s 45c  | 99s 63c    |
| Hidden Cloak 134111               | 2c         | 2c         | 7c         |
| Veteran Adventurer's Hood 279180  | 1c         | 1c         | 2c         |

## Findings

- In game: all five items sell for the computed price, two of them at item level 1.
- Wowhead, above item level 1: every item except Bracers of the Unmade King shows the computed price. The 13 furthest
  moves include a SellPrice of 4c that the tables price at 14g and a SellPrice the tables cut to a twentieth.
- Wowhead, OVERRIDE_GOLD_COST and uncovered slots: every item shows its SellPrice.
- Wowhead, item level 1: all 12 items show their SellPrice, which differs from the computed price on 9. The game shows
  the computed price there.
- Bracers of the Unmade King: Wowhead shows item level 65 and 1g 63s 60c. The game files and the game show item level
  72 and the computed 2g 30s 20c.
