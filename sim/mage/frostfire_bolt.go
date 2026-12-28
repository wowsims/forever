package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Tick resistance in EV-0092.
// The slow (effect 1) does nothing to a boss.
func (mage *Mage) registerFrostfireBoltSpell() {
	spellData.FrostfireBolt.Each(func(_ int32, rank *spelldata.Spell) {
		mage.registerBoltWithDot(rank, MageSpellFrostfireBolt, MageSpellFrostfireBoltDot, core.SpellFlagFullResistanceTicks)
	})
}
