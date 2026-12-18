package overrides

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
)

// Which kind of gear a GearProcRate names.
type GearKind uint8

const (
	GearItem     GearKind = iota + 1 // An item, by item id.
	GearEnchant                      // An enchant, by enchant effect id.
	GearSetBonus                     // A set bonus, by set id and piece count.
)

func (g GearKind) String() string {
	switch g {
	case GearItem:
		return "item"
	case GearEnchant:
		return "enchant"
	case GearSetBonus:
		return "set bonus"
	}
	return "unknown gear kind"
}

// The rate the gear tab and the tooltips show for hand-written gear whose code rolls something its rows do not
// state: it scales the chance by target type, halves it by area, adds a flat chance or splits the procs. The
// generator reads the gear's rate from its proc rows, and a row here replaces it. With no Kind the gear states no
// single rate and shows none. With one it shows Rate on Spell's tooltip line, and the rate times the factor
// against the factor's targets or in its areas. Gear listed unvalidated still shows its unvalidated rate, and gear
// missing its effect shows none. Only the generator reads this table. The sim rolls what its code rolls. Reason
// and Source weigh the same as an Override's.
type GearProcRate struct {
	Gear   GearKind
	ID     int32          // The item id, the enchant effect id or the set id.
	Pieces int32          // The set bonus's piece count; 0 on an item or an enchant.
	Kind   RateKind       // 0 where the gear states no single rate.
	Rate   float64        // Procs per minute, or a chance from 0 to 1, against any target and in any area.
	Spell  int32          // The proc spell the rate rolls on, whose tooltip line shows it; 0 with no Kind.
	Versus bool           // Spell's versus bonus multiplies the rate against its mob types and families.
	Area   core.AreaBonus // The factor on the rate in its areas; none outside them.
	Reason string
	Source string // "EV-<n>" (docs/evidence), "tooltip", "tbc-carryover", "vanilla-carryover" or "observed"; empty only with no Kind.
}

var GearProcRates = []GearProcRate{
	{
		Gear:   GearItem,
		ID:     11684,
		Kind:   RateChance,
		Rate:   0.03,
		Spell:  1301046,
		Versus: true,
		Reason: "Ironfoe: 3%, or the column's 6% against Orcs (NewTargetScaledChanceManager)",
		Source: "EV-0119",
	},
	{
		Gear:   GearItem,
		ID:     11815,
		Kind:   RateChance,
		Rate:   0.01,
		Spell:  15600,
		Versus: true,
		Reason: "Hand of Justice: 1%, or the column's 3% against Dwarves (NewTargetScaledChanceManager)",
		Source: "EV-0007",
	},
	{
		Gear:   GearItem,
		ID:     13243,
		Kind:   RatePPM,
		Rate:   0.5,
		Spell:  17350,
		Versus: true,
		Reason: "Argent Defender: 0.5 ppm on the attacker's swing interval, or twice that when an Undead strikes (NewAttackerSwingPPMManager)",
		Source: "EV-0126",
	},
	{
		Gear:   GearItem,
		ID:     11302,
		Kind:   RateChance,
		Rate:   0.02,
		Spell:  8397,
		Area:   core.AreaBonus{AreaTargets: core.AreaTargets{Areas: []proto.AreaType{proto.AreaType_AreaTypeWasteland, proto.AreaType_AreaTypeHaunted}}, Multiplier: 2},
		Reason: "Uther's Strength: half 8397's 4% column, or all of it in Wasteland and Haunted areas (R-0057)",
		Source: "tooltip",
	},
	{
		Gear:   GearItem,
		ID:     14557,
		Kind:   RateChance,
		Rate:   0.05,
		Spell:  20847,
		Area:   core.AreaBonus{AreaTargets: core.AreaTargets{Areas: []proto.AreaType{proto.AreaType_AreaTypeStrongholdsCities}}, Multiplier: 2},
		Reason: "The Lion Horn of Stormwind: half 20847's 10% column, or all of it in Strongholds and Cities (R-0057)",
		Source: "tooltip",
	},
	{
		Gear:   GearItem,
		ID:     19287,
		Kind:   RatePPM,
		Rate:   2,
		Spell:  23689,
		Area:   core.AreaBonus{AreaTargets: core.AreaTargets{Areas: []proto.AreaType{proto.AreaType_AreaTypeStrongholdsCities}}, Multiplier: 2},
		Reason: "Darkmoon Card: Heroism: the entry's 2 ppm, or twice that in Strongholds and Cities",
		Source: "vanilla-carryover",
	},
	{
		Gear:   GearItem,
		ID:     280032,
		Reason: "Bolt's Charged Eyeball: the row's 15%, and one shock in four lands on the wearer, the owner's ruling",
		Source: "EV-0202",
	},
	{
		Gear:   GearSetBonus,
		ID:     1,
		Pieces: 4,
		Kind:   RateChance,
		Rate:   0.072,
		Spell:  1301123,
		Reason: "The Gladiator 4-piece: 7.2% per landed melee hit, from one wearer (EV-0166); 1301123 states none",
		Source: "observed",
	},
	{
		Gear:   GearSetBonus,
		ID:     123,
		Pieces: 3,
		Kind:   RateChance,
		Rate:   0.107,
		Spell:  1299740,
		Reason: "Bloodmail Regalia 3-piece: 10.7% per landed white swing or Windfury hit, from shaman wearers only (EV-0167); 1299740 states none",
		Source: "observed",
	},
	{
		Gear:   GearSetBonus,
		ID:     122,
		Pieces: 3,
		Kind:   RateChance,
		Rate:   0.139,
		Spell:  1299737,
		Reason: "Necropile Raiment 3-piece: 13.9% per landed harmful spell (EV-0168); 1299737 states none",
		Source: "observed",
	},
}
