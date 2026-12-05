package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with rank 8 last.
func (druid *Druid) registerWrathSpell() {
	spellData.Wrath.Each(func(_ int32, rank *spelldata.Spell) {
		druid.Wrath = druid.registerWrathRank(rank)
	})
}

func (druid *Druid) registerWrathRank(rank *spelldata.Spell) *DruidSpell {
	damage := rank.DamageEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, damage.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
		spell.DealDamageAfterTravel(sim, result)
	}

	return druid.RegisterSpell(config)
}
