package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (mage *Mage) registerIceLanceSpell() {
	spellData.IceLance.Each(mage.registerIceLanceRank)
}

// Ice Lance
// https://www.wowhead.com/forever/spell=1240047
//
// Frost damage to one enemy, raised by effect 2's percentage ("Deals $s2% increased damage to Frozen
// targets", 300) while the target is frozen.
//
// The damage effect states no spell power coefficient. The store carries one for each rank as an override
// (tools/database/overrides): Ranks 1 and 2 measured in EV-0237, Rank 6 in EV-0171, and Ranks 3 to 5 take
// Rank 6's until measured. Effects 3 (20) and 4 (5) are server-side scripts the tooltip does not name, and are
// not modelled.
func (mage *Mage) registerIceLanceRank(_ int32, rank *spelldata.Spell) {
	damage := rank.DamageEffect()
	frozenMultiplier := 1 + rank.EffectN(2).Percent()

	config := spelldata.SpellConfig(&mage.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	// Ice Lance's spell power part does not roll (EV-0267).
	config.PowerVariance = 0
	config.ClassSpellMask = MageSpellIceLance

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		multiplier := 1.0
		if mage.isFrozen(target) {
			multiplier = frozenMultiplier
		}

		spell.DamageMultiplier *= multiplier
		result := spell.CalcDamage(sim, target, damage.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
		spell.DamageMultiplier /= multiplier

		spell.DealDamageAfterTravel(sim, result)
	}

	mage.RegisterSpell(config)
}
