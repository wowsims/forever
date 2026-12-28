# R-0059: An item's party area aura counts as the wearer's own stat

- Skill: wowsims-consumables-items
- Code: `tools/database/dbc/util.go`, `addEquipAuraStat`; `sim/common/forever/items_sets.go`, `ItemSetBlessedPlate`
- Pull request: #655
- Evidence: EV-0158

An item or set bonus whose aura reaches party members is a stat on its wearer alone. That aura is an area aura, such as
Baron's Scepter's and the Blessed Plate 4-piece's health every 5 sec. The sim gives the party nothing from the aura,
although the logs show party members regenerating from these auras.
