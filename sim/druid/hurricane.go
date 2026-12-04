package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every rank, for downranking, with rank 3 last.
func (druid *Druid) registerHurricaneSpell() {
	spellData.Hurricane.Each(func(_ int32, rank *spelldata.Spell) {
		druid.Hurricane = druid.registerHurricaneRank(rank)
	})
}

// The damage each second is its own spell, the one the rank names, which the channel casts on every tick.
func (druid *Druid) registerHurricaneRank(rank *spelldata.Spell) *DruidSpell {
	tickRank := rank.Refs()[0]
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
		spell.CalcAndDealAoeDamage(sim, tickDamage.Average(), outcome)
	}
	tickSpell := druid.RegisterSpell(tickConfig)

	// The channel ticks on an A_PERIODIC_DUMMY, which DotConfig does not read, so the dot is by hand.
	tickLength := rank.Effect(dbcenums.A_PERIODIC_DUMMY, 0).Period()

	// The cast lands on every enemy in the area as the channel starts. Omen of Clarity rolls at the cast
	// itself, in registerOmenOfClarity (EV-0115, EV-0219).
	land := spelldata.RegisterAreaCastLanding(&druid.Unit, rank)

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	config.Dot = core.DotConfig{
		IsAOE:               true,
		Aura:                spelldata.AuraConfig(rank, spelldata.Label(rank.RankedName())),
		NumberOfTicks:       int32(rank.Duration() / tickLength),
		TickLength:          tickLength,
		AffectedByCastSpeed: true,
		OnTick: func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
			tickSpell.Cast(sim, target)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		land(sim)
		spell.AOEDot().Apply(sim)
	}

	spell := druid.RegisterSpell(config)
	spell.RelatedDotSpell = tickSpell.Spell
	return spell
}
