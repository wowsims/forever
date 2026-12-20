package core

import "github.com/wowsims/forever/sim/core/stats"

// This function should do 3 things:
//  1. Set the Outcome of the hit effect.
//  2. Update spell outcome metrics.
//  3. Modify the damage if necessary.
type OutcomeApplier func(sim *Simulation, result *SpellResult, attackTable *AttackTable)

func (spell *Spell) OutcomeAlwaysHit(sim *Simulation, result *SpellResult, _ *AttackTable) {
	spell.SpellMetrics[result.Target.UnitIndex].countHit(result.Outcome)
	result.Outcome = OutcomeHit
}

// Hit without Hits++ counter
func (spell *Spell) OutcomeAlwaysHitNoHitCounter(_ *Simulation, result *SpellResult, _ *AttackTable) {
	result.Outcome = OutcomeHit
}

func (spell *Spell) OutcomeAlwaysMiss(_ *Simulation, result *SpellResult, _ *AttackTable) {
	result.Outcome = OutcomeMiss
	result.Damage = 0
	spell.SpellMetrics[result.Target.UnitIndex].Misses++
}

func (dot *Dot) OutcomeTick(sim *Simulation, result *SpellResult, _ *AttackTable) {
	dot.Spell.SpellMetrics[result.Target.UnitIndex].countTick(result.Outcome)
	result.Outcome = OutcomeHit
}

func (dot *Dot) OutcomeTickMagicHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if dot.Spell.MagicHitCheck(sim, attackTable) {
		dot.Spell.SpellMetrics[result.Target.UnitIndex].countTick(result.Outcome)
		result.Outcome = OutcomeHit
	} else {
		result.Outcome = OutcomeMiss
		result.Damage = 0
		dot.Spell.SpellMetrics[result.Target.UnitIndex].TickMisses++
	}
}

func (spell *Spell) OutcomeMagicHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicHitAndCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMagicHitAndCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicHitAndCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMagicHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	if spell.MagicHitCheck(sim, attackTable) {
		partial := result.Outcome
		if spell.MagicCritCheck(sim, result.Target) {
			result.Outcome = OutcomeCrit
			result.Damage *= spell.CritDamageMultiplier(attackTable)
			if countHits {
				spell.SpellMetrics[result.Target.UnitIndex].countCrit(partial)
			}
		} else {
			result.Outcome = OutcomeHit
			if countHits {
				spell.SpellMetrics[result.Target.UnitIndex].countHit(partial)
			}
		}
	} else {
		result.Outcome = OutcomeMiss
		result.Damage = 0
		spell.SpellMetrics[result.Target.UnitIndex].Misses++
	}
}

// Rolls the hand's weapon miss, which physical and ranged hit lower, then the caster's spell crit, for the
// spell's own crit multiplier: a wand shot.
func (spell *Spell) OutcomeRangedHitAndMagicCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) {
		spell.outcomeMagicCrit(sim, result, attackTable, true)
	}
}

// Rolls the spell table's level-based miss, which physical and ranged hit lower and spell hit does not, then the
// crit chance a ranged attack of the caster has, for the spell's own crit multiplier.
func (spell *Spell) OutcomeMagicHitAndRangedCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	missChance := spell.spellChanceToMiss(attackTable, spell.physicalHitChance(attackTable, true))
	if !sim.Proc(1-missChance, "Magical Hit Roll") {
		spell.OutcomeAlwaysMiss(sim, result, attackTable)
		return
	}
	partial := result.Outcome
	if sim.RandomFloat("Physical Crit Roll") < spell.physicalCritChanceUnclamped(attackTable, &attackTable.Ranged, 0) {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.CritDamageMultiplier(attackTable)
		spell.SpellMetrics[result.Target.UnitIndex].countCrit(partial)
	} else {
		result.Outcome = OutcomeHit
		spell.SpellMetrics[result.Target.UnitIndex].countHit(partial)
	}
}

