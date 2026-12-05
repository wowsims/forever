package rogue

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var garroteRank = spellData.Garrote.Highest()

// Build 71309 raised the tick 1.185 times (109/92) and the attack power share with it (EV-0086).
const garroteApShareRaise = 1.185

func (rogue *Rogue) registerGarrote() {
	tick := garroteRank.PeriodicEffect()
	apScaling := 0.03 * garroteApShareRaise // Estimated from in-game tests (EV-0086).
	comboPointGen := garroteRank.EnergizeEffect().Average()

	config := spelldata.SpellConfig(&rogue.Unit, garroteRank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))
	config.Flags |= SpellFlagBuilder
	config.ClassSpellMask = RogueSpellGarrote
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return (!rogue.PseudoStats.InFrontOfTarget || rogue.Talents.DirtyDeeds > 0) && (rogue.IsStealthed() || rogue.GhostlyStrikeAura.IsActive())
	}

	config.Dot = spelldata.DotConfig(garroteRank, tick)
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		dot.Spell.CalcAndDealPeriodicDamage(sim, target, tick.Average()+dot.Spell.MeleeAttackPower(target)*apScaling, garroteRank.TickOutcome(dot))
	}

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		rogue.BreakStealth(sim)
		result := spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHitNoHitCounter)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
			rogue.AddComboPoints(sim, target, int32(comboPointGen), spell.ComboPointMetrics())
		} else {
			spell.IssueRefund(sim)
		}
	}

	rogue.Garrote = rogue.RegisterSpell(config)
}
