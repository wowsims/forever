package rogue

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Rank 8 is the last rank the trainer teaches; rank 9 comes from the Manual of Eviscerate IX book.
var eviscerateTrainerRank = spellData.Eviscerate.Trained().Highest()
var eviscerateBookRank = spellData.Eviscerate.BookRank()

// Build 71309 raised the damage 1.113 times (168/151 a combo point) and the attack power share with it (EV-0086).
const eviscerateApShareRaise = 1.113

func (rogue *Rogue) registerEviscerate() {
	rogue.registerEviscerateRank(eviscerateTrainerRank)
	rogue.registerEviscerateRank(eviscerateBookRank)
}

func (rogue *Rogue) registerEviscerateRank(rank *spelldata.Spell) {
	eviscerateBaseDamage := rank.DamageEffect()
	eviscerateDamagePerPoint := float64(rank.DamageEffect().PointsPerResource)
	eviscerateApScalingPerPoint := 0.04 * eviscerateApShareRaise // Estimated from in-game tests (EV-0086).
	config := spelldata.SpellConfig(&rogue.Unit, rank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))
	config.ExtraCastCondition = rogue.FinisherExtraCastCondition
	config.Flags |= SpellFlagFinisher | SpellFlagColdBlooded

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		rogue.BreakStealth(sim)
		comboPoints := float64(rogue.ComboPoints(target))
		// The roll spreads the base points alone; the per-point damage and attack power add on top.
		flatBaseDamage := eviscerateBaseDamage.Roll(sim) + eviscerateDamagePerPoint*comboPoints

		baseDamage := flatBaseDamage + eviscerateApScalingPerPoint*comboPoints*spell.MeleeAttackPower(target)

		result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)

		if result.Landed() {
			rogue.ApplyFinisher(sim, target, spell)
		} else {
			spell.IssueRefund(sim)
		}

		spell.DealDamage(sim, result)
	}

	config.MetricSplits = 6
	config.Cast.ModifyCast = rogue.setFinisherMetricsSplit

	rogue.RegisterSpell(config)
}
