package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (mage *Mage) registerBlastWaveSpell() {
	spellData.BlastWave.Each(mage.registerBlastWaveRank)
}

// The daze (effect 2) does nothing to a boss.
func (mage *Mage) registerBlastWaveRank(_ int32, rank *spelldata.Spell) {
	config := spelldata.SpellConfig(&mage.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = MageSpellBlastWave

	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamageWithVariance(sim, spell.OutcomeMagicHitAndCrit, rank.DamageEffect().RollPerTarget)
	}

	mage.RegisterSpell(config)
}
