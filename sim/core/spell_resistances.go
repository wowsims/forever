package core

import (
	"math"

	"github.com/wowsims/forever/sim/core/stats"
)

func (result *SpellResult) applyResistances(sim *Simulation, spell *Spell, isPeriodic bool, attackTable *AttackTable) {
	resistanceMultiplier, outcome := spell.ResistanceMultiplier(sim, isPeriodic, attackTable)

	result.Damage *= resistanceMultiplier
	result.Outcome |= outcome

	result.ArmorAndResistanceMultiplier = resistanceMultiplier
}

// Modifies damage based on Armor or Magic resistances, depending on the damage type.
func (spell *Spell) ResistanceMultiplier(sim *Simulation, isPeriodic bool, attackTable *AttackTable) (float64, HitOutcome) {
	if spell.Flags.Matches(SpellFlagIgnoreResists) {
		return 1, OutcomeEmpty
	}

	if spell.SpellSchool.Matches(SpellSchoolPhysical) {
		// Periodic physical damage ignores armor unless flagged to meet all of it or a tenth of it.
		switch {
		case !isPeriodic || spell.Flags.Matches(SpellFlagApplyArmorReduction):
			return attackTable.GetArmorDamageModifier(spell), OutcomeEmpty
		case spell.Flags.Matches(SpellFlagTenthResistance):
			return attackTable.armorDamageModifier(0.1), OutcomeEmpty
		}
		return 1, OutcomeEmpty
	}

	// Magical resistance.
	if spell.Flags.Matches(SpellFlagNoPartialResist) {
		return 1, OutcomeEmpty
	}

	averageResist := attackTable.Defender.averageResist(spell, attackTable.Attacker, isPeriodic)
	// A binary spell that lands takes no partial resist but still rolls its Spell Piercing bonus, unless
	// the spell is flagged SpellFlagNoPartialResist (EV-0142).
	if averageResist == 0 || averageResist > 0 && spell.Flags.Matches(SpellFlagBinary) {
		return 1, OutcomeEmpty
	}

	chances := resistTenthsChances(math.Abs(averageResist))

	// An expected-damage call takes the roll's mean and draws nothing.
	if spell.expecting {
		share := 0.0
		for tenths, chance := range chances {
			share += chance * resistedShare(tenths)
		}
		return 1 - math.Copysign(share, averageResist), OutcomeEmpty
	}

	tenths := rollResistTenths(sim, chances)
	if tenths == 0 {
		return 1, OutcomeEmpty
	}
	share := resistedShare(tenths)
	if averageResist < 0 {
		return 1 + share, partialResistOutcome(-share)
	}
	return 1 - share, partialResistOutcome(share)
}

// Partial resist cap in EV-0142.
func resistedShare(tenths int) float64 {
	return min(0.1*float64(tenths), 0.75)
}

// The average share of a spell's damage the target resists. The resistance R left after Spell Piercing gives
// 0.75R / 5L, L being the caster's level (EV-0352). Piercing p beyond the resistance makes the share negative,
// -p / (p + 8L + 19), and the roll pays it out as bonus damage (EV-0142). A target above the caster's level resists
// no more for its level.
func (unit *Unit) averageResist(spell *Spell, attacker *Unit, isPeriodic bool) float64 {
	resistance := unit.resistanceAfterPiercing(spell, attacker)
	if resistance == 0 {
		return 0
	}

	var averageResist float64
	if resistance > 0 {
		// TODO: In-game testing required: whether the average itself stops at 75%. A level 60 player with 400
		// Fire resistance taking a level 60 mob's plain spell settles it: hits that lose 60% mean it does.
		// TODO: In-game testing required: whether a resistance share under 1% resists anything. A level 60 player
		// with 3 resistance (0.75%) against one with 4 (1%), each taking a level 60 mob's plain spell, settles it.
		averageResist = min(0.75*resistance/(5*float64(attacker.Level)), 1)
	} else {
		// TODO: 8L + 19 is a fit to the logs (EV-0091). ExpectedStat's ArmorConstant × 0.088 fits them nearly
		// as well; a level 60 log tells the two apart only with a large sample of direct hits.
		averageResist = resistance / (-resistance + 8*float64(attacker.Level) + 19)

		// The 1% cut in EV-0142.
		if averageResist > -0.01 {
			averageResist = 0
		}
	}

	// Tick resistance in EV-0092, EV-0142.
	// TODO: In-game testing required: whether piercing still lowers a positive resistance on a tick at a
	// tenth; the sim lets it.
	if isPeriodic && !spell.Flags.Matches(SpellFlagFullResistanceTicks) ||
		spell.Flags.Matches(SpellFlagTenthResistance) {
		averageResist = max(0, averageResist) / 10
	}

	return averageResist
}

