# R-0052: An item's bonus armor is its stat 50, never its QualityModifier

- Skill: wowsims-consumables-items
- Code: `tools/database/dbc/item.go`, `GetStats`, `GetWeaponQualityModifier`; `tools/database/dbc/maps.go`, `MapBonusStatIndexToStat`
- Pull request: #1167
- Evidence: EV-0176

An item's bonus armor is the amount of its stat 50 (`ITEM_MOD_EXTRA_ARMOR`) and nothing else. The `QualityModifier` an
armor item carries gives no armor in game. If an item has only a `QualityModifier`, it has no bonus armor. If it has
both, it has the stat 50 amount, whatever its `QualityModifier`. The ruling covers every armor item, the ones no ledger
has measured included.