func (spell *Spell) OutcomeMagicCrit(sim *Simulation, result *SpellResult, at *AttackTable) {
	spell.outcomeMagicCrit(sim, result, at, true)
}
func (spell *Spell) OutcomeMagicCritNoHitCounter(sim *Simulation, result *SpellResult, at *AttackTable) {
	spell.outcomeMagicCrit(sim, result, at, false)
}
func (spell *Spell) outcomeMagicCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	partial := result.Outcome
	if spell.MagicCritCheck(sim, result.Target) {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.CritDamageMultiplier(attackTable)
		if countHits {
			spell.SpellMetrics[result.Target.UnitIndex].countCrit(partial)
		}
	} else {
		result.Outcome = OutcomeHit
		if countHits {
			spell.SpellMetrics[result.Target.UnitIndex].countHit(partial)
		}
	}
}

// Rolls no hit table and crits at the caster's class base spell crit alone, which no gear, buff or talent
// raises (EV-0324).
func (spell *Spell) OutcomeBaseSpellCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	partial := result.Outcome
	if sim.RandomFloat("Base Spell Crit Roll") < spell.Unit.baseSpellCritPercent/100 {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.critDamageMultiplier(attackTable, 2)
		spell.SpellMetrics[result.Target.UnitIndex].countCrit(partial)
	} else {
		result.Outcome = OutcomeHit
		spell.SpellMetrics[result.Target.UnitIndex].countHit(partial)
	}
}

// A tick that rolls no hit and crits at the caster's class base spell crit alone, for 150% (EV-0326).
func (spell *Spell) OutcomeTickBaseSpellCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	partial := result.Outcome
	if sim.RandomFloat("Base Spell Crit Roll") < spell.Unit.baseSpellCritPercent/100 {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.critDamageMultiplier(attackTable, 1.5)
		spell.SpellMetrics[result.Target.UnitIndex].countCritTick(partial)
	} else {
		result.Outcome = OutcomeHit
		spell.SpellMetrics[result.Target.UnitIndex].countTick(partial)
	}
}

func (spell *Spell) OutcomeHealing(_ *Simulation, result *SpellResult, _ *AttackTable) {
	spell.outcomeHealing(nil, result, nil, true)
}
func (spell *Spell) OutcomeHealingNoHitCounter(_ *Simulation, result *SpellResult, _ *AttackTable) {
	spell.outcomeHealing(nil, result, nil, false)
}
func (spell *Spell) outcomeHealing(_ *Simulation, result *SpellResult, _ *AttackTable, countHits bool) {
	result.Outcome = OutcomeHit
	if countHits {
		spell.SpellMetrics[result.Target.UnitIndex].Hits++
	}
}

func (spell *Spell) OutcomeHealingCrit(sim *Simulation, result *SpellResult, _ *AttackTable) {
	spell.outcomeHealingCrit(sim, result, nil, true)
}
func (spell *Spell) OutcomeHealingCritNoHitCounter(sim *Simulation, result *SpellResult, _ *AttackTable) {
	spell.outcomeHealingCrit(sim, result, nil, false)
}
func (spell *Spell) outcomeHealingCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	if spell.HealingCritCheck(sim, result.Target) {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.CritDamageMultiplier(attackTable)
		if countHits {
			spell.SpellMetrics[result.Target.UnitIndex].Crits++
		}
	} else {
		result.Outcome = OutcomeHit
		if countHits {
			spell.SpellMetrics[result.Target.UnitIndex].Hits++
		}
	}
}

func (spell *Spell) OutcomeTickMagicHitNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if spell.MagicHitCheck(sim, attackTable) {
		result.Outcome = OutcomeHit
	} else {
		result.Outcome = OutcomeMiss
		result.Damage = 0
	}
}

func (spell *Spell) OutcomeTickPhysicalCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if spell.PhysicalCritCheck(sim, attackTable) {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.CritDamageMultiplier(attackTable)
		spell.SpellMetrics[result.Target.UnitIndex].CritTicks++
	} else {
		result.Outcome = OutcomeHit
		spell.SpellMetrics[result.Target.UnitIndex].Ticks++
	}
}