// The target's resistance to a spell less the caster's Spell Piercing, negative where the piercing goes beyond it.
// The target's own resistance stops at 0, so a debuff that lowers it below 0 adds nothing. Holy has no
// resistance, so a spell with Holy among its schools meets none and takes no piercing.
func (unit *Unit) resistanceAfterPiercing(spell *Spell, attacker *Unit) float64 {
	if spell.SchoolIndex <= stats.SchoolIndexPhysical || spell.SpellSchool.Matches(SpellSchoolHoly) {
		return 0
	}

	// A spell of several schools meets the lowest resistance among them, each school's after its own
	// piercing.
	// TODO: In-game testing required: the lowest resistance against a mob that resists one school of a
	// Frostfire Bolt more than the other; the logs so far only show mobs with no resistance.
	resistance := math.Inf(1)
	for _, school := range singleSchools {
		if !spell.SpellSchool.Matches(school) {
			continue
		}
		stat, _ := school.ResistanceStat()
		schoolResistance := max(0, unit.GetStat(stat))
		if !spell.Flags.Matches(SpellFlagNoSpellPiercing) {
			schoolResistance -= attacker.stats[stats.SpellPiercing] + attacker.PseudoStats.SchoolSpellPiercing[school.SchoolIndex()]
		}
		resistance = min(resistance, schoolResistance)
	}
	return resistance
}

// A binary spell's base hit: the level-based hit, resisted in full with the target's average resist as the
// chance. Each point of Spell Piercing beyond the target's resistance takes 1/6% of miss off instead, at every
// target level, the piercing too small to give bonus damage under the 1% cut included (EV-0301).
func (unit *Unit) binaryHitChance(spell *Spell, attacker *Unit, baseMissChance float64) float64 {
	if resistance := unit.resistanceAfterPiercing(spell, attacker); resistance <= 0 {
		return 1 - max(0, baseMissChance+resistance/600)
	}
	return (1 - baseMissChance) * (1 - unit.averageResist(spell, attacker, false))
}

// The chance of each step of the partial resist roll, in tenths of the damage, around the average
// share a. Up to a = 10% it gives 0, 1 or 2 tenths at 1 - 7.5a, 5a and 2.5a. From 90% it gives the same mirrored
// from 10 tenths. In between it gives each 10% step x within 20% of a at 0.5 - 2.5|x - a|.
func resistTenthsChances(a float64) (chances [11]float64) {
	switch {
	case a <= 0.1:
		chances[0], chances[1], chances[2] = 1-7.5*a, 5*a, 2.5*a
	case a >= 0.9:
		chances[10], chances[9], chances[8] = 1-7.5*(1-a), 5*(1-a), 2.5*(1-a)
	default:
		for tenths := range chances {
			chances[tenths] = max(0, 0.5-2.5*math.Abs(float64(tenths)/10-a))
		}
	}
	return chances
}

// One draw of the roll, taking the steps from 0 up.
func rollResistTenths(sim *Simulation, chances [11]float64) int {
	roll := sim.RandomFloat("Partial Resist")
	cumulative, last := 0.0, 0
	for tenths, chance := range chances {
		if chance <= 0 {
			continue
		}
		cumulative += chance
		last = tenths
		if roll < cumulative {
			return tenths
		}
	}
	return last
}

func (at *AttackTable) GetArmorDamageModifier(spell *Spell) float64 {
	return at.armorDamageModifier(1)
}

// The share of a hit left after armorShare of the defender's armor, taken of what the attacker's ignore
// factor and armor penetration leave.
func (at *AttackTable) armorDamageModifier(armorShare float64) float64 {
	if at.IgnoreArmor {
		return 1.0
	}

	ignoreArmorFactor := Clamp(at.ArmorIgnoreFactor, 0.0, 1.0)

	armorConstant := 400 + 85*float64(at.Attacker.Level)
	defenderArmor := at.Defender.Armor() - (at.Defender.Armor() * ignoreArmorFactor)
	// TODO: Forever possibly has different rules as there is Armor Piercing Flat and % values
	defenderArmor = max(defenderArmor-at.Attacker.stats[stats.ArmorPenetration], 0) * armorShare
	// Damage reduction from armor is capped at 75%.
	return max(1-defenderArmor/(defenderArmor+armorConstant), 0.25)
}
