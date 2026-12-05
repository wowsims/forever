package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Rank 10 is the last rank the trainer teaches; rank 11 comes from the Tome of Frostbolt XI book.
var frostboltTrainerRank = spellData.Frostbolt.Trained().Highest()
var frostboltBookRank = spellData.Frostbolt.BookRank()

func (mage *Mage) registerFrostboltSpell() {
	spellData.Frostbolt.Each(mage.registerFrostboltRank)
}

func (mage *Mage) registerFrostboltRank(_ int32, rank *spelldata.Spell) {
	damage := rank.DamageEffect()

	config := spelldata.SpellConfig(&mage.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = MageSpellFrostbolt

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, damage.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
		spell.DealDamageAfterTravel(sim, result)
	}

	mage.RegisterSpell(config)
}
