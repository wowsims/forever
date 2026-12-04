package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking: the trainer's six and rank 7 from the Book of Starfire VII, last.
func (druid *Druid) registerStarfireSpell() {
	spellData.Starfire.Each(func(_ int32, rank *spelldata.Spell) {
		druid.Starfire = append(druid.Starfire, druid.registerStarfireRank(rank))
	})
}

func (druid *Druid) registerStarfireRank(rank *spelldata.Spell) *DruidSpell {
	damage := rank.DamageEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, damage.Average(), spell.OutcomeMagicHitAndCrit)
	}

	return druid.RegisterSpell(config)
}
