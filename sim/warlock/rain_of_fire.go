package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every trainer rank, for downranking, with rank 4 last.
func (warlock *Warlock) registerRainOfFire() {
	spellData.RainOfFire.Trained().Each(func(_ int32, rankedSpell *spelldata.Spell) {
		warlock.RainOfFire = warlock.registerRainOfFireRank(rankedSpell)
	})
}

// A channel over an area: its periodic dummy (effect 3) fires its rank's wave at every enemy in it.
// Both spells carry Rain of Fire's class flags, so the talents naming it reach the waves.
func (warlock *Warlock) registerRainOfFireRank(rankedSpell *spelldata.Spell) *core.Spell {
	channelTick := rankedSpell.Effect(dbcenums.A_PERIODIC_DUMMY, 0)

	waveRow := rankedSpell.Refs()[0]
	waveHit := waveRow.DamageEffect()

	// Fired by the channel, hits every enemy in the area. A wave meets a tenth of the target's average
	// resist and takes no Spell Piercing bonus (EV-0142).
	waveConfig := spelldata.SpellConfig(&warlock.Unit, waveRow, spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(), spelldata.Triggered(),
		spelldata.Flags(core.SpellFlagTenthResistance))
	waveConfig.ClassSpellMask = WarlockSpellRainOfFire
	waveConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamageWithVariance(sim, spell.OutcomeMagicHitAndCrit, waveHit.RollPerTarget)
	}
	wave := warlock.RegisterSpell(waveConfig)

	// The cast lands on every enemy in the area as the channel starts. Judgement of Wisdom on each
	// enemy there rolls once (EV-0116).
	land := spelldata.RegisterAreaCastLanding(&warlock.Unit, rankedSpell)

	config := spelldata.SpellConfig(&warlock.Unit, rankedSpell, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ClassSpellMask = WarlockSpellRainOfFire

	config.Dot = spelldata.DotConfig(rankedSpell, channelTick)
	config.Dot.IsAOE = true
	// Cast speed shortens the waves' period, and the channel's 8 s hold every wave that fits: a fifth
	// from 25% (EV-0313).
	config.Dot.AffectedByCastSpeed = true
	config.Dot.HasteKeepsDuration = true
	config.Dot.OnTick = func(sim *core.Simulation, _ *core.Unit, _ *core.Dot) {
		wave.Cast(sim, warlock.CurrentTarget)
	}

	// Channel over the area
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		land(sim)
		spell.AOEDot().Apply(sim)
	}

	return warlock.RegisterSpell(config)
}