// A tick of a damage over time whose hit was rolled when it was applied: only the spell crit.
func (spell *Spell) OutcomeTickMagicCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeTickCrit(result, attackTable, spell.MagicCritCheck(sim, result.Target))
}
func (spell *Spell) outcomeTickCrit(result *SpellResult, attackTable *AttackTable, crit bool) {
	partial := result.Outcome
	if crit {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.CritDamageMultiplier(attackTable)
		spell.SpellMetrics[result.Target.UnitIndex].countCritTick(partial)
	} else {
		result.Outcome = OutcomeHit
		spell.SpellMetrics[result.Target.UnitIndex].countTick(partial)
	}
}

// A heal tick rolls no hit, only the healing crit.
func (spell *Spell) OutcomeTickHealingCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if spell.HealingCritCheck(sim, result.Target) {
		result.Outcome = OutcomeCrit
		result.Damage *= spell.CritDamageMultiplier(attackTable)
		spell.SpellMetrics[result.Target.UnitIndex].CritTicks++
	} else {
		result.Outcome = OutcomeHit
		spell.SpellMetrics[result.Target.UnitIndex].Ticks++
	}
}

func (spell *Spell) OutcomeTickMagicHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if spell.MagicHitCheck(sim, attackTable) {
		spell.OutcomeTickMagicCrit(sim, result, attackTable)
	} else {
		result.Outcome = OutcomeMiss
		result.Damage = 0
		spell.SpellMetrics[result.Target.UnitIndex].TickMisses++
	}
}

func (spell *Spell) OutcomeMagicHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicHit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMagicHitNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMagicHit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMagicHit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	if spell.MagicHitCheck(sim, attackTable) {
		partial := result.Outcome
		result.Outcome = OutcomeHit
		if countHits {
			spell.SpellMetrics[result.Target.UnitIndex].countHit(partial)
		}
	} else {
		result.Outcome = OutcomeMiss
		result.Damage = 0
		spell.SpellMetrics[result.Target.UnitIndex].Misses++
	}
}

