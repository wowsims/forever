package mage

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Pyroblast
// https://www.wowhead.com/forever/spell=18809
//
// The periodic damage is a separate spell (MageSpellPyroblastDot) so that class-mask mods can
// tell it from the hit. Its ticks meet the target's full resistance (EV-0142).
func (mage *Mage) registerPyroblastSpell() {
	spellData.Pyroblast.Each(func(_ int32, rank *spelldata.Spell) {
		mage.registerBoltWithDot(rank, MageSpellPyroblast, MageSpellPyroblastDot, core.SpellFlagFullResistanceTicks)
	})
}
