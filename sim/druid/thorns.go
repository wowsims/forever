package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (druid *Druid) registerThornsSpell() {
	rank := spellData.Thorns.Highest()
	aura := buffs.NewSpellDataThornsAuraWithSpellPower(&druid.Unit, true, 0)
	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.SelfBuff(aura))
	config.Flags |= core.SpellFlagAPL | core.SpellFlagHelpful
	druid.Thorns = druid.RegisterSpell(config)
}
