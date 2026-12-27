package druid

import (
	"github.com/wowsims/forever/sim/core"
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

	tickConfig := spelldata.SpellConfig(&druid.Unit, tickRank,
		spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(), spelldata.Triggered())
	// Spell Piercing in EV-0142.
	tickConfig.Flags |= core.SpellFlagNoPartialResist
	tickConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamageWithVariance(sim, tickRank.MagicHitOutcome(spell), tickDamage.RollPerTarget)
	}
	tickSpell := druid.RegisterSpell(tickConfig)

	// Omen of Clarity rolls at the cast itself, in registerOmenOfClarity (EV-0115, EV-0219).
	config := spelldata.AreaChannelConfig(&druid.Unit, rank, tickSpell.Spell)
	config.Dot.AffectedByCastSpeed = true

	spell := druid.RegisterSpell(config)
	spell.RelatedDotSpell = tickSpell.Spell
	return spell
}
