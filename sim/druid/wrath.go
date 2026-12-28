package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (druid *Druid) registerWrathRank(rank *spelldata.Spell) *DruidSpell {
	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ApplyEffects = spelldata.DealDamageAfterTravel(rank)

	return druid.RegisterSpell(config)
}
