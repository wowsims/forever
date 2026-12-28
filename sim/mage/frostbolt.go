package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Rank 10 is the last rank the trainer teaches. Rank 11 comes from the Tome of Frostbolt XI book.
var frostboltTrainerRank = spellData.Frostbolt.Trained().Highest()
var frostboltBookRank = spellData.Frostbolt.BookRank()

func (mage *Mage) registerFrostboltSpell() {
	spellData.Frostbolt.Each(mage.registerFrostboltRank)
}

func (mage *Mage) registerFrostboltRank(_ int32, rank *spelldata.Spell) {
	config := spelldata.SpellConfig(&mage.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = MageSpellFrostbolt

	config.ApplyEffects = spelldata.DealDamageAfterTravel(rank)

	mage.RegisterSpell(config)
}
