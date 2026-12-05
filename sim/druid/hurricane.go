package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with rank 3 last.
func (druid *Druid) registerHurricaneSpell() {
	spellData.Hurricane.Each(func(n int32, rank *spelldata.Spell) {
		druid.Hurricane = druid.registerHurricaneRank(rank, spellData.HurricaneTriggered.Rank(n))
	})
}

// The damage each second is its own spell, the triggered spell of the same rank, which the channel casts
// on every tick.
func (druid *Druid) registerHurricaneRank(rank, tickRank *spelldata.Spell) *DruidSpell {
	tickDamage := tickRank.DamageEffect()
	cannotCrit := tickRank.CannotCrit()

	tickConfig := spelldata.SpellConfig(&druid.Unit, tickRank,
		spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(), spelldata.Triggered())
	// Spell Piercing in EV-0142.
	tickConfig.Flags |= core.SpellFlagNoPartialResist
	tickConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		outcome := spell.OutcomeMagicHitAndCrit
		if cannotCrit {
			outcome = spell.OutcomeMagicHit
		}
		spell.CalcAndDealAoeDamageWithVariance(sim, outcome, func(sim *core.Simulation, _ *core.Spell) float64 { return tickDamage.DirectAmount(sim) })
	}
	tickSpell := druid.RegisterSpell(tickConfig)

	// The cast lands on every enemy in the area as the channel starts. Omen of Clarity rolls at the cast
	// itself, in registerOmenOfClarity (EV-0115, EV-0219).
	land := spelldata.RegisterAreaCastLanding(&druid.Unit, rank)

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.Dot = spelldata.DotConfig(rank, rank.Effect(dbcenums.A_PERIODIC_DUMMY, 0))
	config.Dot.IsAOE = true
	config.Dot.AffectedByCastSpeed = true
	config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
		tickSpell.Cast(sim, target)
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		land(sim)
		spell.AOEDot().Apply(sim)
	}

	spell := druid.RegisterSpell(config)
	spell.RelatedDotSpell = tickSpell.Spell
	return spell
}
