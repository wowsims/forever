package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// The game files carry 400616 to 400623, the copies the rune passive Overheat (400615) swaps onto
// the action bar. Overheat is an Engrave grant with no place in Forever, and the generator
// drops its stand-ins.

func (mage *Mage) registerFireBlastSpell() {
	spellData.FireBlast.Each(mage.registerFireBlastRank)
}

func (mage *Mage) registerFireBlastRank(_ int32, rank *spelldata.Spell) {
	damage := rank.DamageEffect()

	config := spelldata.SpellConfig(&mage.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = MageSpellFireBlast

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, damage.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
	}

	mage.RegisterSpell(config)
}