func (spell *Spell) OutcomeMeleeWhite(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWhite(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeWhiteNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWhite(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeWhite(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	unit := spell.Unit
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0
	if unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMiss(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableGlance(sim, spell, attackTable, roll, &chance) &&
			!result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableCrit(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	} else {
		if !result.applyAttackTableMiss(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableGlance(sim, spell, attackTable, roll, &chance) &&
			!result.applyAttackTableCrit(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (spell *Spell) OutcomeMeleeSpecialHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialHit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeSpecialHitNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialHit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialHit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	unit := spell.Unit
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance) {
			result.applyAttackTableHit(spell, countHits)
		}
	} else {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

// The table of a school-damage special (effect 2): block and crit roll separately, so a blocked hit
// can crit. A weapon-damage special (effects 17, 31, 58, 121) takes the weapon variant, where a block
// stops the crit as on white hits. The damage effect type picks between them.
func (spell *Spell) OutcomeMeleeSpecialHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialHitAndCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeSpecialHitAndCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialHitAndCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	unit := spell.Unit
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance) {
			if result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
				result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits)
			} else {
				if !result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) {
					result.applyAttackTableHit(spell, countHits)
				}
			}
		}
	} else {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (spell *Spell) OutcomeMeleeWeaponSpecialNoParry(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialNoParry(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeWeaponSpecialNoParryNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialNoParry(sim, result, attackTable, false)
}

func (spell *Spell) outcomeMeleeWeaponSpecialNoParry(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	if spell.Unit.PseudoStats.InFrontOfTarget {
		roll := sim.RandomFloat("White Hit Table")
		chance := 0.0

		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	} else {
		spell.outcomeMeleeSpecialHitAndCrit(sim, result, attackTable, countHits)
	}
}

func (spell *Spell) OutcomeMeleeWeaponSpecialHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialHitAndCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeWeaponSpecialHitAndCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialHitAndCrit(sim, result, attackTable, false)
}

// Like OutcomeMeleeSpecialHitAndCrit, but blocks prevent crits (all weapon damage based attacks).
func (spell *Spell) outcomeMeleeWeaponSpecialHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	if spell.Unit.PseudoStats.InFrontOfTarget {
		roll := sim.RandomFloat("White Hit Table")
		chance := 0.0

		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) &&
			!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	} else {
		spell.outcomeMeleeSpecialHitAndCrit(sim, result, attackTable, countHits)
	}
}

func (spell *Spell) OutcomeMeleeWeaponSpecialNoCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialNoCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeWeaponSpecialNoCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeWeaponSpecialNoCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeWeaponSpecialNoCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	unit := spell.Unit
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableParry(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	} else {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableDodge(spell, attackTable, roll, &chance) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (spell *Spell) OutcomeMeleeSpecialCritOnly(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialCritOnly(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeSpecialCritOnlyNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialCritOnly(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialCritOnly(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	if !result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

func (spell *Spell) OutcomeMeleeSpecialBlockAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialBlockAndCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeMeleeSpecialBlockAndCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeMeleeSpecialBlockAndCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeMeleeSpecialBlockAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {

	if spell.Unit.PseudoStats.InFrontOfTarget {
		roll := sim.RandomFloat("White Hit Table")
		chance := 0.0
		if result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) {
			return
		}
	}
	if !result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

func (spell *Spell) OutcomeRangedHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeRangedHitNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeRangedHit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) {
		result.applyAttackTableHit(spell, countHits)
	}
}

func (spell *Spell) OutcomeRangedHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHitAndCrit(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeRangedHitAndCritNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHitAndCrit(sim, result, attackTable, false)
}
func (spell *Spell) outcomeRangedHitAndCrit(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if spell.Unit.PseudoStats.InFrontOfTarget {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) {
			if result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
				result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits)
			} else {
				if !result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) {
					result.applyAttackTableHit(spell, countHits)
				}
			}
		}
	} else {
		if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
			!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (spell *Spell) OutcomeRangedHitAndCritNoBlock(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHitAndCritNoBlock(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeRangedHitAndCritNoBlockNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedHitAndCritNoBlock(sim, result, attackTable, false)
}
func (spell *Spell) outcomeRangedHitAndCritNoBlock(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("White Hit Table")
	chance := 0.0

	if !result.applyAttackTableMissNoDWPenalty(spell, attackTable, roll, &chance) &&
		!result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

func (spell *Spell) OutcomeRangedCritOnly(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedCritOnly(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeRangedCritOnlyNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeRangedCritOnly(sim, result, attackTable, false)
}
func (spell *Spell) outcomeRangedCritOnly(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	// Block already checks for this, but we can skip the RNG roll which is expensive.
	if spell.Unit.PseudoStats.InFrontOfTarget {
		roll := sim.RandomFloat("White Hit Table")
		chance := 0.0

		if result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits)
		} else {
			if !result.applyAttackTableBlock(spell, attackTable, roll, &chance, countHits) {
				result.applyAttackTableHit(spell, countHits)
			}
		}
	} else {
		if !result.applyAttackTableCritSeparateRoll(sim, spell, attackTable, countHits) {
			result.applyAttackTableHit(spell, countHits)
		}
	}
}

func (spell *Spell) OutcomeEnemyMeleeWhite(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeEnemyMeleeWhite(sim, result, attackTable, true)
}
func (spell *Spell) OutcomeEnemyMeleeWhiteNoHitCounter(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	spell.outcomeEnemyMeleeWhite(sim, result, attackTable, false)
}
func (spell *Spell) outcomeEnemyMeleeWhite(sim *Simulation, result *SpellResult, attackTable *AttackTable, countHits bool) {
	roll := sim.RandomFloat("Enemy White Hit Table")
	chance := 0.0

	if !result.applyEnemyAttackTableMiss(spell, attackTable, roll, &chance) &&
		!result.applyEnemyAttackTableDodge(spell, attackTable, roll, &chance) &&
		!result.applyEnemyAttackTableParry(spell, attackTable, roll, &chance) &&
		!result.applyEnemyAttackTableBlock(sim, spell, attackTable, roll, &chance) &&
		!result.applyEnemyAttackTableCrit(spell, attackTable, roll, &chance, countHits) &&
		!result.applyEnemyAttackTableCrush(spell, attackTable, roll, &chance, countHits) {
		result.applyAttackTableHit(spell, countHits)
	}
}

// An enemy's melee special: missed, dodged, parried or blocked as a swing is, the dual-wield miss
// included, and it never crushes or crits (EV-0294).
func (spell *Spell) OutcomeEnemyMeleeSpecial(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	roll := sim.RandomFloat("Enemy Special Hit Table")
	chance := 0.0

	if !result.applyEnemyAttackTableMiss(spell, attackTable, roll, &chance) &&
		!result.applyEnemyAttackTableDodge(spell, attackTable, roll, &chance) &&
		!result.applyEnemyAttackTableParry(spell, attackTable, roll, &chance) &&
		!result.applyEnemyAttackTableBlock(sim, spell, attackTable, roll, &chance) {
		result.applyAttackTableHit(spell, true)
	}
}

// An enemy's spell that always lands. Spell blocks in EV-0228.
func (spell *Spell) OutcomeEnemySpellHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if result.Target.PseudoStats.CanBlockSpells {
		chance := 0.0
		if result.applyEnemyAttackTableBlock(sim, spell, attackTable, sim.RandomFloat("Enemy Spell Block"), &chance) {
			return
		}
	}
	spell.OutcomeAlwaysHit(sim, result, attackTable)
}

// An enemy's binary spell: the target's resistance resists it in full or not at all, then it lands as
// OutcomeEnemySpellHit does (EV-0294).
func (spell *Spell) OutcomeEnemyBinarySpellHit(sim *Simulation, result *SpellResult, attackTable *AttackTable) {
	if !spell.MagicHitCheck(sim, attackTable) {
		result.Outcome = OutcomeMiss
		spell.SpellMetrics[result.Target.UnitIndex].Misses++
		result.Damage = 0
		return
	}
	spell.OutcomeEnemySpellHit(sim, result, attackTable)
}

func (spell *Spell) GetPhysicalMissChance(attackTable *AttackTable) float64 {
	missChance := attackTable.Hand(spell).BaseMissChance - spell.PhysicalHitChance(attackTable)

	if spell.Unit.AutoAttacks.IsDualWielding && !spell.Unit.PseudoStats.DisableDWMissPenalty {
		missChance += 0.19
	}

	return max(0, missChance)
}

func (result *SpellResult) applyAttackTableMiss(spell *Spell, attackTable *AttackTable, roll float64, chance *float64) bool {
	*chance = spell.GetPhysicalMissChance(attackTable)
	if roll < *chance {
		result.Outcome = OutcomeMiss
		spell.SpellMetrics[result.Target.UnitIndex].Misses++
		result.Damage = 0
		return true
	}
	return false
}

// The weapon miss that specials and ranged attacks roll: the hand's miss less physical hit, without the
// dual-wield penalty of auto attacks.
func (spell *Spell) physicalMissChanceNoDWPenalty(attackTable *AttackTable) float64 {
	return max(0, attackTable.Hand(spell).BaseMissChance-spell.PhysicalHitChance(attackTable))
}

func (result *SpellResult) applyAttackTableMissNoDWPenalty(spell *Spell, attackTable *AttackTable, roll float64, chance *float64) bool {
	*chance = spell.physicalMissChanceNoDWPenalty(attackTable)

	if roll < *chance {
		result.Outcome = OutcomeMiss
		spell.SpellMetrics[result.Target.UnitIndex].Misses++
		result.Damage = 0
		return true
	}
	return false
}

// A block lands like the hit or crit it stands in for, so it is counted only where they are.
func (result *SpellResult) applyAttackTableBlock(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	*chance += result.Target.GetTotalBlockChanceAsDefender(spell, attackTable)
	if roll < *chance {
		isPartialResist := result.DidResist()
		isPierced := result.DidPierce()
		result.Outcome |= OutcomeBlock
		if countHits {
			if result.DidCrit() {
				spell.SpellMetrics[result.Target.UnitIndex].Crits--
				spell.SpellMetrics[result.Target.UnitIndex].BlockedCrits++

				if isPartialResist {
					spell.SpellMetrics[result.Target.UnitIndex].ResistedCrits--
				}
				if isPierced {
					spell.SpellMetrics[result.Target.UnitIndex].PiercedCrits--
				}
			} else {
				spell.SpellMetrics[result.Target.UnitIndex].Blocks++
			}
		}
		// Physical abilities tagged with "Completely Blocked" are fully blocked every time
		if spell.Flags.Matches(SpellFlagBinary) {
			result.BlockedDamage = result.Damage
		} else {
			result.BlockedDamage = min(result.Damage, result.Target.BlockDamageReduction())
		}
		result.Damage -= result.BlockedDamage
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableDodge(spell *Spell, attackTable *AttackTable, roll float64, chance *float64) bool {
	*chance += result.Target.GetTotalDodgeChanceAsDefender(spell, attackTable)

	if roll < *chance {
		result.Outcome = OutcomeDodge
		spell.SpellMetrics[result.Target.UnitIndex].Dodges++
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableParry(spell *Spell, attackTable *AttackTable, roll float64, chance *float64) bool {
	*chance += result.Target.GetTotalParryChanceAsDefender(spell, attackTable)

	if roll < *chance {
		result.Outcome = OutcomeParry
		spell.SpellMetrics[result.Target.UnitIndex].Parries++
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableGlance(sim *Simulation, spell *Spell, attackTable *AttackTable, roll float64, chance *float64) bool {
	hand := attackTable.Hand(spell)
	*chance += hand.BaseGlanceChance

	if roll < *chance {
		result.Outcome = OutcomeGlance
		spell.SpellMetrics[result.Target.UnitIndex].Glances++
		result.Damage *= hand.GlanceMultiplierMin + sim.RandomFloat("Glance Roll")*(hand.GlanceMultiplierMax-hand.GlanceMultiplierMin)
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableCrit(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	*chance += spell.PhysicalCritChance(attackTable)

	if roll < *chance {
		partial := result.Outcome
		result.Outcome = OutcomeCrit
		if countHits {
			spell.SpellMetrics[result.Target.UnitIndex].countCrit(partial)
		}
		result.Damage *= spell.CritDamageMultiplier(attackTable)
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableCritSeparateRoll(sim *Simulation, spell *Spell, attackTable *AttackTable, countHits bool) bool {
	if spell.PhysicalCritCheck(sim, attackTable) {
		partial := result.Outcome
		result.Outcome = OutcomeCrit
		if countHits {
			spell.SpellMetrics[result.Target.UnitIndex].countCrit(partial)
		}
		result.Damage *= spell.CritDamageMultiplier(attackTable)
		return true
	}
	return false
}

func (result *SpellResult) applyAttackTableHit(spell *Spell, countHits bool) {
	partial := result.Outcome
	result.Outcome = OutcomeHit
	if countHits {
		spell.SpellMetrics[result.Target.UnitIndex].countHit(partial)
	}
}

func (result *SpellResult) applyEnemyAttackTableMiss(spell *Spell, attackTable *AttackTable, roll float64, chance *float64) bool {
	missChance := result.Target.GetTotalChanceToBeMissedAsDefender(spell, attackTable) - spell.Unit.GetStat(stats.PhysicalHitPercent)/100

	if spell.Unit.AutoAttacks.IsDualWielding && !spell.Unit.PseudoStats.DisableDWMissPenalty {
		missChance += 0.19
	}
	*chance += max(0, missChance)

	if roll < *chance {
		result.Outcome = OutcomeMiss
		spell.SpellMetrics[result.Target.UnitIndex].Misses++
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableBlock(sim *Simulation, spell *Spell, attackTable *AttackTable, roll float64, chance *float64) bool {
	if !result.Target.PseudoStats.CanBlock || result.Target.PseudoStats.Stunned {
		return false
	}
	// A non-physical swing is blocked only by a target that can block spells, and the block takes the
	// same block value off.
	if !spell.SpellSchool.Matches(SpellSchoolPhysical) && !result.Target.PseudoStats.CanBlockSpells {
		return false
	}

	*chance += result.Target.GetTotalBlockChanceAsDefender(spell, attackTable)
	if roll < *chance {
		result.Outcome |= OutcomeBlock
		spell.SpellMetrics[result.Target.UnitIndex].Blocks++

		if result.Target.Blockhandler != nil {
			beforeBlock := result.Damage
			result.Target.Blockhandler(sim, spell, result)
			result.BlockedDamage = beforeBlock - result.Damage
			return true
		}

		result.BlockedDamage = min(result.Damage, result.Target.BlockDamageReduction())
		result.Damage -= result.BlockedDamage

		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableDodge(spell *Spell, attackTable *AttackTable, roll float64, chance *float64) bool {
	if result.Target.PseudoStats.Stunned {
		return false
	}

	*chance += max(result.Target.GetTotalDodgeChanceAsDefender(spell, attackTable), 0.0)

	if roll < *chance {
		result.Outcome = OutcomeDodge
		spell.SpellMetrics[result.Target.UnitIndex].Dodges++
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableParry(spell *Spell, attackTable *AttackTable, roll float64, chance *float64) bool {
	if !result.Target.PseudoStats.CanParry || result.Target.PseudoStats.Stunned {
		return false
	}

	*chance += result.Target.GetTotalParryChanceAsDefender(spell, attackTable)

	if roll < *chance {
		result.Outcome = OutcomeParry
		spell.SpellMetrics[result.Target.UnitIndex].Parries++
		result.Damage = 0
		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableCrit(spell *Spell, attackTable *AttackTable, roll float64, chance *float64, countHits bool) bool {
	critPercent := spell.Unit.stats[stats.PhysicalCritPercent] + spell.BonusCritPercent
	if spell.ProcMask.Matches(ProcMaskRanged) {
		critPercent += spell.Unit.stats[stats.RangedCritPercent]
	}
	*chance += getCritChance(critPercent/100-attackTable.Hand(spell).MeleeCritSuppression, result.Target)

	if roll < *chance {
		partial := result.Outcome
		result.Outcome = OutcomeCrit
		if countHits {
			spell.SpellMetrics[result.Target.UnitIndex].countCrit(partial)
		}
		result.Damage *= 2
		return true
	}
	return false
}

func (result *SpellResult) applyEnemyAttackTableCrush(spell *Spell, at *AttackTable, roll float64, chance *float64, countHits bool) bool {
	if !at.Attacker.PseudoStats.CanCrush {
		return false
	}

	crushChance := at.BaseCrushChance
	*chance += max(0, crushChance)

	if roll < *chance {
		result.Outcome = OutcomeCrush
		if countHits {
			spell.SpellMetrics[result.Target.UnitIndex].Crushes++
		}
		result.Damage *= 1.5
		return true
	}
	return false
}

func (spell *Spell) OutcomeExpectedTick(_ *Simulation, _ *SpellResult, _ *AttackTable) {
	// result.Damage *= 1
}
func (spell *Spell) OutcomeExpectedMagicAlwaysHit(_ *Simulation, _ *SpellResult, _ *AttackTable) {
	// result.Damage *= 1
}
func (spell *Spell) OutcomeExpectedMagicHit(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	averageMultiplier := 1.0
	averageMultiplier -= spell.SpellChanceToMiss(attackTable)

	result.Damage *= averageMultiplier
}

func (spell *Spell) OutcomeExpectedMagicCrit(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	averageMultiplier := 1.0
	averageMultiplier += spell.SpellCritChance(result.Target) * (spell.CritDamageMultiplier(attackTable) - 1)

	result.Damage *= averageMultiplier
}

func (spell *Spell) OutcomeExpectedMagicHitAndCrit(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	averageMultiplier := 1.0
	averageMultiplier -= spell.SpellChanceToMiss(attackTable)
	averageMultiplier += averageMultiplier * spell.SpellCritChance(result.Target) * (spell.CritDamageMultiplier(attackTable) - 1)

	result.Damage *= averageMultiplier
}

func (spell *Spell) OutcomeExpectedPhysicalCrit(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	averageMultiplier := 1.0
	averageMultiplier += spell.PhysicalCritChance(attackTable) * (spell.CritDamageMultiplier(attackTable) - 1)

	result.Damage *= averageMultiplier
}

func (spell *Spell) OutcomeExpectedMeleeWhite(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	hand := attackTable.Hand(spell)
	white := spell.whiteHitTable(result.Target, attackTable)
	critChance := min(spell.PhysicalCritChance(attackTable), white.critRoom())
	averageMultiplier := 1.0 - white.miss - white.dodge - white.parry + (spell.CritDamageMultiplier(attackTable)-1)*critChance - white.glance*(1.0-(hand.GlanceMultiplierMin+hand.GlanceMultiplierMax)/2) - white.block*result.blockedFraction()
	result.Damage *= averageMultiplier
}

// The chances a white melee hit rolls before crit, as fractions. Parry and block only from the front.
type whiteHitTable struct {
	miss, dodge, parry, glance, block float64
}

func (spell *Spell) whiteHitTable(target *Unit, attackTable *AttackTable) whiteHitTable {
	white := whiteHitTable{miss: spell.GetPhysicalMissChance(attackTable), glance: attackTable.Hand(spell).BaseGlanceChance}
	white.dodge, white.parry, white.block = spell.expectedDodgeParryBlock(target, attackTable)
	return white
}

func (white whiteHitTable) critRoom() float64 {
	return 1.0 - white.miss - white.dodge - white.parry - white.glance - white.block
}

func (spell *Spell) OutcomeExpectedMeleeWeaponSpecialHitAndCrit(_ *Simulation, result *SpellResult, attackTable *AttackTable) {
	missChance := spell.physicalMissChanceNoDWPenalty(attackTable)
	dodgeChance, parryChance, blockChance := spell.expectedDodgeParryBlock(result.Target, attackTable)
	critChance := spell.PhysicalCritChance(attackTable)
	averageMultiplier := (1.0-missChance-dodgeChance-parryChance-blockChance)*(1.0+(spell.CritDamageMultiplier(attackTable)-1)*critChance) +
		blockChance*(1.0-result.blockedFraction())
	result.Damage *= averageMultiplier
}

// The dodge, parry and block chances an expected melee outcome subtracts, as the rolls read them. Parry and block
// only from the front.
func (spell *Spell) expectedDodgeParryBlock(target *Unit, attackTable *AttackTable) (dodge, parry, block float64) {
	dodge = target.GetTotalDodgeChanceAsDefender(spell, attackTable)
	if spell.Unit.PseudoStats.InFrontOfTarget {
		parry = target.GetTotalParryChanceAsDefender(spell, attackTable)
		block = target.GetTotalBlockChanceAsDefender(spell, attackTable)
	}
	return dodge, parry, block
}

func (result *SpellResult) blockedFraction() float64 {
	if result.Damage <= 0 {
		return 0
	}
	return min(result.Target.BlockDamageReduction(), result.Damage) / result.Damage
}
