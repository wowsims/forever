# Consumables

A consumable reaches the sim in two halves. The first is its entry in `assets/database/db.json`, which the UI
offers and the sim looks the id up in. The second is an effect registered for its id, which the sim applies when
the character's `ConsumesSpec` names it. The generator writes the first from the game files. It writes the second
for every consumable a builder in `sim/common/shared` can run from its rows. Where the rows are not enough or not
right, the effect is hand-written.

- [How a consumable gets into db.json](#how-a-consumable-gets-into-dbjson)
- [Regenerating](#regenerating)
- [How the effect is registered](#how-the-effect-is-registered)
- [Exclusive groups](#exclusive-groups)
- [Stats db.json lists outside the parse](#stats-dbjson-lists-outside-the-parse)
- [Writing an effect by hand: the Natural flasks](#writing-an-effect-by-hand-the-natural-flasks)
- [Adding a consumable the rows do not support](#adding-a-consumable-the-rows-do-not-support)
- [Removing a consumable](#removing-a-consumable)
- [Correcting a number](#correcting-a-number)
- [Tests](#tests)
- [What the settings offer](#what-the-settings-offer)
- [The browser path](#the-browser-path)

## How a consumable gets into db.json

**The catalogue.** `ConsumableItemFilter` in `tools/database/tables.go` selects every item that states
an on-use spell and is one of:

- a Consumable-class item, except the permanent enhancements of subclass 6, which the enchant table
  carries.
- a Trade Goods explosive.
- an item whose on-use shares the explosives' spell category or casts a temporary enchant, whatever
  class the game files put it under. Crystal Charge 11566 is a Quest item.

An item that also teaches a spell is an Engrave rune and is left out. So is an item whose name contains `Test`,
`[DEP]` or `[PH]` or starts with `QA` or `UNUSED` (UNUSED Flask of Merciless Pursuit 215126). The ids in
`ConsumableAllowList` and `ConsumableExclusiveGroups` (`tools/database/overrides.go`) join the catalogue by id,
whatever the filter says (`catalogueConsumableIDs`). The catalogue's spells, and everything they trigger, are
carried in the spell store.

**Routing.** `RouteConsumable` in `tools/database/gen_consumables.go` reads the spell the consumable's
first on-use row casts. Damage, heals and absorbs are routed the way an item's on-use is. A missile that
leaves a cloud dealing damage over time (`shared.DamageCloudOf`) routes as damage. So does an aura on the user that
casts damage on the enemies around it every period (`Spell.DamageTickAura`, Oil of Immolation 8956: 11350).
Otherwise the first effect that fits a shape decides it. The spell's own effects count, and so do those of a spell it
triggers on the user:

| kind                | what the spell does                                                    |
| ------------------- | ---------------------------------------------------------------------- |
| `damage`            | deals damage (Goblin Sapper Charge 10646: 13241)                       |
| `heal`              | heals the user (Major Healing Potion 13446: 17534)                     |
| `energize`          | restores a resource (Major Mana Potion 13444: 17531)                   |
| `stat aura`         | applies an aura the parser attaches (Flask of the Titans 13510: 17626) |
| `percent stat`      | multiplies a stat; none routes there in the game files                 |
| `temporary enchant` | enchants a weapon (Wizard Oil 20750: enchant 2627)                     |
| `absorb`            | shields the user (Greater Fire Protection Potion 13457: 17543)         |

A consumable is unsupported, with a reason, in these cases:

- It fits no shape.
- It fits one the rows do not fully state (an aura with no duration, an enchant slot the sim does not read).

A heal, an energize or an absorb is supported only where the potion builder runs the spell.
`shared.ConsumableUnsupported` names what stops it, such as:

- a stun on the drinker (Dreamless Sleep Potion 12190: 15822)
- an `E_DUMMY` beside the heal (the Discolored Healing Potions)
- a spell that restores only while the user sits (Lollipop 20388: 24707)

**What ships.** When a catalogue consumable routes to a shape, or `ConsumableAllowList` or `ConsumableOverrides`
names it, `ShipsConsumable` puts it into db.json. `ConsumableOverrides` is merged next, field by field onto the
game files' entry, or as a new entry where the game files have none. `KeepConsumable` then drops what
`ConsumableDenyList` names and the test and QA names. The allow list wins over the deny list.
`AddConsumableIcons` puts every shipped consumable into the item icon table, where the UI looks its icon up. The
icon is the game files' icon, or for an entry the game files do not ship, the `Icon` its override states.

**The unsupported list.** `tools/database/unsupported_consumables.txt` names every catalogue consumable that
routes to no shape. It gives each as `<item id> <spell id> <name>: <reason>`, after the count routed to each
shape. It is a local baseline, not tracked: `TestEveryConsumableIsRoutedOrListed` writes it on the first
run and then names every line that moves. Once the moves are the intended ones, rewrite it:

```sh
UPDATE_UNSUPPORTED_CONSUMABLES=1 go test ./tools/database/ -run TestEveryConsumableIsRoutedOrListed -count=1
```

## Regenerating

`make db` extracts the game files, then regenerates the spell store and then db.json. With
`tools/database/wowsims.db` already in place, the last two steps are:

```sh
go run ./tools/database/gen_spelldata
go run tools/database/gen_db/*.go -outDir=./assets -gen=db
```

The order matters. gen_db routes every consumable through the store compiled into it. So after a change to
`ConsumableAllowList` or to a spell override, rewrite the store first. The same gen_db run rewrites the
registrations below.

## How the effect is registered

`sim/core/consumes.go` keeps one effect per consumable id, and applies the registered effect of every id
the `ConsumesSpec` names. There are two ways in:

- `core.NewConsumableEffect(id, apply)` registers a hand-written effect.
- `core.NewSpellDataConsumableEffect(id, apply)` registers an effect a builder in `sim/common/shared`
  made from the consumable's rows.

A hand-written effect wins over a data-driven one for the same id, whichever registers first. So the
two can live in different packages with no init order between them. Two hand-written effects, or two
data-driven ones, for one id panic. An id db.json does not carry registers nothing.

`GenerateConsumableRegistrations` (`tools/database/gen_consumable_registrations.go`) writes the
data-driven registrations into `sim/common/forever`, one file per family, and
`common.RegisterAllEffects` runs them. It picks each consumable's builder once, by its type, the
category its on-use shares and how its spell routes, in the order of the table. The explosive and
potion files keep a consumable their builder refuses, commented out with the reason. Each builder
states what it refuses beside itself (`shared.ConsumableUnsupported`, `DamageConsumableUnsupported`,
`StatConsumableUnsupported`), and the router reads the same checks.

| family                                                                   | file                                 | builder                        |
| ------------------------------------------------------------------------ | ------------------------------------ | ------------------------------ |
| `ConsumableTypeImbue`                                                    | `consumables_imbues_auto_gen.go`     | `NewSpellDataTemporaryEnchant` |
| `ConsumableTypeExplosive` that routes as `damage`                        | `consumables_explosives_auto_gen.go` | `NewSpellDataExplosive`        |
| potions (category 4) and `ConsumableTypeConjured`                        | `consumables_potions_auto_gen.go`    | `NewSpellDataOnUseConsumable`  |
| other consumables that route as `heal`, `energize`, `absorb` or `damage` | `consumables_potions_auto_gen.go`    | `NewSpellDataOnUseConsumable`  |
| other consumables that route as `stat aura`                              | `consumable_stats_auto_gen.go`       | `NewSpellDataStatConsumable`   |

The potion builder runs one spell on the user. That spell can hold a heal, an absorb, a gain of mana, rage or
energy, damage to the user and the auras the parser attaches. A spell that damages enemies goes through the
damage builders instead (`consumableDamageSpell`, which the explosives use too), with nothing beside it on the
user. Such a potion is a DPS cooldown and never an explosive. A cone or an area around the user that states no
range reaches as far as its radius. A row with Fixed Travel Time lands after its Speed in seconds at any distance
(`docs/spell_data/building-an-ability.md`). `cloudDamageSpell` puts a cloud's damage over time on every enemy in the
cloud, and on one that comes in later for the ticks left (EV-0343).
`periodicDamageSpell` builds an aura that ticks from the user, as it does an item's. Oil of Immolation's 11350 casts
11351, 50 Fire to every enemy within 5 yd, every 3 s for 15 s. A second use restarts the ticks (EV-0308), and a tick
finds no enemy while the user stands past 5 yd. Using it restarts the melee swing timer, as every consumable does whose
spell states `InterruptFlags` 0x8, the healing potions among them (EV-0334).

A potion shares category 4's timer. A consumable is a major cooldown as follows:

- A potion is one only as one of the spec's three potion picks (`resource_pot_id`, `defensive_pot_id`,
  `offensive_pot_id`). The APL's Resource, Defensive and Offensive Potion placeholders cast them.
- A conjured item is one only as the spec's conjured item.
- Any other is one whenever the spec names it. If its aura ticks damage (Oil of Immolation), it is used again only
  once the aura drops. Its 15 s outlast the 3 s of its category, 79.

The builder tells them apart by the consumable's type. Damage a consumable deals its own user, a sapper's or
Demonic Rune's, always lands and can crit. If an aura outlasts the item's cooldown, the stat builder puts it up
from the pull. It uses the item on its cooldown otherwise.

Every builder reads an item's cooldowns the same way (`consumableCooldownsOf`). It takes the item row's own
cooldown and the category it shares. Where the item row states -1 or no category, it takes the spell row's. Oil of
Immolation's item row names category 79 and its spell 11350 names category 4, so it starts no potion timer (EV-0308).
`ConsumableCast` puts them on the spell a builder registers. A stat consumable that is up from the pull
registers no spell and no cooldown. Which consumables stack is their
[exclusive group](#exclusive-groups), and for the elixirs and scrolls which stats they grant.

A bonus against creature types is an aura the parser attaches like any other (see
[Spell Data](spell_data/README.md)). Potion of Demon Slaying 9224's spell 11406 grants 180 attack power against
the creature types its misc value masks (4, Demon). The bonus lasts the spell's 300 s, and the potion is on
category 4's 120 s timer. db.json lists that bonus as a
[mob type stat](#stats-dbjson-lists-outside-the-parse).

The imbue builder takes the equip spells of the enchant that add nothing to the enchant's own stats. The
generator names them after the item. Core puts the enchant on each hand whose weapon the masks take. Each weapon
carries its own equip aura, so an equip spell that marks no aura unique counts once per such hand. A wizard oil's
equip spell is already the enchant's spell damage, and is not named. Elemental Sharpening Stone 18262's enchant
2506 names 22755, 2% crit (`A_MOD_WEAPON_CRIT_PERCENT`) on the melee weapons its mask 42483 names. The
generated entry parses it once per stoned hand, and each copy reaches the melee attacks of both hands, two stones
adding 4% (EV-0310).

An equip spell that procs becomes a listener of its own (`registerTemporaryEnchantProc`). It builds what a set bonus proc
builds (`attachFired`): a spell that deals damage at once, a gain or a category cooldown change, or auras on the wearer.
Scroll of Imbue Striking 277486 casts Arcane Missile 1308937 off spell hits. The missile flies at the enemy of the mage's
last Arcane Missiles channel, and a mage who never channels it gets none (EV-0356). `aimAtChannelEnemy` gives that aim
to any fired spell with the class flags of a channel's missile. The sim has no facing, so that enemy always counts as in
front of the mage. Scroll of Imbue Quickening 277495 speeds up the wand. The generator refuses any other, so Scroll of
Imbue Iceknife 277488, whose proc only roots, does not ship.

`consumables_gift_of_arthas.go` registers Gift of Arthas 9088.
`consumables_juju_flurry.go` registers Juju Flurry 12450. Its 16322 applies `A_MOD_ATTACKSPEED`, the aura of Seal of
the Crusader, which the stat builder would read as plain attack speed. By hand it speeds the melee swings up and lowers
the weapon damage of swings and strikes by the same factor (`AttachMultiplyWeaponSpeed`). Each white swing also procs
auras less by it (`NewLegacyPPMManager`).
`consumables_dragonbreath_chili.go` registers Dragonbreath Chili 12217, whose 15852 rolls on melee hits and casts
15851's fire damage.

A pet takes no consumables of its own. The scrolls the game files mark `ONLY_TARGET_PLAYERS` cannot be used on
one.

## Exclusive groups

A consumable belongs to at most one exclusive group. Of the consumables the spec names, only the first of each
group applies. Core applies them in this order: the potion, the flask, `elixir_ids`, the food, the conjured item,
the explosive, the imbues, `extra_ids`. Everything outside a shared group stacks.
The game files carry no stacking table, so the generator resolves each consumable's group once, and
`ShippedConsumable` writes it into db.json as `group_key` and `group_name`. The sim reads only the key
(`selectedConsumableIDs` in `sim/core/consumes.go`), the settings the key and the name.

**Across the groups, each stat of the elixirs and scrolls counts once.** Of each elixir or scroll group
only the first applies. Each stat the elixirs and scrolls picked across the groups grant counts only the
strongest one's amount. The 2% crit counts only one elixir's (R-0054). The sim counts them so: `consumableAura`
in `sim/common/shared/consumable_stats.go` bids each stat of an elixir or a scroll under the `ElixirStat` per-stat
category. It bids an elixir's crit under `ElixirCrit`. These cases show how the bids work out:

- Elixir of Ferocity 250350 (Strength and Agility) beside Elixir of the Mongoose 13452 adds its Strength alone,
  since Mongoose's Agility is larger. Beside Elixir of the Grizzly 250351 and Elixir of Greater Agility 9187 it
  adds nothing.
- Juju Power 12451, Juju Might 12460 and Bogling Root 5206, which the game files do not type as elixirs, bid with
  the elixirs. Their `counts_with_elixirs` is set, which the generator writes from `ConsumablesCountWithElixirs` in
  `tools/database/overrides.go`. They belong to no group.
- Scroll of Cat Familiar 277493 bids nowhere, so it stacks with the elixirs and Arcane Intellect (EV-0329). Its
  `stacks_with_elixirs` is set, which the generator writes from `ScrollsStackWithElixirs` in
  `tools/database/overrides.go`.
- Spell damage of every school and one school's are two stats, so Arcane Elixir 9155 and Elixir of Fire Power
  6373 stack.
- Arcane Intellect, Prayer of Spirit and Power Word: Fortitude bid their stat in `ElixirStat` too, without
  counting there (`spelldata.Overwrites`, set by the buff manifest's `ElixirCategory`). So an elixir or a scroll
  that grants no more adds nothing under them.
    - Under Arcane Intellect, Elixir of Cunning 250328 adds its Agility alone and Scroll of Intellect IV 10308
      nothing.
    - Under Power Word: Fortitude, Elixir of Brute Force 13453 adds its Strength alone.
- Every other raid buff stacks with the elixirs and the scrolls. Mark of the Wild does, and so do Moonkin Aura and
  Leader of the Pack beside an elixir's crit.

**From the rows** (`rowGroupOf` in `tools/database/consumable_groups.go`):

- an elixir's group is the aura type and misc value of the first aura its on-use spell applies, keyed
  `<aura>/<misc>` (`ElixirGroup`). Elixir of Agility 8949 and Elixir of Greater Agility 9187 both open on
  `A_MOD_STAT` Agility (29/1), so only one of them applies. Elixir of the Sages 13447 (29/3, Intellect then
  Spirit) and Elixir of Greater Spirit 250347 (29/4, Spirit) are two groups. So are Arcane Elixir 9155
  (`A_MOD_DAMAGE_DONE` every school, 13/126) and Elixir of Fire Power 6373 (13/4).
- an elixir whose spells grant a crit chance (`shared.GrantsCrit`, the effects `consumableAura` bids under
  `ElixirCrit`) goes into the Critical Strike group instead. The group is keyed 290/0 (`ElixirCritGroup`). Its
  elixirs are Elixir of the Mongoose 13452, of the Grizzly 250351, of the Owl 250337, of Sages 250338 and of the
  Whale 250348. Each then goes beside an elixir of its first stat, the Grizzly beside Elixir of Greater Strength
  and the Mongoose beside Elixir of Greater Agility. Only one of the five applies.
- a scroll's group is keyed the same way with a `scroll` prefix (`ScrollGroup`). So it shares its group with its
  ranks alone and never with an elixir:
    - Scroll of Agility 3012 to IV 10309 (`scroll 29/1`)
    - Scroll of Stamina 1180 to IV 10307 (`scroll 29/2`)
    - Scroll of Protection 3013 to IV 10305 (`scroll 674/1`)
- if a stat consumable's on-use category cooldown lasts as long as its buffs, it is used one at a time with the others
  of its category. Its buffs are up from the pull. `shared.OneAtATimeCategory` does this, keyed `category <id>`. Only
  the Blasted Lands buffs qualify, with category 103's 1 h and buffs of 1 h. They are R.O.I.D.S. 8410, Lung Juice
  Cocktail 8411, Ground Scorpok Assay 8412, Cerebral Cortex Compound 8423 and Gizzard Gum 8424.

Anything else has no group from its rows. A flask stacks with every elixir, since the 3 s of the category 2593 they
share is shorter than any of their buffs.

The label of a row group comes from its aura (`auraGroupName`): "Strength", "Spell Power", "Fire Spell
Power", "Armor", "Mana Regeneration", "Critical Strike", and so on.

**From the override table.** `ConsumableExclusiveGroups` in `tools/database/overrides.go` holds the
server rules the rows do not state. A consumable it names takes that group instead of its rows'.
An entry's `Group` is one of these:

- a row group (`ElixirGroup(aura, misc)` or `ScrollGroup(aura, misc)`), which carries that group's key and label
- a group of its own, with a key and a label of its own

```go
var ConsumableExclusiveGroups = []ConsumableGroup{
	{Group: ConsumableGroupKey{Key: "Zanza", Name: "Zanza"}, Items: []int32{
		8410, // R.O.I.D.S.
		8411, // Lung Juice Cocktail
		8412, // Ground Scorpok Assay
		8423, // Cerebral Cortex Compound
		8424, // Gizzard Gum
	}},
	{Group: ConsumableGroupKey{Key: "Rum", Name: "Rum"}, Items: []int32{
		17048, // Rumsey Rum
		18269, // Gordok Green Grog
		18284, // Kreeg's Stout Beatdown
		20709, // Rumsey Rum Light
		21114, // Rumsey Rum Dark
		21151, // Rumsey Rum Black Label
	}},
	{Group: ConsumableGroupKey{Key: "Hit food", Name: "Hit food"}, Items: []int32{
		22237, // Dark Desire
		23327, // Fire-toasted Bun
	}},
	// A pick of its own in the scroll row, apart from Scroll of Intellect's.
	{Group: ConsumableGroupKey{Key: "Familiar", Name: "Familiar"}, Items: familiarScrolls},
}
```

The entries and the allow and deny lists cover these cases:

- The Jujus are Quest-class items the catalogue filter leaves out, so `ConsumableAllowList` brings them into the
  catalogue.
- The Blasted Lands buffs leave their category group for Zanza.
- The permanent Zanza items (23794, 23795, 23796) are not obtainable and `ConsumableDenyList` keeps them out.
- The rums stack with the food and not with each other. The three the game files type as food leave the food pick
  for the Rum group.
- The two hit foods' 2% hit is listed outside the stat parse, as [below](#stats-dbjson-lists-outside-the-parse).
- Scroll of Cat Familiar takes the Familiar group, since its scroll group would hold Scroll of Intellect. The
  weaker Rat and Frog familiars replace it in game, and `ConsumableDenyList` keeps them out (EV-0329).

**Adding a group.** Add an entry to `ConsumableExclusiveGroups`. To put items into a row group,
give it `ElixirGroup` or `ScrollGroup`. For a group of their own, give it a new key and label. List every item id
with its name. If the catalogue filter leaves an item out, the entry brings it into the catalogue. If an item's
spell routes to no shape, it needs `ConsumableAllowList` as well to ship. Then regenerate (store first, then db.json).
`TestEveryExclusiveGroupOverrideShips` fails for an id that does not ship or sits in two groups.
`TestAConsumableTakesItsExclusiveGroup` pins the groups of the consumables it names. The settings pick the new
group up by its key with no change of their own.

## Stats db.json lists outside the parse

The settings offer and order a consumable by the stats db.json lists for it. `AddUnparsedStats`
(`tools/database/consumable_unparsed_stats.go`) adds what the on-use grants that the stat parse leaves
out. Both read the on-use spell and the spells it triggers on the user, since a food's Well Fed is often a
spell of its own. The stat parse (`GetStatModifiers` in `tools/database/dbc/consumable.go`) takes the
amount a periodic trigger with a value hands on. It takes a plain trigger's own amounts too (Blessed Sunfruit
13810's 18125: 10 Strength). It leaves out what a seated Drink or Food restores, whether that is the on-use spell
or one a trigger puts up. Blessed Sunfruit Juice 13813 lists the 10 Spirit of its 18141 and none of the mana its
seated 18140 restores. `AddUnparsedStats` reads
`shared.ConsumableSpells`, so Grilled Squid 13928 and Hot Smoked Bass 13929, whose Well Fed applies
`A_MOD_CRIT_PCT` 1, list 1% melee, ranged and spell crit.

**One-channel percents.** The two hit foods apply `A_MOD_HIT_CHANCE` 2, which the stat parse does not
list and which reaches melee and ranged attacks alone. So their db.json `unitStats.pseudoStats` carry 2
`PseudoStatMeleeHitPercent` and 2 `PseudoStatRangedHitPercent` (the ranged total includes the melee share, as
`stats.PercentPseudoStats` reads it). The other one-channel auras go the same way:

- `A_MOD_SPELL_HIT_CHANCE` lists spell hit (Scroll of Arcane Accuracy I 211954, 1%).
- `A_MOD_WEAPON_CRIT_PERCENT` lists melee and ranged crit.
- `A_MOD_SPELL_CRIT_CHANCE` lists spell crit (Scroll of Arcane Power I 211957, 1%).

`A_MOD_ATTACKSPEED` lists melee haste (Juju Flurry 12450, 3%). The listing leaves out the weapon damage the aura
costs, so the pickers' EP order puts Juju Flurry above its worth.

`A_MOD_CRIT_PCT` reaches every channel, so it lists melee, ranged and spell crit alike. Elixir of the Mongoose
13452 and the 250337/250338/250348/250351 elixirs each carry 2, listed as 2 `PseudoStatMeleeCritPercent`, 2
`PseudoStatRangedCritPercent` and 2 `PseudoStatSpellCritPercent`.

A spec's default consumable filter holds the percents its `displayStats` or `epPseudoStats` name
(`consumablePseudoStatsOf` in `ui/sim/settings/consumables.ts`), whatever hit or crit rating it weighs. So by
default the Hit food picker shows for the melee and ranged specs and not for the casters.

**Mob type stats.** A versus aura (`spelldata.VersusAura`) is `A_MOD_MELEE_ATTACK_POWER_VERSUS`,
`A_MOD_RANGED_ATTACK_POWER_VERSUS`, `A_MOD_FLAT_SPELL_DAMAGE_VERSUS` or `A_MOD_DAMAGE_DONE_CREATURE`, the last both
physical and spell damage. It grants its stats only against the creature types its misc value masks. Its amount
goes into the `unit_stats` of a `mob_type_stats` entry (`mobTypeStats` in db.json, `MobTypeStats` in
`proto/common.proto`) under the mob types that mask names (`spelldata.MobTypes`). Potion of Demon Slaying 9224 lists 180 attack power under Demon, and
Potion of Elemental Purging 250954 lists 105 spell damage under Elemental. A versus aura whose mask names no mob type
is listed as a plain stat.

**Zone stats.** A Natural flask's zone bonus goes into the `unit_stats` of a `zone_stats` entry (`zoneStats`,
`ZoneStats`) under the zones it applies in, as [the Natural flasks](#writing-an-effect-by-hand-the-natural-flasks)
describe.

The settings read these lists as described under [What the settings offer](#what-the-settings-offer).
The sim reads the rows, not these lists.

## Writing an effect by hand: the Natural flasks

Flasks of Natural Accuracy 274273, Aggression 274274, Precision 274275 and Swiftness 274276 cast
1293740-1293743. Each spell's first effect is 60 Stamina. Its second is an `A_DUMMY` whose amount is the
bonus the text grants in Mount Hyjal, Hyjal Summit and the Barrow Deeps. The auras after it state 0
and name what the bonus is (hit, crit, a lower chance to be dodged or parried, haste). The parser does
not attach an `A_DUMMY`, so the rows route as unsupported and no builder registers them.

`ConsumableAllowList` names the four, so db.json ships them although they route as unsupported.
`sim/common/forever/consumables_natural_flasks.go` registers each by hand, still reading every number
from its row:

```go
var NaturalFlasks = []int32{274273, 274274, 274275, 274276}

func init() {
	for _, itemID := range NaturalFlasks {
		core.NewConsumableEffect(itemID, func(agent core.Agent) {
			character := agent.GetCharacter()
			consumable := core.GetConsumableByID(itemID)
			row := spelldata.MustFind(consumable.OnUse().BuffId)

			config := spelldata.AuraConfig(row, spelldata.Label(consumable.Name))
			config.ActionID = core.ActionID{ItemID: itemID}
			config.BuildPhase = core.CharacterBuildPhaseConsumes
			spelldata.Permanent()(&config)
			aura := character.GetOrRegisterAura(config)

			spelldata.ParseEffects(character, aura, row, spelldata.Effects(1))
			if !slices.Contains(NaturalFlaskZones, character.Env.Encounter.ZoneID) {
				return
			}
			bonus, err := NaturalFlaskZoneBonusOf(row, row.EffectN(2).Average())
			if err != nil {
				panic(err)
			}
			aura.AttachStatsBuff(bonus.Stats)
			if bonus.AttackHastePercent != 0 {
				aura.AttachMultiplyAttackSpeed(1 + bonus.AttackHastePercent/100)
			}
			if bonus.CastHastePercent != 0 {
				aura.AttachMultiplyCastSpeed(1 + bonus.CastHastePercent/100)
			}
		})
	}
}
```

The Stamina is the parser's, from the first effect. `NaturalFlaskZoneBonusOf` reads the dummy's amount
as the later auras name it, and the flask grants it while the encounter's zone is one of `NaturalFlaskZones`. An
encounter with no zone has no bonus. `A_MOD_EXPERTISE` takes it as
`stats.ExpertisePercent`, since the text reads "5% reduced chance to be dodged or parried". A
hand-written effect for an id a builder does register takes that registration's place.
Deleting the hand-written one hands the id back to the rows.

The stat parse lists only the Stamina in db.json. `AddUnparsedStats`
(`tools/database/consumable_unparsed_stats.go`) lists the same `NaturalFlaskZoneBonusOf` in each
flask's `zone_stats` (`zoneStats` in db.json). It lists it at the rating one percent takes:

- Accuracy: 50 hit rating.
- Aggression: 56 crit rating.
- Precision: 50 expertise rating at `core.ExpertiseRatingPerExpertisePercent` (10).
- Swiftness: 50 haste rating.

The zones are those of `NaturalFlaskZones`: Mount Hyjal 616, Hyjal Summit 16597 and The Barrow Deeps 16871, which only
the tooltip names. The pickers count those stats toward a flask's EP while the encounter is in one of the zones, as the
sim applies them. One rating feeds the physical and the spell percent alike, so a flask
that grants both lists the rating once. A flask that grants one of them lists that channel's percents, as
`ratingsOf` lists a consumable's own stats. The sim reads the rows, not those stats.

## Adding a consumable the rows do not support

The consumable needs a db.json entry and a hand-written effect.

**The game files have it.** Add the id to `ConsumableAllowList`, as with the Natural flasks above. Gift of
Arthas 9088 routes to no shape (its 11371 applies `A_PROC_TRIGGER_SPELL`) and ships because the list
names it:

```go
var ConsumableAllowList = []int32{
	9088, // Gift of Arthas
	// ...
}
```

An item outside the catalogue joins it through the same list. A catalogue consumable that
`ConsumableOverrides` names ships as well, with the override's fields merged onto the game files'.

**The game files do not have it.** Add the whole entry to `ConsumableOverrides`, since nothing else fills
it. Name, type, icon and every number the sim and the UI read come from there:

```go
var ConsumableOverrides = []*proto.Consumable{
	{Id: <item id>, Name: "<name>", Icon: "<icon file name>", Type: proto.ConsumableType_ConsumableTypeOther,
		ItemEffects: []*proto.ItemEffect{{BuffId: <spell id>, Effect: &proto.ItemEffect_OnUse{
			OnUse: &proto.OnUseEffect{CooldownMs: <ms>}}}}},
}
```

Then register its effect with `core.NewConsumableEffect` as above, and regenerate.

## Removing a consumable

Add the id to `ConsumableDenyList` and regenerate. The consumable leaves db.json, and a registration for
it then registers nothing. An id in `ConsumableAllowList` stays, so take it out of that list too.

```go
var ConsumableDenyList = []int32{
	10646, // Goblin Sapper Charge
}
```

## Correcting a number

A consumable's numbers are its spells' rows. If the game files do not state a number, put it in
`tools/database/overrides/spell_overrides.go` like any other spell's. The fields and the rule that
retires each are in [Spell Data: Overrides](spell_data/overrides.md). A row names the spell the
consumable casts, not the item:

```go
{30164, DurationMs, <ms>, "<the reason>", "<the source>"},
```

Permanent Lung Juice Cocktail 23715's 30164 is listed unsupported as `30164 states no duration for its aura`. A
`DurationMs` override on it lifts that refusal once the store and db.json are regenerated. If the game files state the
field itself, the override is refused. If the game files state a number the sim should not take, write an effect by hand
for the consumable.

## Tests

- `TestEveryConsumableIsRoutedOrListed` (`tools/database`) keeps the unsupported list above, and
  `TestConsumablesRouteByTheirSpell` pins consumables to their shapes.
- `TestEveryShippedConsumableIsRegistered` (`sim/common`, `with_db`) fails with the ids of every db.json
  consumable that has neither a hand-written nor a data-driven registration. A consumable that routes to a
  shape no generator writes shows up here.
- Each builder has unit tests beside it in `sim/common/shared` (`consumable_*_test.go`), and the Natural
  flasks have theirs in `sim/common/forever`.
- The warrior suites select consumables from db.json. A regeneration that moves them shows up in their
  .results files.
- `TestAConsumableTakesItsExclusiveGroup`,
  `TestTheRowsGroupEveryElixirAndByCategoryOnlyWhereTheCategoryOutlastsTheBuff` and
  `TestEveryExclusiveGroupOverrideShips` (`tools/database`) pin the groups. The stat builder's tests pin which
  consumables of one group apply, which stats of the elixirs and scrolls count, and which stack.
- `ui/sim/settings/consumables.test.ts` pins the pickers and the relevance rules below, and
  `ConsumesPicker/utils.test.ts` the settings rows.

## What the settings offer

The settings render every consumable db.json ships from its own fields. The UI names one consumable,
Dragonbreath Chili 12217, a food that stacks with the food pick. It is a toggle beside the food picker,
picked into `extra_ids`, offered to melee DPS and tank specs whatever the stat filter shows.

`buildConsumeConfigs` (`ui/features/settings/components/ConsumesPicker/utils.ts`) puts each consumable in a
picker by its type (`consumableSlot` in `ui/sim/settings/consumables.ts`):

- `ConsumableTypeConjured` goes to the conjured item.
- `ConsumableTypePotion` goes to the potion pickers.
- `ConsumableTypeFlask` goes to the flask.
- `ConsumableTypeFood` goes to the food.
- `ConsumableTypeExplosive` goes to the explosive.
- `ConsumableTypeImbue` goes to the imbues.
- `ConsumableTypeWeaponImbue` goes to the weapon imbue, beside each hand's imbue.

An ungrouped consumable with a `holiday` goes into the Holiday section. A consumable with an
[exclusive group](#exclusive-groups) goes into its group's picker instead (`makeConsumableGroupInput`). That
picker writes at most one of the group's ids, into `elixir_ids` for an elixir and into `extra_ids` for anything
else. It reads its pick from either list. A toggle (`makeIdListInput`) picks into `extra_ids` and reads the elixir
ids as well, so an older or hand-edited setting that lists a toggle's id among the elixir ids loads as picked. The
pickers are labelled with `group_name`.

A consumable whose `counts_with_elixirs` is set is offered in the first elixir picker whose shared stat it grants
(`groupGrantingTheSame`): Juju Power 12451 in the Strength picker, Juju Might 12460 in the Attack Power picker and
Bogling Root 5206 in the Physical Damage picker of Elixir of Minor Force 247755. So each is one pick with that
group's elixirs in the settings. One whose stat no elixir group shares stays a toggle. The sim keeps no such group,
so a saved setting with both still sims both, each stat at the strongest amount. Juju Flurry, ungrouped, is a toggle
in the Miscellaneous section's add list.

A group holding an elixir goes into the "Flask, Elixirs, & Scrolls" section after the flask. The groups follow
the order the spec's character stats panel shows the stat every consumable of the group grants. That order is
`inDisplayOrder`, which reads `STAT_GROUPS` and the spec's `displayStats`. The panel's headed groups come first,
then its Health, and last the groups whose stat the spec does not show, in key order. Either kind of armor counts as
the panel's Armor. A warrior sees Strength, Agility, Attack Power and the Critical Strike group where melee crit
sits. The other groups follow the order of their `group_key`:

- A group holding a scroll shares one field with the elixir group of the same name (`CategoryRow`), and a pick there
  clears the other. A loaded setup can still hold both, and the field names both. The Stamina scrolls, with no such
  elixir group, have a field of their own.
- A group holding a holiday consumable sits in the Holiday section (Hit food).
- A group holding a food sits after the food and the chili (Rum).
- The rest sit at the head of the Miscellaneous section (Zanza).

Stones, oils and weapon imbues go into a section per hand, "Main Hand" and "Off Hand". Each has a field for the stone or
oil and one for the weapon imbue. Both hands can hold the same pick, and a filled field does not name its hand, so the
heading tells the hands apart. The swap weapons' fields on the Character card carry the hand in their label.

A field or a section that offers the player nothing hides. In "Flask, Elixirs, & Scrolls" every stat the filters leave
an option for has a field, which reads the stat's name while nothing is picked. If the database has only one consumable
under a `group_name`, it is an on/off row below those fields in place of one (`byStat`). The level, class and stat
filters do not change that count.

A consumable's name is followed by what it gives (`consumableStats`): "Elixir of the Mongoose +25 Agility, +2% Crit".
An open list, a closed field and an on/off row all show it. A stone, an oil or an imbue reads its weapon enchant's
stats, such as "+8 Weapon Damage". Where the database has no amount, the on-use spell's text gives it (`TEXT_PARTS`):
Elemental Sharpening Stone reads "+2% Melee Crit" and Frost Oil "10% chance of Frostbolt". A poison reads its name
alone, as do the Scrolls of Imbue Baleflame, Balefrost, Spark, Manablade, Striking and Quickening. If a box is too
narrow for both, the stats are cut off first. A field that names both an elixir and a scroll shows neither's stats.

A pick another overwrites carries a corner badge (`overwrittenTooltips` in
`ui/features/settings/model/consumables.ts`). Its tooltip has one line per pick or raid buff that outbids it. Each
line names the stats the pick loses there by the character stats panel's labels, with the three crit percents as
one Crit (`lostTo`). A pick that adds nothing is dimmed as well. One that keeps some of what it grants shows the
badge on a lit swatch. The player can clear either.

A player sees what does not stack before picking it. The list of a stat names under each option what the raid buffs
and the picks of other stats overwrite of it (`besideOtherPicks`): "Agility overwritten by Elixir of the Mongoose". The
options that would add nothing are dimmed and go last (`categoryOptions`), and each can still be picked. The pick an
option would replace is not named. Of two that give the same amount the one already picked is named, though once the
other is picked too the badge can go to either. An empty field whose stat is given already says so: "Agility covered by Elixir of the
Mongoose".

An elixir or scroll pick reads as the sim counts it (R-0054):

- Only the first pick of each group counts.
- Each stat and percent counts at the largest amount among the picks and the raid buffs that overwrite the
  elixirs (`elixirOverwrites`).

A consumable whose `counts_with_elixirs` is set counts among the picks
(`countsWithTheElixirs`), and one that stays a toggle carries the same badge. A scroll whose
`stacks_with_elixirs` is set counts outside them, so no badge marks it. Of two picks that grant the same, the
one later in the spec's lists (the elixir ids, then the extra ids) is dimmed. A raid buff outbids an
equal amount, and so does a pick earlier in the lists. A pick granting nothing the picker reads is never
marked. Elixir of Ferocity 250350 beside Elixir of the Mongoose 13452 shows "Agility overwritten by
Elixir of the Mongoose" on a lit swatch. Scroll of Strength IV 10310 beside Juju Power 12451 is dimmed
with "Strength overwritten by Juju Power".

The badges read the raid buffs the buff generator writes into `GENERATED_OVERWRITING_BUFFS`
(`ui/features/settings/model/buffs_debuffs_auto_gen.ts`), each with the amounts the raid input applies.
Arcane Intellect counts as on for every mage whatever the input says, since the sim turns it on
(`turnedOnBySim`, `AddRaidBuffs` in `sim/mage/mage.go`). The inputs with a badge follow the raid buffs
(`OVERWRITTEN_PICKER_FIELDS`).

A stun explosive carries the same badge while the encounter holds a stun-immune target, which takes none
of its damage (EV-0088). A target is stun-immune at level 63 or above, a level of 0 counting as 63, as the sim
sets `StunImmune` (`sim/core/target.go`). The generator sets `stun` on an explosive when the spell of one of
its on-use rows has the stun mechanic (`ShippedConsumable`), as `NewSpellDataExplosive` flags it.
The tooltip names each immune target once (`stunImmuneOf`). The swatch is dimmed when every target is
immune and stays lit when only some are. The open list says the same after the name of each stun explosive. The
explosive inputs follow the encounter's targets (`EXPLOSIVE_PICKER_FIELDS`).

A potion has three pickers, Offensive, Defensive and Resource, and each offers the
potions whose `potion_classes` hold its class. `AddPotionClasses` (`tools/database/consumable_potion_classes.go`) fills
them after `AddUnparsedStats`, with these classes:

- A gain of mana, rage or energy the potion builder models is resource.
- A heal or absorb is defensive.
- Damage to enemies is offensive (`shared.ConsumableDamages`: Dragonfire Potion, Caustic Smog Potion).
- The stats the potion grants, its mob type stats among them, take the class the major cooldown manager files the
  buff under (`core.CooldownTypeOf`). Any of `core.SurvivalStats` is defensive, only `core.ManaStats` is resource,
  and anything else is offensive.
- A hit or crit percent is offensive.

A potion of several classes, such as Major Rejuvenation Potion or Mighty Rage Potion, is offered in each, and one of no
class fails `gen_db`. A picker keeps offering the potion already picked, so a pick outside its class can be seen and
cleared. Everything else is picked any number at a time into the spec's `extra_ids`. Most such consumables sit in
the Miscellaneous section. An explosive with a cooldown of its own beside the shared one (Goblin Sapper Charge 10646)
sits beside the explosive picker instead.

The Miscellaneous section offers its ungrouped consumables in one add list, the offensive ones first, and shows a row
for each one that is on. `AddPotionClasses` classes the miscellaneous types (`ConsumableTypeOther`, `Device`,
`Herb`, `Bandage` and `Unknown`) as it classes a potion, with three differences:

- Stamina counts as the health it brings.
- An aura of dodge, parry or block chance or of Defense skill counts as defensive (Bloodkelp Elixir of Dodging
  22192, Elderberry Pie 23435).
- A consumable the rest leave with no class is offensive (Swiftfeather Token 1400's melee haste).

A consumable whose classes are Defensive alone counts as defensive, any other as offensive.

The generator writes the type (`Consumable.ToProto` in `tools/database/dbc/consumable.go`) from the
category the first on-use row shares. That category is also the consumable's `category_id`. It is the item row's
category, or the spell's where the item row states none. The type follows these rules:

- An imbue is typed by what it does.
- An explosive is what shares the explosives' category 24 and routes as damage (`IsExplosive` in
  `tools/database/gen_consumables.go`, which db.json's type and the explosive registrations both read). So the
  explosive picker offers nothing else: Bag of Marbles 1191 shares the category and deals no damage.
- Category 4 makes a potion (Potion of Demon Slaying 9224 is an Elixir-subclass item and only its spell 11406
  names the category).
- Category 1153 makes a conjured item (Demonic Rune 12662 is not even a Consumable-class item).
- Food and drink categories 11 and 59 make food of what its subclass leaves neither a potion, a flask nor an
  elixir.
- Everything else takes its item subclass.

A picker offers a consumable when all of these hold (`offeredTo` in
`ui/features/settings/model/consumables.ts`):

- the class, profession and race the game files allow it (`consumableAllowed`: `class_allowlist`,
  `required_profession` at `req_prof_rank`, `race_allowlist`, the last read from
  `ItemSparse.AllowableRace` by the generator).
- its required level reaches the filter's minimum for its type, or the spec's `consumablesAtAnyLevel` names it. Both
  shaman DPS specs name Elixir of Fire Power 6373, the only fire damage elixir, whose level is below the default minimum.
  The mage names Scroll of Imbue Striking 277486, whose level 16 is far below the weapon imbues' 40.
- it does something for the stats the consumables stat filter shows (`isConsumableRelevant`). It grants one of
  them or a percent among them, or it restores a resource they use. A consumable that grants none of these counts
  when it has an effect of another kind (damage, an absorb, a weapon enchant). One that damages enemies counts for
  every spec whatever its type, such as Oil of Immolation, an Other with no stat. The generator sets `damages` on
  every consumable that routes as damage. A stat it grants only against some mob types or in some zones counts as
  granted.
- for an imbue, the hand's item fits the enchant's weapon subclass and inventory type masks
  (`handTakesImbue`), so a shield coating shows on a shield.

The stat filter starts from the stats the spec weighs consumables by and the stats it displays, as
the buffs' filter does. Its scope is `consumableFilterScope`: `consumableStatsOf` over the spec's `epStats`, its
displayed stats and `consumableStats`. Stamina brings health and the resistances, and Attack Power brings flat
physical damage. The percents `consumablePseudoStatsOf` names join the filter. The player can show or hide
any stat some consumable grants. A warrior weighs no Stamina but displays it, so the Stamina scrolls
and the rums start shown. The potions and conjured items a sim request lists
(`relevantConsumableIds`) still follow the weighed stats alone. A consumable already picked stays offered, marked as
kept, below the minimum level or with its stats hidden. The player can then see and clear it.

Each picker and each row of toggles orders its consumables by EP at the player's weights, highest first
(`orderedByEp`). The EP counts their stats and percents. A mob type stat counts only while the encounter's first
target is of one of its mob types. A zone stat counts only while the encounter is in one of its zones. A consumable
that grants nothing countable there (a proc, a restore, damage, a stat against other mob types or in other zones)
comes after every one that does. Ties go by required level, highest first, then by name.

A group's picker orders by the stats and percents all its consumables grant before their EP (`sharedAmountOf`). In
the Strength picker, Juju Power's 30 Strength goes above Elixir of Ferocity's 18 Strength and 18 Agility at any
weights. Elixir of Ferocity and Elixir of Brute Force tie on their 18 Strength, and their EP orders them.

`Player.getConsumes(true)` sends the potions and conjured items relevant to the spec's own stats as
the spec's lists, whatever the filter shows (`relevantConsumableIds`). Of the ranks of one name that
end in a numeral, it lists only the highest the player could use. If the class or the profession rules out the
top rank, the rank below it is listed. The UI keeps the rows and their text.

`gen_db -gen=db` writes `ui/features/settings/model/consumables_auto_gen.ts` in the same pass as db.json.
It holds one named export per shipped consumable, carrying its item id (`MightyRagePotion = { id: 13442 }`).
Presets name consumables through it, so a preset cannot name one db.json does not ship. A name several
items share takes each item's id (`MajorHealthstone9421`).

## The browser path

`lib.wasm` is built without the database. Each request carries the consumables it needs in the player's
`database`, which `extendPlayerProtoWithMissingEffects` (`ui/sim/proto/proto_migration.ts`) fills from
the UI's db.json. It covers every id field and every id list of the `ConsumesSpec` (the potions, the conjured
items, `elixir_ids` and `extra_ids`). A consumable travels whole, its item effects and temporary
enchant with it.

`TestRequestCarriesEveryConsumableThePresetSelects` (`sim/core`, `with_db`) runs a warrior once with every
consumable loaded and once with only those a request carries, and checks both apply the same.
