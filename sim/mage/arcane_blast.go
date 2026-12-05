package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (mage *Mage) registerArcaneBlastSpell() {
	spellData.ArcaneBlast.Each(mage.registerArcaneBlastRank)
}

func (mage *Mage) registerArcaneBlastRank(_ int32, rank *spelldata.Spell) {
	damage := rank.DamageEffect()

	config := spelldata.SpellConfig(&mage.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = MageSpellArcaneBlast

	// The cast adds its Arcane Charge before its damage. Charge timing in EV-0190.
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if !mage.ArcaneChargesAura.IsActive() {
			mage.ArcaneChargesAura.Activate(sim)
		}
		mage.ArcaneChargesAura.AddStack(sim)

		spell.CalcAndDealDamage(sim, target, damage.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
	}

	mage.RegisterSpell(config)
}
