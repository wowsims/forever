package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (druid *Druid) registerBarkskin() {
	rank := spellData.Barkskin.Highest()
	aura := spelldata.RegisterBuff(&druid.Character, rank)
	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.SelfBuff(aura))
	config.Flags |= core.SpellFlagAPL
	druid.Barkskin = druid.RegisterSpell(config)
}
