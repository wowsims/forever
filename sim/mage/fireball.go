package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Rank 11 is the last rank the trainer teaches. Rank 12 comes from the Tome of Fireball XII book.
var fireballTrainerRank = spellData.Fireball.Trained().Highest()
var fireballBookRank = spellData.Fireball.BookRank()

// The DoT's ranks share one rank group, so a mage keeps one burn on a target and the higher rank
// holds it.
func (mage *Mage) registerFireballSpell() {
	spellData.Fireball.Each(func(_ int32, rank *spelldata.Spell) {
		mage.registerBoltWithDot(rank, MageSpellFireball, MageSpellFireballDot, core.SpellFlagNone)
	})
}
