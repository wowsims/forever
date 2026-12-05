package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with rank 10 last. A lower rank's hit lands under a higher rank's dot,
// and its own dot stays off (the dot's rank group).
func (druid *Druid) registerMoonfireSpell() {
	spellData.Moonfire.Each(func(_ int32, rank *spelldata.Spell) {
		druid.Moonfire = druid.registerMoonfireRank(rank)
	})
}

// One spell carries the hit and the dot, so a SPELLMOD_DAMAGE (direct hits only) and a SPELLMOD_DOT
// (ticks only) that both name Moonfire, as Moon and Stars does, each reach their own half.
func (druid *Druid) registerMoonfireRank(rank *spelldata.Spell) *DruidSpell {
	damage := rank.DamageEffect()

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.Dot = spelldata.DotConfig(rank, rank.PeriodicEffect())

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, damage.DirectAmount(sim), spell.OutcomeMagicHitAndCrit)
		if result.Landed() {
			spell.Dot(target).Apply(sim)
		}
		spell.DealDamage(sim, result)
	}

	return druid.RegisterSpell(config)
}
