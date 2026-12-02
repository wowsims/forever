package rogue

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Rank 8 is the last rank the trainer teaches; rank 9 comes from the Handbook of Backstab IX book.
var backstabTrainerRank = spellData.Backstab.Trained().Highest()
var backstabBookRank = spellData.Backstab.BookRank()

func (rogue *Rogue) registerBackstabSpell() {
	rogue.registerBackstabRank(backstabTrainerRank)
	rogue.registerBackstabRank(backstabBookRank)
}

func (rogue *Rogue) registerBackstabRank(rank *spelldata.Spell) {
	backstabBaseDamage := rank.DamageEffect().Average()
	comboPointGen := rank.EnergizeEffect().Average()
	config := spelldata.SpellConfig(&rogue.Unit, rank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))
	config.Flags |= SpellFlagBuilder | SpellFlagColdBlooded
	config.ClassSpellMask = RogueSpellBackstab
	config.DamageMultiplier = rank.EffectN(2).Percent()
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return !rogue.PseudoStats.InFrontOfTarget && rogue.HasDagger(core.MainHand)
	}

	// The spell lacks No Active Defense, so the target can dodge it; from behind it is never parried or blocked.
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		rogue.BreakStealth(sim)
		baseDamage := backstabBaseDamage +
			spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target))

		result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)

		if result.Landed() {
			rogue.AddComboPoints(sim, target, int32(comboPointGen), spell.ComboPointMetrics())
			chanceForBonus := spellData.PuncturingWounds.EffectAt(2).FractionAt(rogue.Talents.PuncturingWounds)
			if sim.Proc(chanceForBonus, "Puncturing Wounds") {
				rogue.AddComboPoints(sim, target, 1, rogue.puncturingWoundsComboPointMetrics)
			}
		} else {
			spell.IssueRefund(sim)
		}
	}

	rogue.RegisterSpell(config)
}
